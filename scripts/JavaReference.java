import com.sun.source.doctree.TextTree;
import com.sun.source.tree.*;
import com.sun.source.util.*;
import java.io.*;
import java.net.URI;
import java.nio.ByteBuffer;
import java.nio.charset.StandardCharsets;
import java.nio.file.*;
import java.util.*;
import java.util.stream.Collectors;
import javax.lang.model.element.Modifier;
import javax.tools.*;

/** Compare reading context, not implementations. Only parse; never enter or resolve symbols. */
public class JavaReference {
    static final String HELP = """
            Usage: java scripts/JavaReference.java MANIFEST.tsv
            UTF-8 tabs, no header: key, qualified owner, reference.java, candidate.java (relative).
            Print Java 8 declaration comparisons as TSV. A match does not verify behavior.""";

    static String read(Path path) throws IOException {
        try {
            for (Path p = path.toAbsolutePath(); p != null; p = p.getParent()) {
                if (Files.isSymbolicLink(p)) throw new IOException();
            }
            if (!Files.isRegularFile(path, LinkOption.NOFOLLOW_LINKS)) throw new IOException();
            try (var in = Files.newInputStream(path, LinkOption.NOFOLLOW_LINKS)) {
                return StandardCharsets.UTF_8.newDecoder().decode(ByteBuffer.wrap(in.readAllBytes())).toString();
            }
        } catch (IOException e) {
            throw new IOException("expected UTF-8 regular file without symlinks: " + path, e);
        }
    }

    static final java.util.regex.Pattern CONTROLS = java.util.regex.Pattern.compile("[\\p{Cc}\\p{Cf}\\p{Zl}\\p{Zp}]");

    static void row(PrintStream out, String... cells) {
        out.println(Arrays.stream(cells).map(s -> CONTROLS.matcher(s.replace("\\", "\\\\").replace("\t", "\\t")
                .replace("\r", "\\r").replace("\n", "\\n")).replaceAll(" "))
                .collect(Collectors.joining("\t")));
    }

    static String summary(DocTrees docs, TreePath path) {
        var comment = docs.getDocCommentTree(path);
        if (comment == null) return "";
        var text = new StringBuilder();
        for (var node : comment.getFirstSentence()) {
            if (node instanceof TextTree t) text.append(t.getBody());
        }
        return text.toString().replaceAll("[<>\\s\\p{Z}\\p{C}]+", " ").strip();
    }

    // Render type syntax only. Never stringify declarations, annotation arguments or initializers.
    static String type(Tree t) {
        if (t instanceof IdentifierTree i) return i.getName().toString();
        if (t instanceof MemberSelectTree s) return type(s.getExpression()) + "." + s.getIdentifier();
        if (t instanceof PrimitiveTypeTree p) return p.toString();
        if (t instanceof AnnotatedTypeTree a) return type(a.getUnderlyingType());
        if (t instanceof ArrayTypeTree a) return type(a.getType()) + "[]";
        if (t instanceof ParameterizedTypeTree p) return type(p.getType()) + "<" + types(p.getTypeArguments()) + ">";
        if (t instanceof WildcardTree w) return w.getBound() == null ? "?" : "? "
                + (w.getKind() == Tree.Kind.EXTENDS_WILDCARD ? "extends " : "super ") + type(w.getBound());
        if (t instanceof TypeParameterTree p) return p.getName() + (p.getBounds().isEmpty() ? "" : " extends "
                + p.getBounds().stream().map(JavaReference::type).collect(Collectors.joining(" & ")));
        throw new IllegalArgumentException("unexpected type: " + t.getKind());
    }

    static String types(List<? extends Tree> list) {
        return list.stream().map(JavaReference::type).collect(Collectors.joining(","));
    }

    static String generics(List<? extends Tree> list) {
        return list.isEmpty() ? "" : "<" + types(list) + ">";
    }

    static String parameter(VariableTree p) {
        String name = type(p.getType());
        // javac exposes varargs as arrays; inspect only the printed suffix, never emit the parameter tree.
        return name.endsWith("[]") && p.toString().endsWith("... " + p.getName())
                ? name.substring(0, name.length() - 2) + "..." : name;
    }

    record Signature(String kind, String text) {}
    record Entry(String names, String summary, String line) {}

    static class Source extends SimpleJavaFileObject {
        final String text, owner;
        final boolean reference;
        final Map<Signature, Entry> entries = new LinkedHashMap<>();
        String error = "";

        Source(int index, Path manifest, String[] fields, int col) throws IOException {
            super(URI.create("mem:///Input" + index + ".java"), Kind.SOURCE);
            reference = col == 2;
            owner = fields[1];
            text = read(manifest.resolveSibling(fields[col]));
        }
        public CharSequence getCharContent(boolean ignore) { return text; }

        void add(DocTrees docs, TreePath path, String kind, String signature, String names) {
            var unit = path.getCompilationUnit();
            long start = docs.getSourcePositions().getStartPosition(unit, path.getLeaf());
            var line = Long.toString(unit.getLineMap().getLineNumber(start));
            var entry = new Entry(names, reference ? summary(docs, path) : "", line);
            if (entries.putIfAbsent(new Signature(kind, signature), entry) != null) error = "ambiguous";
        }

        void index(DocTrees docs, CompilationUnitTree unit) {
            if (!error.isEmpty()) return;
            String pkg = unit.getPackageName() == null ? "" : type(unit.getPackageName()) + ".";
            for (Tree declaration : unit.getTypeDecls()) {
                if (!(declaration instanceof ClassTree c) || !owner.equals(pkg + c.getSimpleName())) continue;
                if (!entries.isEmpty()) { error = "ambiguous"; return; }
                var path = new TreePath(new TreePath(unit), c);
                boolean implicit = c.getKind() == Tree.Kind.INTERFACE || c.getKind() == Tree.Kind.ANNOTATION_TYPE;
                String label = c.getKind() == Tree.Kind.ANNOTATION_TYPE ? "@interface" : c.getKind().name().toLowerCase(Locale.ROOT);
                String header = (c.getModifiers().getFlags().contains(Modifier.PUBLIC) ? "public " : "")
                        + label + " " + c.getSimpleName() + generics(c.getTypeParameters());
                if (c.getExtendsClause() != null) header += " extends " + type(c.getExtendsClause());
                if (!c.getImplementsClause().isEmpty()) header += (implicit ? " extends " : " implements ") + types(c.getImplementsClause());
                add(docs, path, "type", header, "");
                for (var member : c.getMembers()) indexMember(docs, new TreePath(path, member), implicit, c);
            }
            if (entries.isEmpty()) error = "owner-mismatch";
        }

        void indexMember(DocTrees docs, TreePath path, boolean implicit, ClassTree c) {
            Tree member = path.getLeaf();
            ModifiersTree mods;
            if (member instanceof VariableTree v) mods = v.getModifiers();
            else if (member instanceof MethodTree m) mods = m.getModifiers();
            else return;
            var flags = mods.getFlags();
            boolean prot = flags.contains(Modifier.PROTECTED);
            if (flags.contains(Modifier.PRIVATE) || !(prot || implicit || flags.contains(Modifier.PUBLIC))) return;
            boolean shared = flags.contains(Modifier.STATIC) || implicit && member instanceof VariableTree;
            String prefix = (prot ? "protected " : "public ") + (shared ? "static " : "instance ");
            if (member instanceof VariableTree v) {
                if (!prot) add(docs, path, "field", prefix + type(v.getType()) + " " + v.getName(), "");
            } else if (member instanceof MethodTree m) {
                boolean ctor = m.getReturnType() == null;
                if (ctor && prot) return;
                if (!m.getTypeParameters().isEmpty()) prefix += generics(m.getTypeParameters()) + " ";
                String name = ctor ? c.getSimpleName().toString() : type(m.getReturnType()) + " " + m.getName();
                var args = m.getParameters().stream().map(JavaReference::parameter).collect(Collectors.joining(",", "(", ")"));
                var names = m.getParameters().stream().map(p -> p.getName().toString()).collect(Collectors.joining(","));
                String exceptions = m.getThrows().isEmpty() ? "" : " throws " + types(m.getThrows());
                add(docs, path, ctor ? "constructor" : "method", prefix + name + args + exceptions, names);
            }
        }
    }

    static void compare(PrintStream out, String key, Source ref, Source view) {
        if (!ref.error.isEmpty() || !view.error.isEmpty()) {
            row(out, key, ref.owner, "", "", "", "", "", "", ref.error.isEmpty() ? view.error : ref.error);
            return;
        }
        var all = new LinkedHashSet<>(ref.entries.keySet());
        all.addAll(view.entries.keySet());
        for (var sig : all) {
            var a = ref.entries.get(sig);
            var b = view.entries.get(sig);
            row(out, key, ref.owner, sig.kind, sig.text, a == null ? "" : a.names, a == null ? "" : a.summary,
                    a == null ? "" : a.line, b == null ? "" : b.line,
                    a == null ? "candidate-only" : b == null ? "reference-only" : "matched");
        }
    }

    static void report(Path manifest) throws IOException {
        var rows = read(manifest).lines().iterator();
        if (!rows.hasNext()) throw new IOException("empty manifest");
        var compiler = ToolProvider.getSystemJavaCompiler();
        var bytes = new ByteArrayOutputStream();
        try (var manager = compiler.getStandardFileManager(null, Locale.ROOT, StandardCharsets.UTF_8);
             var out = new PrintStream(bytes, false, StandardCharsets.UTF_8)) {
            row(out, "key", "owner", "kind", "signature", "parameters", "summary", "referenceLine", "candidateLine", "status");
            int line = 0;
            while (rows.hasNext()) {
                var batch = new ArrayList<Source>();
                var keys = new ArrayList<String>();
                while (rows.hasNext() && batch.size() < 128) {
                    var fields = rows.next().split("\t", -1);
                    line++;
                    if (fields.length != 4 || Arrays.stream(fields).anyMatch(String::isBlank)
                            || Arrays.stream(fields, 2, 4).anyMatch(p -> !p.endsWith(".java") || Path.of(p).isAbsolute()))
                        throw new IOException("row " + line + ": expected key, owner and two relative .java paths");
                    keys.add(fields[0]);
                    for (int col = 2; col <= 3; col++) batch.add(new Source(batch.size(), manifest, fields, col));
                }
                var diagnostics = new DiagnosticCollector<JavaFileObject>();
                var options = List.of("-proc:none", "-source", "8", "-Xlint:-options", "-Xmaxerrs", "0");
                var task = (JavacTask) compiler.getTask(null, manager, diagnostics, options, null, batch);
                var units = task.parse();
                for (var d : diagnostics.getDiagnostics()) {
                    if (d.getKind() != Diagnostic.Kind.ERROR) continue;
                    if (!(d.getSource() instanceof Source s)) throw new IOException("compiler configuration error");
                    s.error = "syntax";
                }
                // javac wraps file objects; use each occurrence's URI, not its path or parse order.
                var pending = batch.stream().collect(Collectors.toMap(Source::toUri, s -> s));
                var docs = DocTrees.instance(task);
                for (var unit : units) pending.remove(unit.getSourceFile().toUri()).index(docs, unit);
                if (!pending.isEmpty()) throw new IOException("incomplete parse");
                for (int i = 0; i < keys.size(); i++) compare(out, keys.get(i), batch.get(2*i), batch.get(2*i+1));
            }
        }
        bytes.writeTo(System.out);
    }

    public static void main(String[] args) {
        if (args.length == 1 && args[0].equals("--help")) { System.out.println(HELP); return; }
        try {
            if (args.length != 1) throw new IOException(HELP);
            report(Path.of(args[0]));
        } catch (IOException | IllegalArgumentException e) {
            System.err.println("JavaReference: " + e.getMessage());
            System.exit(2);
        }
    }
}
