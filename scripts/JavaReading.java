import com.sun.source.tree.*;
import com.sun.source.util.*;
import java.io.*;
import java.net.URI;
import java.nio.charset.StandardCharsets;
import java.nio.file.*;
import java.util.*;
import java.util.regex.Pattern;
import java.util.stream.Collectors;
import javax.lang.model.element.Modifier;
import javax.tools.*;

/** Offline member index. Parse only; no symbol resolution or class generation. */
public class JavaReading {
    static final String HELP = """
            Usage: java scripts/JavaReading.java MANIFEST.tsv
            UTF-8 TSV: label, key, current.java, historical.java, [extra.java ...] (tabs, no header).
            Offline Java 8 syntax only; print member locations and reading status as TSV.""";
    static final Pattern HARD = Pattern.compile("(?i)decompilation (?:failed|error)|failed to decompile|"
            + "could(?: not|n't) (?:be )?decompile|method not decompiled|while decompiling|"
            + "unable to decompile|JADX ERROR|\\*\\* GOTO|//\\s*Byte code:");
    static final Pattern FLOW = Pattern.compile("(?i)irreducible|control[ -]flow|unable to fully structure|"
            + "aggressive block sorting|possible behavio[u]?r change|JADX WARN");
    static final Pattern SLOT = Pattern.compile("(?:javax\\.baja\\.sys\\.)?(Property|Action|Topic)");

    static String read(Path path) throws IOException {
        for (Path p = path.toAbsolutePath(); p != null; p = p.getParent()) {
            if (Files.isSymbolicLink(p)) throw invalid(path);
        }
        if (!Files.isRegularFile(path, LinkOption.NOFOLLOW_LINKS)) throw invalid(path);
        try (var in = Files.newInputStream(path, LinkOption.NOFOLLOW_LINKS)) {
            return StandardCharsets.UTF_8.newDecoder().decode(java.nio.ByteBuffer.wrap(in.readAllBytes())).toString();
        } catch (IOException e) {
            throw new IOException("cannot read UTF-8 file: " + path, e);
        }
    }

    static IOException invalid(Path path) {
        return new IOException("expected regular file without symlinks: " + path);
    }

    // Render type syntax only, not annotation arguments or arbitrary recovered expressions.
    static String type(Tree t) {
        if (t instanceof IdentifierTree i) return i.getName().toString();
        if (t instanceof MemberSelectTree s) return type(s.getExpression()) + "." + s.getIdentifier();
        if (t instanceof PrimitiveTypeTree p) return p.toString();
        if (t instanceof AnnotatedTypeTree a) return type(a.getUnderlyingType());
        if (t instanceof ArrayTypeTree a) return type(a.getType()) + "[]";
        if (t instanceof ParameterizedTypeTree p) return type(p.getType()) + p.getTypeArguments().stream()
                .map(JavaReading::type).collect(Collectors.joining(",", "<", ">"));
        if (t instanceof WildcardTree w) return w.getBound() == null ? "?" : "? "
                + (w.getKind() == Tree.Kind.EXTENDS_WILDCARD ? "extends " : "super ") + type(w.getBound());
        return "<unknown>";
    }

    static boolean isPublic(ModifiersTree modifiers, boolean implicit) {
        var flags = modifiers.getFlags();
        return !flags.contains(Modifier.PRIVATE) && !flags.contains(Modifier.PROTECTED)
                && (implicit || flags.contains(Modifier.PUBLIC));
    }

    static boolean stub(BlockTree body) {
        return body != null && body.getStatements().size() == 1
                && body.getStatements().get(0) instanceof ThrowTree t
                && t.getExpression() instanceof NewClassTree ex
                && (type(ex.getIdentifier()).matches("(java\\.lang\\.)?UnsupportedOperationException")
                    || ex.getArguments().stream().anyMatch(a -> a instanceof LiteralTree l && "Stub!".equals(l.getValue())));
    }

    static class Source extends SimpleJavaFileObject {
        final String prefix, path, text;
        final NavigableSet<Long> errors = new TreeSet<>();

        Source(int index, Path manifest, String[] row, int column) throws IOException {
            super(URI.create("mem:///View" + index + ".java"), Kind.SOURCE);
            prefix = row[0] + "\t" + row[1] + "\t" + (column - 1) + "\t";
            path = row[column];
            text = read(manifest.resolveSibling(path));
        }
        public CharSequence getCharContent(boolean ignore) { return text; }

        void index(CompilationUnitTree unit, SourcePositions pos, PrintStream out) {
            String pkg = unit.getPackageName() == null ? "" : type(unit.getPackageName()) + ".";
            for (Tree decl : unit.getTypeDecls()) {
                if (!(decl instanceof ClassTree c)) continue;
                boolean implicit = c.getKind() == Tree.Kind.INTERFACE || c.getKind() == Tree.Kind.ANNOTATION_TYPE;
                int previous = -1, ordinal = 0;
                for (Tree member : c.getMembers()) {
                    int start = (int) pos.getStartPosition(unit, member);
                    int end = (int) pos.getEndPosition(unit, member);
                    if (start < 0 || end <= start || end > text.length()) continue;
                    // Include leading warnings, never the preceding member (even if private).
                    int from = previous < 0 ? text.lastIndexOf('{', start - 1) + 1 : previous;
                    previous = end;
                    String kind, signature;
                    boolean declaration = false, failed = false;
                    if (member instanceof MethodTree m && isPublic(m.getModifiers(), implicit)) {
                        boolean ctor = m.getReturnType() == null;
                        kind = ctor ? "constructor" : "method";
                        signature = (ctor ? "" : type(m.getReturnType()) + " ") + m.getName() + m.getParameters().stream()
                                .map(p -> type(p.getType())).collect(Collectors.joining(",", "(", ")"));
                        declaration = m.getBody() == null;
                        failed = stub(m.getBody());
                    } else if (member instanceof BlockTree b && b.isStatic()) {
                        kind = "static";
                        signature = "<clinit>#" + (++ordinal);
                        failed = stub(b);
                    } else if (member instanceof VariableTree v && SLOT.matcher(type(v.getType())).matches()
                            && isPublic(v.getModifiers(), implicit)) {
                        kind = "field";
                        signature = type(v.getType()) + " " + v.getName();
                        declaration = v.getInitializer() == null;
                    } else continue;
                    if (from >= end) from = start;
                    String span = text.substring(from, end);
                    Long error = errors.ceiling(Math.max((long) start, from));
                    String status = error != null && error < end ? "syntax"
                            : failed || HARD.matcher(span).find() ? "failed"
                            : FLOW.matcher(span).find() ? "flow" : declaration ? "declaration" : "candidate";
                    var lines = unit.getLineMap();
                    out.print(prefix + kind + "\t" + pkg + c.getSimpleName() + "\t" + signature + "\t"
                            + lines.getLineNumber(start) + "\t" + lines.getLineNumber(end - 1) + "\t" + status + "\t" + path + "\n");
                }
            }
        }
    }

    static void parse(JavaCompiler compiler, JavaFileManager manager, List<Source> batch, PrintStream out) throws IOException {
        var diagnostics = new DiagnosticCollector<JavaFileObject>();
        var options = List.of("-proc:none", "-source", "8", "-Xlint:-options", "-Xmaxerrs", "0");
        var task = (JavacTask) compiler.getTask(null, manager, diagnostics, options, null, batch);
        var units = task.parse();
        for (var d : diagnostics.getDiagnostics()) {
            if (d.getKind() != Diagnostic.Kind.ERROR) continue;
            if (d.getSource() == null) throw new IOException("compiler configuration error");
            ((Source) d.getSource()).errors.add(d.getPosition());
        }
        var positions = Trees.instance(task).getSourcePositions();
        int i = 0;
        for (var unit : units) batch.get(i++).index(unit, positions, out);
        if (i != batch.size()) throw new IOException("incomplete parse");
    }

    static void report(Path manifest) throws IOException {
        var rows = read(manifest).lines().iterator();
        if (!rows.hasNext()) throw new IOException("empty manifest");
        var compiler = ToolProvider.getSystemJavaCompiler();
        var bytes = new ByteArrayOutputStream();
        try (var manager = compiler.getStandardFileManager(null, Locale.ROOT, StandardCharsets.UTF_8);
             var out = new PrintStream(bytes, false, StandardCharsets.UTF_8)) {
            out.print("label\tkey\tview\tkind\towner\tsignature\tstart\tend\tstatus\tpath\n");
            List<Source> batch = new ArrayList<>();
            int line = 0;
            while (rows.hasNext()) {
                String[] row = rows.next().split("\t", -1);
                line++;
                if (row.length < 4 || Arrays.stream(row).anyMatch(String::isBlank)
                        || Arrays.stream(row, 2, row.length).anyMatch(p -> !p.endsWith(".java"))) {
                    throw new IOException("row " + line + ": expected label, key and at least two .java paths");
                }
                for (int i = 2; i < row.length; i++) {
                    batch.add(new Source(batch.size(), manifest, row, i));
                    if (batch.size() == 128) {
                        parse(compiler, manager, batch, out);
                        batch.clear();
                    }
                }
            }
            if (!batch.isEmpty()) parse(compiler, manager, batch, out);
        }
        bytes.writeTo(System.out);
    }

    public static void main(String[] args) {
        if (args.length == 1 && args[0].equals("--help")) {
            System.out.println(HELP);
            return;
        }
        try {
            if (args.length != 1) throw new IOException(HELP);
            report(Path.of(args[0]));
        } catch (IOException | IllegalArgumentException e) {
            System.err.println("JavaReading: " + e.getMessage());
            System.exit(2);
        }
    }
}
