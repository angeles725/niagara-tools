import com.sun.source.tree.*;
import com.sun.source.util.*;
import java.io.*;
import java.net.URI;
import java.nio.ByteBuffer;
import java.nio.file.*;
import java.util.*;
import java.util.regex.Pattern;
import javax.lang.model.SourceVersion;
import javax.lang.model.element.Modifier;
import javax.tools.*;
import static java.nio.charset.StandardCharsets.UTF_8;

/** Offline navigation candidates, never symbol resolution. */
public class JavaHierarchy {
    static final String HELP = """
            Usage: java scripts/JavaHierarchy.java MANIFEST.tsv
            UTF-8 tabs, no header: unique key, qualified owner, relative .java path.
            Print direct Java 8 hierarchy candidates and declared slot fields as TSV.""";
    static final Pattern SLOT = Pattern.compile("(?:javax\\.baja\\.sys\\.)?(Property|Action|Topic)");
    static final Pattern CONTROLS = Pattern.compile("[\\p{Cc}\\p{Cf}\\p{Zl}\\p{Zp}]");

    static String read(Path path) throws IOException {
        try {
            for (Path p = path.toAbsolutePath(); p != null; p = p.getParent()) {
                if (Files.isSymbolicLink(p)) throw new IOException();
            }
            if (!Files.isRegularFile(path, LinkOption.NOFOLLOW_LINKS)) throw new IOException();
            try (var in = Files.newInputStream(path, LinkOption.NOFOLLOW_LINKS)) {
                return UTF_8.newDecoder().decode(ByteBuffer.wrap(in.readAllBytes())).toString();
            }
        } catch (IOException e) {
            throw new IOException("expected UTF-8 regular file without symlinks: " + path, e);
        }
    }

    // Keep only compact rows across batches. Validate the destination after the last parse.
    record Row(String kind, String name, String line, Candidate target, String status) {}
    static class Candidate {
        final String key, owner;
        final Path path;
        final List<Row> rows = new ArrayList<>();
        String status = "owner-mismatch";

        Candidate(String[] fields, Path manifest) {
            key = fields[0];
            owner = fields[1];
            path = manifest.resolveSibling(fields[2]);
        }

        void print(PrintStream out) {
            String prefix = key + "\t" + owner + "\t";
            if (!status.equals("ok")) out.println(prefix + "type\t\t\t\t" + status);
            else for (var row : rows) {
                boolean invalid = row.target != null && !row.target.status.equals("ok");
                String target = invalid || row.target == null ? "" : row.target.key;
                out.println(prefix + String.join("\t", row.kind, row.name, row.line, target,
                        invalid ? "unresolved" : row.status));
            }
        }
    }

    static String spelling(Tree t) {
        if (t instanceof IdentifierTree i) return i.getName().toString();
        if (t instanceof MemberSelectTree s) return spelling(s.getExpression()) + "." + s.getIdentifier();
        if (t instanceof AnnotatedTypeTree a) return spelling(a.getUnderlyingType());
        if (t instanceof ParameterizedTypeTree p) return spelling(p.getType());
        return "";
    }

    record Index(Map<String, List<Candidate>> owners, CompilationUnitTree unit, SourcePositions positions) {
        String line(Tree t) {
            return Long.toString(unit.getLineMap().getLineNumber(positions.getStartPosition(unit, t)));
        }

        Row edge(String kind, Tree tree, String pkg) {
            String name = spelling(tree);
            String via = "qualified";
            boolean staticImport = false;
            Set<String> names = new HashSet<>();
            if (name.contains(".")) names.add(name);
            else {
                via = "import";
                Set<String> wildcard = new HashSet<>();
                for (var imp : unit.getImports()) {
                    String path = spelling(imp.getQualifiedIdentifier());
                    if (path.endsWith("." + name)) {
                        names.add(path);
                        staticImport |= imp.isStatic();
                    }
                    if (!imp.isStatic() && path.endsWith(".*")) {
                        String possible = path.substring(0, path.length() - 1) + name;
                        if (owners.containsKey(possible)) wildcard.add(possible);
                    }
                }
                if (names.isEmpty() && owners.containsKey(pkg + name)) {
                    via = "package";
                    names.add(pkg + name);
                }
                if (names.isEmpty()) {
                    via = "wildcard";
                    names = wildcard;
                }
            }
            String line = line(tree);
            if (names.size() > 1) return new Row(kind, name, line, null, "ambiguous");
            if (names.isEmpty() || staticImport) return new Row(kind, name, line, null, "unresolved");
            var matches = owners.get(names.iterator().next());
            if (matches == null) return new Row(kind, name, line, null, "unresolved");
            if (matches.size() > 1) return new Row(kind, name, line, null, "ambiguous");
            return new Row(kind, name, line, matches.get(0), via);
        }

        void collect(Candidate c) {
            String pkg = unit.getPackageName() == null ? "" : spelling(unit.getPackageName()) + ".";
            for (var decl : unit.getTypeDecls()) {
                if (!(decl instanceof ClassTree type) || !c.owner.equals(pkg + type.getSimpleName())) continue;
                if (!c.rows.isEmpty()) { c.status = "ambiguous"; return; }
                c.status = "ok";
                c.rows.add(new Row("type", type.getSimpleName().toString(), line(type), null, "ok"));
                if (type.getExtendsClause() != null) c.rows.add(edge("extends", type.getExtendsClause(), pkg));
                for (var it : type.getImplementsClause()) c.rows.add(edge("implements", it, pkg));
                boolean implicit = type.getKind() == Tree.Kind.INTERFACE || type.getKind() == Tree.Kind.ANNOTATION_TYPE;
                for (var member : type.getMembers()) {
                    if (!(member instanceof VariableTree v) || v.getType() instanceof ParameterizedTypeTree) continue;
                    var flags = v.getModifiers().getFlags();
                    if (!implicit && !(flags.contains(Modifier.PUBLIC) && flags.contains(Modifier.STATIC))) continue;
                    var slot = SLOT.matcher(spelling(v.getType()));
                    if (slot.matches()) c.rows.add(new Row(slot.group(1).toLowerCase(Locale.ROOT),
                            v.getName().toString(), line(v), null, "declared"));
                }
            }
        }
    }

    static class Source extends SimpleJavaFileObject {
        final String text;
        Source(int index, Path path) throws IOException {
            super(URI.create("mem:///Input" + index + ".java"), Kind.SOURCE);
            text = read(path);
        }
        public CharSequence getCharContent(boolean ignore) { return text; }
    }

    static void parse(JavaCompiler compiler, JavaFileManager manager, List<Candidate> batch,
                      Map<String, List<Candidate>> owners) throws IOException {
        var inputs = new ArrayList<Source>();
        var pending = new HashMap<URI, Candidate>();
        for (var c : batch) {
            var source = new Source(inputs.size(), c.path);
            inputs.add(source);
            pending.put(source.toUri(), c);
        }
        var diagnostics = new DiagnosticCollector<JavaFileObject>();
        var task = (JavacTask) compiler.getTask(null, manager, diagnostics,
                List.of("-proc:none", "--source", "8"), null, inputs);
        var units = task.parse();
        int errors = 0;
        for (var d : diagnostics.getDiagnostics()) {
            if (d.getKind() != Diagnostic.Kind.ERROR) continue;
            if (d.getSource() == null) throw new IOException("compiler configuration error");
            pending.get(d.getSource().toUri()).status = "syntax";
            errors++;
        }
        // javac stops reporting at 100 errors. Never trust the rest of a saturated batch.
        if (errors >= 100 && batch.size() > 1) {
            int mid = batch.size() / 2;
            parse(compiler, manager, batch.subList(0, mid), owners);
            parse(compiler, manager, batch.subList(mid, batch.size()), owners);
            return;
        }
        var positions = Trees.instance(task).getSourcePositions();
        for (var unit : units) {
            var c = pending.remove(unit.getSourceFile().toUri());
            if (!c.status.equals("syntax")) new Index(owners, unit, positions).collect(c);
        }
        if (!pending.isEmpty()) throw new IOException("incomplete parse");
    }

    static void report(Path manifest) throws IOException {
        var candidates = new ArrayList<Candidate>();
        var owners = new HashMap<String, List<Candidate>>();
        var keys = new HashSet<String>();
        for (var row : read(manifest).lines().toList()) {
            String[] f = row.split("\t", -1);
            if (f.length != 3 || Arrays.stream(f).anyMatch(String::isBlank) || !keys.add(f[0])
                    || CONTROLS.matcher(f[0] + f[1]).find() || !SourceVersion.isName(f[1], SourceVersion.RELEASE_8)
                    || !f[2].endsWith(".java") || Path.of(f[2]).isAbsolute())
                throw new IOException("row " + (candidates.size() + 1) + ": expected unique key, owner and relative .java path");
            var c = new Candidate(f, manifest);
            candidates.add(c);
            owners.computeIfAbsent(c.owner, k -> new ArrayList<>()).add(c);
        }
        if (candidates.isEmpty()) throw new IOException("empty manifest");
        var compiler = ToolProvider.getSystemJavaCompiler();
        try (var manager = compiler.getStandardFileManager(null, Locale.ROOT, UTF_8)) {
            for (int i = 0; i < candidates.size(); i += 128)
                parse(compiler, manager, candidates.subList(i, Math.min(i + 128, candidates.size())), owners);
        }
        var out = new PrintStream(System.out, false, UTF_8);
        out.println("key\towner\tkind\tname\tline\ttarget\tstatus");
        for (var c : candidates) c.print(out);
        if (out.checkError()) throw new IOException("output error");
    }

    public static void main(String[] args) {
        if (args.length == 1 && args[0].equals("--help")) { System.out.println(HELP); return; }
        try {
            if (args.length != 1) throw new IOException(HELP);
            report(Path.of(args[0]));
        } catch (IOException | IllegalArgumentException e) {
            System.err.println("JavaHierarchy: " + e.getMessage());
            System.exit(2);
        }
    }
}
