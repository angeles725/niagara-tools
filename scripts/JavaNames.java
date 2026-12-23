import com.sun.source.tree.*;
import com.sun.source.util.*;
import java.io.*;
import java.net.URI;
import java.nio.ByteBuffer;
import java.nio.charset.CharacterCodingException;
import java.nio.file.*;
import java.util.*;
import java.util.regex.Pattern;
import java.util.stream.*;
import javax.lang.model.SourceVersion;
import javax.tools.*;
import static java.nio.charset.StandardCharsets.UTF_8;

/** Renames only decompiler-generated locals (var12) and proves that every other token and binding is unchanged. */
public class JavaNames {
    static final String HELP = "Usage: java JavaNames views-dir new-dir";
    static final Pattern GENERATED = Pattern.compile("var\\d+(?:_\\d+)*");
    /** Also a plain var: with a number added it would look generated again. */
    static boolean generic(String s) { return s.equals("var") || GENERATED.matcher(s).matches(); }
    static final Pattern TOKEN = Pattern.compile("//[^\\n]*|/\\*.*?\\*/|\"\"\".*?\"\"\"|\"(?:\\\\.|[^\"\\\\\\n])*\"|'(?:\\\\.|[^'\\\\\\n])*'"
            + "|[\\p{javaJavaIdentifierStart}][\\p{javaJavaIdentifierPart}]*|\\d[\\w.]*|\\s+|.", Pattern.DOTALL);
    record Token(int start, String text) {}
    record Name(String text, boolean use) {}
    record Result(String path, int generated, int use, int type, String status, String text, List<String> names) {}

    /** A declared variable. Fields are kept to detect capture, but only locals can be renamed. */
    static class Variable {
        final String name; final boolean field; int position = -1; String renamed; Name origin;
        final List<Integer> uses = new ArrayList<>();
        Variable(String name, boolean field) { this.name = name; this.field = field; }
        boolean generated() { return !field && position >= 0 && GENERATED.matcher(name).matches(); }
    }

    static List<Token> tokens(String code) {
        var out = new ArrayList<Token>();
        for (var m = TOKEN.matcher(code); m.find(); ) out.add(new Token(m.start(), m.group()));
        return out;
    }

    static class Source extends SimpleJavaFileObject {
        final String code;
        Source(String code) { super(URI.create("string:///View.java"), Kind.SOURCE); this.code = code; }
        @Override public CharSequence getCharContent(boolean ignore) { return code; }
    }

    /** Lexical scopes of one parsed file, without types or inherited members. */
    static class Scopes extends TreeScanner<Void, Void> {
        final CompilationUnitTree unit; final SourcePositions positions; final NavigableMap<Integer, String> words = new TreeMap<>();
        final List<Variable> variables = new ArrayList<>(); final Map<Integer, Variable> bindings = new TreeMap<>();
        final Deque<Map<String, Variable>> scopes = new ArrayDeque<>();
        /** Bodies that may inherit fields from other files. Exposed locals, used inside one or as a case label, are not renamed. */
        final Set<Map<String, Variable>> open = Collections.newSetFromMap(new IdentityHashMap<>()); final Set<Integer> exposed;
        final Map<VariableTree, Variable> trees = new IdentityHashMap<>(); Set<String> reserved; Map<Integer, Name> hints;

        /** hints is null for reading only; otherwise it maps a declaration position to a name learned from its use. */
        Scopes(CompilationUnitTree unit, SourcePositions positions, String code, Map<Integer, Name> hints, Set<Integer> exposed) {
            this.unit = unit; this.positions = positions; this.hints = hints; this.exposed = exposed;
            for (var t : tokens(code)) if (Character.isJavaIdentifierStart(t.text.charAt(0))) words.put(t.start, t.text);
        }
        void inside(Runnable body) { scopes.push(new HashMap<>()); body.run(); scopes.pop(); }

        /** Unqualified names and real locals of one outer member: an inferred name must avoid them all. */
        Set<String> names(Tree member) {
            var out = new HashSet<String>();
            new TreeScanner<Void, Void>() {
                @Override public Void visitMethodInvocation(MethodInvocationTree t, Void v) {
                    scan(t.getTypeArguments(), v);
                    if (!(t.getMethodSelect() instanceof IdentifierTree)) scan(t.getMethodSelect(), v);
                    return scan(t.getArguments(), v);
                }
                @Override public Void visitIdentifier(IdentifierTree t, Void v) { out.add(t.getName().toString()); return null; }
                @Override public Void visitVariable(VariableTree t, Void v) { out.add(t.getName().toString()); return super.visitVariable(t, v); }
            }.scan(member, null);
            return out;
        }
        @Override public Void visitClass(ClassTree t, Void v) {
            boolean outer = reserved == null;
            scan(t.getModifiers(), v); typesOnly(t.getTypeParameters()); typeOnly(t.getExtendsClause()); typesOnly(t.getImplementsClause());
            inside(() -> {
                if (t.getSimpleName().length() == 0 || t.getExtendsClause() != null || !t.getImplementsClause().isEmpty()) open.add(scopes.peek());
                for (var m : t.getMembers()) if (m instanceof VariableTree f) scopes.peek().put(f.getName().toString(), new Variable(f.getName().toString(), true));
                for (var m : t.getMembers()) {
                    if (outer) reserved = m instanceof ClassTree ? null : names(m);
                    if (m instanceof VariableTree f) { scan(f.getModifiers(), v); typeOnly(f.getType()); scan(f.getInitializer(), v); }
                    else scan(m, v);
                    if (outer) reserved = null;
                }
            });
            return null;
        }
        @Override public Void visitMethod(MethodTree t, Void v) {
            inside(() -> {
                scan(t.getModifiers(), v); typesOnly(t.getTypeParameters()); typeOnly(t.getReturnType());
                for (var p : t.getParameters()) declare(p, null);
                typesOnly(t.getThrows()); scan(t.getBody(), v); scan(t.getDefaultValue(), v);
            });
            return null;
        }
        @Override public Void visitBlock(BlockTree t, Void v) { inside(() -> super.visitBlock(t, v)); return null; }
        @Override public Void visitForLoop(ForLoopTree t, Void v) {
            inside(() -> {
                for (var i : t.getInitializer()) if (i instanceof VariableTree d) declare(d, counter(d)); else scan(i, v);
                scan(t.getCondition(), v); scan(t.getUpdate(), v); scan(t.getStatement(), v);
            });
            return null;
        }
        @Override public Void visitEnhancedForLoop(EnhancedForLoopTree t, Void v) {
            scan(t.getExpression(), v);
            inside(() -> { declare(t.getVariable(), null); scan(t.getStatement(), v); });
            return null;
        }
        @Override public Void visitTry(TryTree t, Void v) {
            inside(() -> { scan(t.getResources(), v); scan(t.getBlock(), v); });
            scan(t.getCatches(), v); return scan(t.getFinallyBlock(), v);
        }
        @Override public Void visitCatch(CatchTree t, Void v) {
            inside(() -> { declare(t.getParameter(), new Name("exception", true)); scan(t.getBlock(), v); });
            return null;
        }
        @Override public Void visitSwitch(SwitchTree t, Void v) { scan(t.getExpression(), v); inside(() -> scan(t.getCases(), v)); return null; }
        @Override public Void visitLambdaExpression(LambdaExpressionTree t, Void v) {
            inside(() -> { for (var p : t.getParameters()) declare(p, null); scan(t.getBody(), v); });
            return null;
        }
        @Override public Void visitVariable(VariableTree t, Void v) { declare(t, null); return null; }

        /** A type names no variable. Only the annotation values inside it can. */
        void typeOnly(Tree t) {
            new TreeScanner<Void, Void>() { @Override public Void visitAnnotation(AnnotationTree a, Void v) { return Scopes.this.visitAnnotation(a, v); } }.scan(t, null);
        }
        void typesOnly(Iterable<? extends Tree> all) { if (all != null) all.forEach(this::typeOnly); }
        @Override public Void visitAnnotation(AnnotationTree t, Void v) {
            for (var a : t.getArguments()) scan(a instanceof AssignmentTree pair ? pair.getExpression() : a, v);
            return null;
        }
        @Override public Void visitParameterizedType(ParameterizedTypeTree t, Void v) { typeOnly(t); return null; }
        @Override public Void visitArrayType(ArrayTypeTree t, Void v) { typeOnly(t); return null; }
        @Override public Void visitAnnotatedType(AnnotatedTypeTree t, Void v) { typeOnly(t); return null; }
        @Override public Void visitTypeCast(TypeCastTree t, Void v) { typeOnly(t.getType()); return scan(t.getExpression(), v); }
        @Override public Void visitInstanceOf(InstanceOfTree t, Void v) {
            scan(t.getExpression(), v);
            if (t.getPattern() == null) typeOnly(t.getType()); else scan(t.getPattern(), v);
            return null;
        }
        @Override public Void visitNewArray(NewArrayTree t, Void v) {
            typeOnly(t.getType()); scan(t.getAnnotations(), v); scan(t.getDimensions(), v);
            if (t.getDimAnnotations() != null) t.getDimAnnotations().forEach(a -> scan(a, v));
            return scan(t.getInitializers(), v);
        }
        @Override public Void visitNewClass(NewClassTree t, Void v) {
            scan(t.getEnclosingExpression(), v); typesOnly(t.getTypeArguments()); typeOnly(t.getIdentifier());
            scan(t.getArguments(), v); return scan(t.getClassBody(), v);
        }
        @Override public Void visitMemberReference(MemberReferenceTree t, Void v) { typesOnly(t.getTypeArguments()); return scan(t.getQualifierExpression(), v); }
        @Override public Void visitMemberSelect(MemberSelectTree t, Void v) {
            if (!Set.of("class", "this", "super").contains(t.getIdentifier().toString())) return scan(t.getExpression(), v);
            typeOnly(t.getExpression()); return null;
        }
        /** A plain word after case is a constant of the enum or a constant local: without types, that local keeps its name. */
        @Override public Void visitCase(CaseTree t, Void v) {
            for (var e : t.getExpressions()) if (e instanceof IdentifierTree i) for (var s : scopes) {
                var d = s.get(i.getName().toString());
                if (d != null) { if (!d.field) exposed.add(d.position); break; }
            }
            return super.visitCase(t, v);
        }
        @Override public Void visitMethodInvocation(MethodInvocationTree t, Void v) {
            typesOnly(t.getTypeArguments());
            if (!(t.getMethodSelect() instanceof IdentifierTree)) scan(t.getMethodSelect(), v);
            return scan(t.getArguments(), v);
        }
        @Override public Void visitIdentifier(IdentifierTree t, Void v) {
            boolean crossed = false;
            for (var s : scopes) {
                var d = s.get(t.getName().toString()); if (d == null) { crossed |= open.contains(s); continue; }
                if (crossed && !d.field) exposed.add(d.position);
                int at = (int) positions.getStartPosition(unit, t);
                bindings.put(at, d); d.uses.add(at);
                return null;
            }
            return null;
        }
        void declare(VariableTree t, Name preferred) {
            scan(t.getModifiers(), null); typeOnly(t.getType());
            var d = new Variable(t.getName().toString(), false);
            long from = t.getType() == null ? positions.getStartPosition(unit, t) : positions.getEndPosition(unit, t.getType());
            if (from >= 0) for (var w : words.tailMap((int) from).entrySet()) if (w.getValue().equals(d.name)) { d.position = w.getKey(); break; }
            if (hints != null && d.generated() && !exposed.contains(d.position)) {
                d.origin = preferred != null ? preferred : hints.get(d.position);
                if (d.origin == null || d.origin == JavaNameHints.RESULT && telling(t) && free(type(t).text).equals(type(t).text)) d.origin = type(t);
                d.renamed = free(d.origin.text);
            }
            variables.add(d); trees.put(t, d); scopes.peek().put(d.name, d);
            scan(t.getInitializer(), null);
        }
        String free(String base) {
            var used = scopes.stream().flatMap(s -> s.values().stream()).filter(d -> !d.field).map(d -> d.renamed == null ? d.name : d.renamed).collect(Collectors.toSet());
            String name = base;
            for (int n = 2; used.contains(name) || reserved.contains(name) || SourceVersion.isKeyword(name); n++) name = base + n;
            return name;
        }
    }

    static final Map<String, String> PLAIN = Map.of("int", "intValue", "long", "longValue", "double", "doubleValue", "float", "floatValue",
            "short", "shortValue", "byte", "byteValue", "boolean", "flag", "char", "character", "String", "text", "Class", "type");

    static String lower(String s) {
        int n = 0;
        while (n < s.length() && Character.isUpperCase(s.charAt(n))) n++;
        if (n > 1 && n < s.length() && Character.isLowerCase(s.charAt(n))) n--;
        return s.substring(0, n).toLowerCase(Locale.ROOT) + s.substring(n);
    }
    static Name counter(VariableTree t) { return t.getType() != null && t.getType().toString().equals("int") ? new Name("i", true) : null; }
    /** The declared type without array, type arguments or the Niagara B and I prefixes. */
    static Name type(VariableTree t) {
        Tree type = t.getType(); boolean many = false;
        while (true) {
            if (type instanceof ArrayTypeTree a) { type = a.getType(); many = true; }
            else if (type instanceof ParameterizedTypeTree p) type = p.getType();
            else if (type instanceof AnnotatedTypeTree a) type = a.getUnderlyingType();
            else break;
        }
        if (type == null) return new Name("item", false);
        String raw = type instanceof MemberSelectTree s ? s.getIdentifier().toString() : type.toString(), base;
        if (many && type instanceof PrimitiveTypeTree) return new Name(raw + "s", false);
        if (PLAIN.containsKey(raw)) base = PLAIN.get(raw);
        else base = lower(raw.replaceFirst("^(?:BI|B|I)(?=[A-Z][a-z])", ""));
        if (!SourceVersion.isIdentifier(base) || generic(base)) base = "value";
        if (!many && SourceVersion.isKeyword(base)) base = base.equals("boolean") ? "flag" : base + "Value";
        return new Name(many ? plural(base) : base, false);
    }
    static String plural(String s) {
        return s.endsWith("s") ? s + "Array" : s.matches(".*[^aeiou]y") ? s.substring(0, s.length() - 1) + "ies" : s.matches(".*(?:x|z|ch|sh)") ? s + "es" : s + "s";
    }
    /** Types whose name says less than result: plain values, Object, the usual containers and one- or two-letter names. */
    static final Pattern VAGUE = Pattern.compile("Object|BObject|BValue|B?(?:String|Boolean|Integer|Long|Double|Float|Short|Byte|Character)|Collection|Vector|Hashtable"
            + "|(?:Array|Linked)?List|(?:Linked)?(?:Hash|Tree)?(?:Map|Set)|StringBu(?:ilder|ffer)|\\w{1,2}");
    static boolean telling(VariableTree t) {
        Tree type = t.getType();
        if (type != null && type.toString().equals("byte[]")) return true;
        while (type instanceof ArrayTypeTree || type instanceof ParameterizedTypeTree) type = type instanceof ArrayTypeTree a ? a.getType() : ((ParameterizedTypeTree) type).getType();
        return type != null && !(type instanceof PrimitiveTypeTree) && !VAGUE.matcher(type instanceof MemberSelectTree s ? s.getIdentifier() : type.toString()).matches();
    }

    static Scopes parse(JavaCompiler compiler, String code) throws IOException {
        for (var level : List.of(List.<String>of(), List.of("--source", "8"))) {
            var problems = new DiagnosticCollector<JavaFileObject>();
            var options = new ArrayList<>(List.of("-proc:none")); options.addAll(level);
            var task = (JavacTask) compiler.getTask(Writer.nullWriter(), null, problems, options, null, List.of(new Source(code)));
            var unit = task.parse().iterator().next();
            if (problems.getDiagnostics().stream().anyMatch(d -> d.getKind() == Diagnostic.Kind.ERROR)) continue;
            var scopes = new Scopes(unit, Trees.instance(task).getSourcePositions(), code, null, new HashSet<>());
            scopes.scan(unit, null);
            return scopes;
        }
        return null;
    }

    /** Every token except planned names is equal, and each name still points at the same declaration. */
    static boolean same(String before, Scopes old, Map<Integer, String> edits, String after, Scopes now) {
        var a = tokens(before); var b = tokens(after);
        if (now == null || a.size() != b.size() || old.variables.size() != now.variables.size()) return false;
        var moved = new HashMap<Integer, Integer>();
        for (int i = 0; i < a.size(); i++) {
            moved.put(a.get(i).start, b.get(i).start);
            if (!b.get(i).text.equals(edits.getOrDefault(a.get(i).start, a.get(i).text))) return false;
        }
        var index = new IdentityHashMap<Variable, Integer>();
        for (int i = 0; i < now.variables.size(); i++) {
            index.put(now.variables.get(i), i);
            if (old.variables.get(i).renamed != null && now.exposed.contains(now.variables.get(i).position)) return false;
            if (old.variables.get(i).position >= 0 && moved.get(old.variables.get(i).position) != now.variables.get(i).position) return false;
        }
        var links = new HashMap<Integer, Integer>(); var fields = new HashMap<Integer, String>();
        now.bindings.forEach((at, d) -> { if (d.field) fields.put(at, d.name); else links.put(at, index.get(d)); });
        for (int i = 0; i < old.variables.size(); i++) for (int at : old.variables.get(i).uses) if (!Objects.equals(links.remove(moved.get(at)), i)) return false;
        for (var e : old.bindings.entrySet()) if (e.getValue().field && !e.getValue().name.equals(fields.remove(moved.get(e.getKey())))) return false;
        return links.isEmpty() && fields.isEmpty();
    }

    static Result rename(JavaCompiler compiler, Path root, Path file) {
        String path = root.relativize(file).toString().replace(File.separatorChar, '/'), code;
        try { code = UTF_8.newDecoder().decode(ByteBuffer.wrap(Files.readAllBytes(file))).toString(); }
        catch (CharacterCodingException e) { return new Result(path, 0, 0, 0, "encoding", null, List.of()); }
        catch (IOException e) { throw new UncheckedIOException(e); }
        try {
            var plain = parse(compiler, code);
            if (plain == null) return new Result(path, 0, 0, 0, "syntax", null, List.of());
            var old = new Scopes(plain.unit, plain.positions, code, new JavaNameHints(plain).collect(), plain.exposed);
            old.scan(old.unit, null);
            var edits = new TreeMap<Integer, String>(); var names = new ArrayList<String>(); int use = 0, type = 0;
            int generated = (int) old.variables.stream().filter(Variable::generated).count();
            for (var d : old.variables) {
                if (d.renamed == null) continue;
                edits.put(d.position, d.renamed); for (int at : d.uses) edits.put(at, d.renamed);
                if (d.origin.use) use++; else type++;
                names.add(path + "\t" + old.unit.getLineMap().getLineNumber(d.position) + "\t" + d.name + "\t" + d.renamed + "\t" + (d.origin.use ? "use" : "type"));
            }
            if (edits.isEmpty()) return new Result(path, generated, 0, 0, "unchanged", code, names);
            var out = new StringBuilder();
            for (var t : tokens(code)) out.append(edits.getOrDefault(t.start, t.text));
            String text = out.toString();
            if (!same(code, old, edits, text, parse(compiler, text))) return new Result(path, generated, 0, 0, "unproved", null, List.of());
            text += (text.endsWith("\n") ? "" : "\n") + "// JavaNames: " + (use + type) + " local names here are inferred, see names.tsv\n";
            return new Result(path, generated, use, type, "renamed", text, names);
        } catch (IOException e) { throw new UncheckedIOException(e); }
        catch (StackOverflowError e) { return new Result(path, 0, 0, 0, "too-deep", null, List.of()); }
    }

    static int fail(String message) { System.err.println("JavaNames: " + message); return 2; }

    static int run(String[] args) throws Exception {
        if (args.length == 1 && args[0].equals("--help")) { System.out.println(HELP); return 0; }
        if (args.length != 2) return fail(HELP);
        Path in = Path.of(args[0]), out = Path.of(args[1]);
        if (!Files.isDirectory(in)) return fail("not a directory: " + in);
        if (Files.exists(out, LinkOption.NOFOLLOW_LINKS)) return fail("output already exists: " + out);
        if (out.toAbsolutePath().normalize().startsWith(in.toRealPath()) || out.toAbsolutePath().normalize().startsWith(in.toAbsolutePath().normalize())) return fail("output must be outside the input");
        List<Path> files;
        try (var walk = Files.walk(in)) { files = walk.filter(p -> p.toString().endsWith(".java") && Files.isRegularFile(p, LinkOption.NOFOLLOW_LINKS)).sorted().toList(); }
        Files.createDirectories(out);
        var compiler = ToolProvider.getSystemJavaCompiler(); var stdout = new PrintStream(new FileOutputStream(FileDescriptor.out), false, UTF_8);
        stdout.println("path\tgenerated\tfromUse\tfromType\tstatus");
        try (var names = Files.newBufferedWriter(out.resolve("names.tsv"))) {
            names.write("path\tline\told\tnew\torigin\n");
            for (int at = 0; at < files.size(); at += 512) {
                for (var r : files.subList(at, Math.min(files.size(), at + 512)).parallelStream().map(f -> rename(compiler, in, f)).toList()) {
                    stdout.println(r.path + "\t" + r.generated + "\t" + r.use + "\t" + r.type + "\t" + r.status);
                    for (var n : r.names) names.write(n + "\n");
                    if (r.text == null) continue;
                    Path to = out.resolve(r.path); Files.createDirectories(to.getParent()); Files.writeString(to, r.text);
                }
            }
        }
        stdout.flush();
        return stdout.checkError() ? 2 : 0;
    }

    public static void main(String[] args) throws Exception { System.exit(run(args)); }
}
