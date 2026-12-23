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

/** Lexical navigation only: no attribution, evaluation or control-flow analysis. */
public class JavaFlow {
    static final String HELP = """
            Usage: java scripts/JavaFlow.java MANIFEST.tsv
            UTF-8 tabs, no header: unique key, qualified owner, relative .java path.
            Print Java 8 method calls and nearest if context as TSV (syntax only).""";
    static final Pattern CONTROLS = Pattern.compile("[\\p{Cc}\\p{Cf}\\p{Zl}\\p{Zp}]");
    static final Pattern ACCESS = Pattern.compile("[gs]et(Boolean|Int|Long|Float|Double|String)?");
    record Input(String key, String owner, Path path) {}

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

    static String receiver(ExpressionTree tree) {
        return tree instanceof IdentifierTree id ? id.getName().toString() : "?";
    }

    static String slot(String receiver, String call, List<? extends ExpressionTree> args) {
        if (!receiver.equals("this") || !ACCESS.matcher(call).matches()) return "";
        int n = args.size();
        if (call.startsWith("get") ? n != 1 : n != 2 && n != 3) return "";
        var first = args.get(0);
        if (first instanceof MemberSelectTree s && receiver(s.getExpression()).equals("this"))
            return s.getIdentifier().toString();
        if (first instanceof IdentifierTree id && !SourceVersion.isKeyword(id.getName(), SourceVersion.RELEASE_8))
            return id.getName().toString();
        return "";
    }

    static class Calls extends TreeScanner<Void, String> {
        final CompilationUnitTree unit;
        final SourcePositions positions;
        final PrintStream out;
        String method;
        boolean found;

        Calls(CompilationUnitTree unit, SourcePositions positions, PrintStream out) {
            this.unit = unit;
            this.positions = positions;
            this.out = out;
        }

        long line(Tree tree) {
            return unit.getLineMap().getLineNumber(positions.getStartPosition(unit, tree));
        }

        @Override public Void visitClass(ClassTree tree, String context) { return null; }
        @Override public Void visitLambdaExpression(LambdaExpressionTree tree, String context) { return null; }

        @Override public Void visitIf(IfTree tree, String context) {
            String suffix = ":" + line(tree.getCondition());
            scan(tree.getCondition(), "if-test" + suffix);
            scan(tree.getThenStatement(), "then" + suffix);
            scan(tree.getElseStatement(), "else" + suffix);
            return null;
        }

        @Override public Void visitMethodInvocation(MethodInvocationTree tree, String context) {
            var select = tree.getMethodSelect();
            String target = "this";
            String call;
            if (select instanceof MemberSelectTree s) {
                target = receiver(s.getExpression());
                call = s.getIdentifier().toString();
            } else call = ((IdentifierTree) select).getName().toString();
            var args = tree.getArguments();
            out.println(String.join("\t", method, Long.toString(line(tree)), target, call,
                    Integer.toString(args.size()), slot(target, call, args), context, "call"));
            found = true;
            return super.visitMethodInvocation(tree, context);
        }

        String collect(Input input, String prefix) {
            String pkg = unit.getPackageName() == null ? "" : unit.getPackageName() + ".";
            ClassTree owner = null;
            for (var decl : unit.getTypeDecls()) {
                if (!(decl instanceof ClassTree type) || !input.owner.equals(pkg + type.getSimpleName())) continue;
                if (owner != null) return "ambiguous";
                owner = type;
            }
            if (owner == null) return "owner-mismatch";
            for (var member : owner.getMembers()) {
                if (!(member instanceof MethodTree m) || m.getReturnType() == null || m.getBody() == null) continue;
                var flags = m.getModifiers().getFlags();
                if (owner.getKind() != Tree.Kind.INTERFACE && !flags.contains(Modifier.PUBLIC)
                        && !flags.contains(Modifier.PROTECTED)) continue;
                long column = unit.getLineMap().getColumnNumber(positions.getStartPosition(unit, m));
                method = prefix + m.getName() + "\t" + line(m) + ":" + column;
                scan(m.getBody(), "plain");
            }
            return found ? null : "empty";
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

    static void parse(JavaCompiler compiler, JavaFileManager manager, List<Input> batch, PrintStream out)
            throws IOException {
        var sources = new ArrayList<Source>();
        for (var input : batch) sources.add(new Source(sources.size(), input.path));
        var diagnostics = new DiagnosticCollector<JavaFileObject>();
        var task = (JavacTask) compiler.getTask(null, manager, diagnostics,
                List.of("-proc:none", "--source", "8"), null, sources);
        var units = new HashMap<URI, CompilationUnitTree>();
        for (var unit : task.parse()) units.put(unit.getSourceFile().toUri(), unit);
        var invalid = new HashSet<URI>();
        int errors = 0;
        for (var d : diagnostics.getDiagnostics()) {
            if (d.getKind() != Diagnostic.Kind.ERROR) continue;
            if (d.getSource() == null) throw new IOException("compiler configuration error");
            invalid.add(d.getSource().toUri());
            errors++;
        }
        // javac stops reporting at 100 errors. Never trust the rest of a saturated batch.
        if (errors >= 100 && batch.size() > 1) {
            int mid = batch.size() / 2;
            parse(compiler, manager, batch.subList(0, mid), out);
            parse(compiler, manager, batch.subList(mid, batch.size()), out);
            return;
        }
        var positions = Trees.instance(task).getSourcePositions();
        for (int i = 0; i < batch.size(); i++) {
            var input = batch.get(i);
            var uri = sources.get(i).toUri();
            var unit = units.get(uri);
            if (unit == null) throw new IOException("incomplete parse");
            String prefix = input.key + "\t" + input.owner + "\t";
            String status = invalid.contains(uri) ? "syntax" : new Calls(unit, positions, out).collect(input, prefix);
            if (status != null) out.println(prefix + "\t".repeat(8) + status);
        }
    }

    static void report(Path manifest) throws IOException {
        var inputs = new ArrayList<Input>();
        var keys = new HashSet<String>();
        for (var row : read(manifest).lines().toList()) {
            String[] f = row.split("\t", -1);
            if (f.length != 3 || Arrays.stream(f).anyMatch(String::isBlank) || !keys.add(f[0])
                    || CONTROLS.matcher(f[0] + f[1]).find() || !SourceVersion.isName(f[1], SourceVersion.RELEASE_8)
                    || !f[2].endsWith(".java") || Path.of(f[2]).isAbsolute())
                throw new IOException("row " + (inputs.size() + 1) + ": expected unique key, owner and relative .java path");
            inputs.add(new Input(f[0], f[1], manifest.resolveSibling(f[2])));
        }
        if (inputs.isEmpty()) throw new IOException("empty manifest");
        var compiler = ToolProvider.getSystemJavaCompiler();
        var buffers = new ArrayList<ByteArrayOutputStream>();
        try (var manager = compiler.getStandardFileManager(null, Locale.ROOT, UTF_8)) {
            for (int i = 0; i < inputs.size(); i += 128) {
                var buffer = new ByteArrayOutputStream();
                buffers.add(buffer);
                try (var out = new PrintStream(buffer, false, UTF_8)) {
                    if (i == 0) out.println("key\towner\tmethod\tmethodLine\tline\treceiver\tcall\tarity\tslot\tcontext\tstatus");
                    parse(compiler, manager, inputs.subList(i, Math.min(i + 128, inputs.size())), out);
                }
            }
        }
        for (var buffer : buffers) buffer.writeTo(System.out);
        if (System.out.checkError()) throw new IOException("output error");
    }

    public static void main(String[] args) {
        if (args.length == 1 && args[0].equals("--help")) { System.out.println(HELP); return; }
        try {
            if (args.length != 1) throw new IOException(HELP);
            report(Path.of(args[0]));
        } catch (IOException | IllegalArgumentException e) {
            System.err.println("JavaFlow: " + e.getMessage());
            System.exit(2);
        }
    }
}
