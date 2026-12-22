import com.sun.source.tree.*;
import com.sun.source.util.*;
import java.io.*;
import java.net.URI;
import java.nio.file.*;
import java.util.*;
import java.util.regex.Pattern;
import javax.lang.model.SourceVersion;
import javax.lang.model.element.Modifier;
import javax.tools.*;
import static java.nio.charset.StandardCharsets.UTF_8;

/** Declaration hints, without attribution or argument type guesses. */
public class JavaTargets {
    static final String HELP = "Usage: java JavaTargets views.tsv hierarchy.tsv calls.tsv";
    static final String HIERARCHY = "key\towner\tkind\tname\tline\ttarget\tstatus";
    static final String CALLS = "key\towner\tmethod\tmethodLine\tline\treceiver\tcall\tarity\tslot\tcontext\tstatus";
    static final Pattern POSITION = Pattern.compile("[1-9][0-9]*:[1-9][0-9]*");
    static final Pattern CONTEXT = Pattern.compile("plain|(?:if-test|then|else):[1-9][0-9]*");
    record Method(int arity, boolean variable, boolean hidden, boolean local, String position, boolean caller) {}

    // Compare the extends spelling used by JavaHierarchy, without annotations or type arguments.
    static String baseName(Tree t) {
        if (t instanceof ParameterizedTypeTree p) return baseName(p.getType());
        if (t instanceof AnnotatedTypeTree a) return baseName(a.getUnderlyingType());
        if (t instanceof MemberSelectTree s) return baseName(s.getExpression()) + "." + s.getIdentifier();
        return t instanceof IdentifierTree i ? i.getName().toString() : null;
    }

    static class View {
        final JavaFlow.Input input;
        final String pkg;
        final Map<String, List<Method>> methods = new HashMap<>();
        String status = "owner-mismatch", flow, parent;
        boolean typed, extended;
        View base;

        View(JavaFlow.Input input) {
            this.input = input;
            pkg = input.owner().substring(0, input.owner().lastIndexOf('.') + 1);
        }

        void index(CompilationUnitTree unit, SourcePositions positions) {
            String prefix = unit.getPackageName() == null ? "" : unit.getPackageName() + ".";
            ClassTree owner = null;
            for (var tree : unit.getTypeDecls()) {
                if (!(tree instanceof ClassTree c) || !input.owner().equals(prefix + c.getSimpleName())) continue;
                if (owner != null) { status = "ambiguous"; return; }
                owner = c;
            }
            if (owner == null) return;
            status = "ok";
            parent = baseName(owner.getExtendsClause());
            var lines = unit.getLineMap();
            for (var tree : owner.getMembers()) {
                if (!(tree instanceof MethodTree m) || m.getReturnType() == null) continue;
                var flags = m.getModifiers().getFlags();
                boolean local = owner.getKind() != Tree.Kind.INTERFACE && !flags.contains(Modifier.PUBLIC)
                        && !flags.contains(Modifier.PROTECTED);
                var params = m.getParameters();
                int n = params.size();
                // The public tree API represents varargs as arrays; javac prints the ellipsis.
                Tree last = n == 0 ? null : params.get(n - 1).getType();
                while (last instanceof AnnotatedTypeTree a) last = a.getUnderlyingType();
                boolean variable = last instanceof ArrayTypeTree && params.get(n - 1).toString().contains("...");
                long start = positions.getStartPosition(unit, m);
                String pos = lines.getLineNumber(start) + ":" + lines.getColumnNumber(start);
                methods.computeIfAbsent(m.getName().toString(), k -> new ArrayList<>())
                        .add(new Method(n, variable, flags.contains(Modifier.PRIVATE), local, pos,
                                !local && m.getBody() != null));
            }
        }
    }

    static void parse(JavaCompiler compiler, JavaFileManager manager, List<View> batch) throws IOException {
        var files = new ArrayList<JavaFlow.Source>();
        var pending = new HashMap<URI, View>();
        for (var v : batch) {
            var file = new JavaFlow.Source(files.size(), v.input.path());
            files.add(file);
            pending.put(file.toUri(), v);
        }
        var diagnostics = new DiagnosticCollector<JavaFileObject>();
        var task = (JavacTask) compiler.getTask(null, manager, diagnostics,
                List.of("-proc:none", "--source", "8"), null, files);
        var units = task.parse();
        int errors = 0;
        for (var d : diagnostics.getDiagnostics()) {
            if (d.getKind() != Diagnostic.Kind.ERROR) continue;
            require(d.getSource() != null, "parser");
            pending.get(d.getSource().toUri()).status = "syntax";
            errors++;
        }
        if (errors >= 100 && batch.size() > 1) {
            int mid = batch.size() / 2;
            parse(compiler, manager, batch.subList(0, mid));
            parse(compiler, manager, batch.subList(mid, batch.size()));
            return;
        }
        var positions = Trees.instance(task).getSourcePositions();
        for (var unit : units) {
            var v = pending.remove(unit.getSourceFile().toUri());
            if (!v.status.equals("syntax")) v.index(unit, positions);
        }
        require(pending.isEmpty(), "parse");
    }

    static void require(boolean ok, String input) throws IOException {
        if (!ok) throw new IOException("invalid " + input);
    }

    final Map<String, View> views = new LinkedHashMap<>();
    final Set<Call> queries = new LinkedHashSet<>();

    void manifest(Path path) throws IOException {
        for (String row : JavaFlow.read(path).lines().toList()) {
            var f = row.split("\t", -1);
            require(f.length == 3 && !f[0].isBlank() && !views.containsKey(f[0])
                    && !JavaFlow.CONTROLS.matcher(f[0] + f[1]).find() && SourceVersion.isName(f[1], SourceVersion.RELEASE_8)
                    && f[2].endsWith(".java") && !Path.of(f[2]).isAbsolute(), "manifest");
            views.put(f[0], new View(new JavaFlow.Input(f[0], f[1], path.resolveSibling(f[2]))));
        }
        require(!views.isEmpty(), "manifest");
        var compiler = ToolProvider.getSystemJavaCompiler();
        var all = List.copyOf(views.values());
        try (var manager = compiler.getStandardFileManager(null, Locale.ROOT, UTF_8)) {
            for (int i = 0; i < all.size(); i += 128)
                parse(compiler, manager, all.subList(i, Math.min(i + 128, all.size())));
        }
    }

    static int number(String s) {
        if (s.isEmpty() || s.length() > 1 && s.startsWith("0")) return -1;
        try { return s.charAt(0) == '+' ? -1 : Integer.parseUnsignedInt(s); }
        catch (NumberFormatException e) { return -1; }
    }

    boolean hierarchy(View v, String[] f) {
        String name = f[3], target = f[5], status = f[6];
        if (f[2].equals("type")) {
            if (v.typed || !target.isEmpty() || !status.equals(v.status)) return false;
            v.typed = true;
            return status.equals("ok") ? (v.pkg + name).equals(v.input.owner()) && number(f[4]) > 0
                    : name.isEmpty() && f[4].isEmpty();
        }
        if (!v.typed || !v.status.equals("ok") || number(f[4]) < 1 || !SourceVersion.isName(name, SourceVersion.RELEASE_8))
            return false;
        if (Set.of("property", "action", "topic").contains(f[2])) return target.isEmpty() && status.equals("declared");
        if (!f[2].equals("extends") && !f[2].equals("implements")) return false;
        var dest = views.get(target);
        if (target.isEmpty()) {
            if (!status.equals("unresolved") && !status.equals("ambiguous")) return false;
        } else {
            if (dest == null || !dest.status.equals("ok")) return false;
            String owner = dest.input.owner();
            if (!switch (status) {
                case "qualified" -> owner.equals(name);
                case "package" -> owner.equals(v.pkg + name);
                case "import", "wildcard" -> owner.equals(dest.pkg + name);
                default -> false;
            }) return false;
        }
        if (f[2].equals("extends")) {
            if (v.extended || !name.equals(v.parent)) return false;
            v.extended = true;
            v.base = dest;
        }
        return true;
    }

    static boolean identifier(String s) {
        return SourceVersion.isIdentifier(s) && !SourceVersion.isKeyword(s, SourceVersion.RELEASE_8)
                && !JavaFlow.CONTROLS.matcher(s).find();
    }

    boolean call(View v, String[] f) {
        if (v.flow != null && !v.flow.equals("call")) return false;
        if (!f[10].equals("call")) {
            if (v.flow != null || !f[10].equals(v.status.equals("ok") ? "empty" : v.status)) return false;
            for (int i = 2; i < 10; i++) if (!f[i].isEmpty()) return false;
            v.flow = f[10];
            return true;
        }
        int arity = number(f[7]);
        if (!v.status.equals("ok") || !identifier(f[2]) || !POSITION.matcher(f[3]).matches() || number(f[4]) < 1
                || !(f[5].equals("?") || f[5].equals("this") || f[5].equals("super") || identifier(f[5]))
                || !identifier(f[6]) || arity < 0
                || !(f[8].isEmpty() || identifier(f[8])) || !CONTEXT.matcher(f[9]).matches()) return false;
        boolean found = false;
        for (var m : v.methods.getOrDefault(f[2], List.of())) if (m.caller && m.position.equals(f[3])) found = true;
        if (!found) return false;
        v.flow = "call";
        if (f[5].equals("this")) queries.add(new Call(v, f[6], arity));
        return true;
    }

    void table(Path path, boolean calls) throws IOException {
        String kind = calls ? "calls" : "hierarchy";
        for (Path p = path.toAbsolutePath(); p != null; p = p.getParent()) require(!Files.isSymbolicLink(p), kind);
        require(Files.isRegularFile(path, LinkOption.NOFOLLOW_LINKS), kind);
        try (var stream = Files.newInputStream(path, LinkOption.NOFOLLOW_LINKS);
             var in = new BufferedReader(new InputStreamReader(stream, UTF_8.newDecoder()))) {
            require((calls ? CALLS : HIERARCHY).equals(in.readLine()), kind);
            for (String row; (row = in.readLine()) != null;) {
                var f = row.split("\t", -1);
                var v = views.get(f[0]);
                require(f.length == (calls ? 11 : 7) && v != null && v.input.owner().equals(f[1])
                        && (calls ? call(v, f) : hierarchy(v, f)), kind);
            }
        }
        for (var v : views.values()) require(calls ? v.flow != null : v.typed && v.extended == (v.parent != null), kind);
    }

    record Call(View caller, String name, int arity) {
        String resolve() {
            var seen = new HashSet<View>();
            boolean samePackage = true, hidden = false, variable = false, ambiguous = false;
            String match = null;
            for (View v = caller; v != null; v = v.base) {
                if (!seen.add(v)) return "\t\tcycle";
                samePackage &= caller.pkg.equals(v.pkg);
                for (var m : v.methods.getOrDefault(name, List.of())) {
                    if (m.variable ? arity < m.arity - 1 : arity != m.arity) continue;
                    if (v != caller && (m.hidden || m.local && !samePackage)) hidden = true;
                    else if (m.variable) variable = true;
                    else if (match != null) ambiguous = true;
                    else match = v.input.key() + "\t" + m.position + "\tunique";
                }
            }
            if (variable) return "\t\tvarargs";
            if (ambiguous) return "\t\tambiguous";
            if (match != null) return match;
            return hidden ? "\t\tinaccessible" : "\t\tmissing";
        }
    }

    void report(String[] args) throws IOException {
        manifest(Path.of(args[0]));
        table(Path.of(args[1]), false);
        table(Path.of(args[2]), true);
        var out = new PrintStream(System.out, false, UTF_8);
        out.println("key\towner\tcall\tarity\ttarget\tmethodLine\tstatus");
        for (var q : queries) {
            var input = q.caller.input;
            out.println(String.join("\t", input.key(), input.owner(), q.name, Integer.toString(q.arity), q.resolve()));
        }
        if (out.checkError()) throw new IOException("output error");
    }

    public static void main(String[] args) {
        if (args.length == 1 && args[0].equals("--help")) { System.out.println(HELP); return; }
        try {
            if (args.length != 3) throw new IOException(HELP);
            new JavaTargets().report(args);
        } catch (IOException | IllegalArgumentException e) {
            System.err.println("JavaTargets: " + e.getMessage());
            System.exit(2);
        }
    }
}
