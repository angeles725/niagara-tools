import com.sun.source.tree.*;
import com.sun.source.util.TreeScanner;
import java.util.*;
import java.util.regex.Pattern;
import javax.lang.model.SourceVersion;

/** Learns names for generated locals from where a value comes from and where it goes. Suggestions, not facts. */
class JavaNameHints extends TreeScanner<Void, Void> {
    static final Pattern GETTER = Pattern.compile("(?:get|is|has|to|as|make|create|find|read|load|resolve)([A-Z]\\w+)");
    static final Map<String, String> SLOTS = Map.of("getSlot", "Slot", "getProperty", "Property", "getAction", "Action", "getTopic", "Topic", "get", "Value");
    final JavaNames.Scopes scopes;
    /** Best hint per declaration position; a lower rank wins, then the first in the file. */
    final Map<Integer, JavaNames.Name> best = new HashMap<>();
    final Map<Integer, Integer> ranks = new HashMap<>();
    final Set<JavaNames.Variable> parameters = new HashSet<>();
    /** How many values a local gets, the locals with two different destinations, those cast on the way, and the declared type of each. */
    final Map<Integer, Integer> values = new HashMap<>();
    final Set<Integer> disputed = new HashSet<>(), cast = new HashSet<>();
    final Map<JavaNames.Variable, Tree> types = new HashMap<>();
    /** The weakest hint: a type that says more replaces it. */
    static final JavaNames.Name RESULT = new JavaNames.Name("result", true);

    JavaNameHints(JavaNames.Scopes scopes) { this.scopes = scopes; scopes.trees.forEach((t, d) -> types.put(d, t.getType())); }
    Map<Integer, JavaNames.Name> collect() {
        scan(scopes.unit, null);
        for (int at : disputed) if ((values.getOrDefault(at, 0) > 1 || cast.contains(at)) && destination(ranks.get(at))) best.remove(at);
        return best;
    }
    static boolean destination(int rank) { return rank == 3 || rank == 4; }

    void hint(JavaNames.Variable d, int rank, JavaNames.Name name) {
        if (d != null && name != null && destination(rank) && best.containsKey(d.position) && destination(ranks.get(d.position)) && !best.get(d.position).equals(name)) disputed.add(d.position);
        if (d == null || name == null || !d.generated() || ranks.getOrDefault(d.position, 99) <= rank) return;
        ranks.put(d.position, rank); best.put(d.position, name);
    }
    /** A value sent to a field or a setter. */
    void sent(Tree value, int rank, JavaNames.Name name) {
        var d = local(value); if (d != null && value instanceof TypeCastTree) cast.add(d.position);
        hint(d, rank, name);
    }
    /** The local read by an expression, ignoring casts and parentheses. */
    JavaNames.Variable local(Tree e) {
        return plain(e) instanceof IdentifierTree i ? scopes.bindings.get((int) scopes.positions.getStartPosition(scopes.unit, i)) : null;
    }
    static Tree plain(Tree e) {
        while (true) {
            if (e instanceof TypeCastTree c) e = c.getExpression();
            else if (e instanceof ParenthesizedTree p) e = p.getExpression();
            else return e;
        }
    }
    static String last(Tree e) {
        return e instanceof MemberSelectTree s ? s.getIdentifier().toString() : e instanceof IdentifierTree i ? i.getName().toString() : "";
    }
    static JavaNames.Name word(String s) { return new JavaNames.Name(s, true); }
    /** A member name spelled as a local: no f_, m_, s_ or _ prefix, and MAX_VALUE as maxValue. */
    static String spell(String s) {
        s = s.replaceFirst("^[fms]?_+(?=[A-Za-z])", "");
        return s.contains("_") && s.equals(s.toUpperCase(Locale.ROOT))
                ? Pattern.compile("_+(.?)").matcher(s.toLowerCase(Locale.ROOT)).replaceAll(m -> m.group(1).toUpperCase(Locale.ROOT)) : s;
    }
    /** Rejects one- and two-letter names, which obfuscated members often have, and object, which says less than any type. */
    static JavaNames.Name use(String member) {
        String s = spell(member);
        return s.length() > 2 && !s.equalsIgnoreCase("object") && SourceVersion.isIdentifier(s) && !JavaNames.generic(JavaNames.lower(s)) ? word(JavaNames.lower(s)) : null;
    }
    static JavaNames.Name origin(Tree value) {
        var e = plain(value);
        if (e instanceof MemberSelectTree s) return s.getIdentifier().contentEquals("class") ? null : use(last(s));
        if (!(e instanceof MethodInvocationTree call)) return null;
        String name = last(call.getMethodSelect());
        if (SLOTS.containsKey(name) && !call.getArguments().isEmpty() && call.getArguments().get(0) instanceof LiteralTree l
                && l.getValue() instanceof String key && SourceVersion.isIdentifier(key)) return word(JavaNames.lower(key) + SLOTS.get(name));
        if (name.equals("size") || name.equals("length") || name.equals("iterator")) return word(name);
        var getter = GETTER.matcher(name);
        return getter.matches() ? use(getter.group(1)) : null;
    }

    /** entries, boxes and names give entry, box and name; anything else gives null. */
    static String singular(String s) {
        if (s.length() < 5 || !s.endsWith("s") || s.endsWith("ss") || s.endsWith("us") || s.endsWith("eries")) return null;
        if (s.endsWith("ies")) return s.substring(0, s.length() - 3) + "y";
        return s.substring(0, s.length() - (s.endsWith("sses") || s.endsWith("xes") || s.endsWith("shes") ? 2 : 1));
    }
    /** The second argument of a Niagara setter that adds no value: null, a Context constant or a local declared as Context. */
    boolean context(Tree e) {
        return plain(e) instanceof LiteralTree l ? l.getValue() == null : plain(e) instanceof MemberSelectTree s ? last(s.getExpression()).equals("Context")
                : last(types.get(local(e))).equals("Context");
    }

    @Override public Void visitVariable(VariableTree t, Void v) {
        if (t.getInitializer() != null && scopes.trees.get(t) != null) values.merge(scopes.trees.get(t).position, 1, Integer::sum);
        hint(scopes.trees.get(t), 1, origin(t.getInitializer()));
        return super.visitVariable(t, v);
    }
    @Override public Void visitMethod(MethodTree t, Void v) {
        String name = t.getName().toString(); parameters(t.getParameters());
        if (t.getParameters().size() == 1) hint(scopes.trees.get(t.getParameters().get(0)), 2, name.equals("equals") ? word("other") : name.startsWith("set") ? use(name.substring(3)) : null);
        return super.visitMethod(t, v);
    }
    @Override public Void visitEnhancedForLoop(EnhancedForLoopTree t, Void v) {
        var e = plain(t.getExpression()); String name = last(e instanceof MethodInvocationTree call ? call.getMethodSelect() : e);
        var getter = GETTER.matcher(name); if (getter.matches()) name = getter.group(1);
        if (singular(name) != null) hint(scopes.trees.get(t.getVariable()), 1, use(singular(name)));
        return super.visitEnhancedForLoop(t, v);
    }
    @Override public Void visitAssignment(AssignmentTree t, Void v) {
        var target = local(t.getVariable());
        if (target != null && !target.field) values.merge(target.position, 1, Integer::sum);
        if (t.getVariable() instanceof MemberSelectTree || target != null && target.field) sent(t.getExpression(), 3, use(last(t.getVariable())));
        return super.visitAssignment(t, v);
    }
    @Override public Void visitMethodInvocation(MethodInvocationTree t, Void v) {
        String name = last(t.getMethodSelect()); int count = t.getArguments().size();
        if (name.startsWith("set") && (count == 1 || count == 2 && context(t.getArguments().get(1)))) sent(t.getArguments().get(0), 4, use(name.substring(3)));
        return super.visitMethodInvocation(t, v);
    }
    @Override public Void visitArrayAccess(ArrayAccessTree t, Void v) {
        hint(local(step(t.getIndex()) ? ((UnaryTree) plain(t.getIndex())).getExpression() : t.getIndex()), 5, word("index"));
        return super.visitArrayAccess(t, v);
    }
    static boolean step(Tree e) {
        return Set.of(Tree.Kind.POSTFIX_INCREMENT, Tree.Kind.PREFIX_INCREMENT, Tree.Kind.POSTFIX_DECREMENT, Tree.Kind.PREFIX_DECREMENT).contains(plain(e).getKind());
    }
    /** An increment on its own counts; one whose value is used moves a cursor. */
    @Override public Void visitExpressionStatement(ExpressionStatementTree t, Void v) {
        if (t.getExpression() instanceof UnaryTree u && (u.getKind() == Tree.Kind.POSTFIX_INCREMENT || u.getKind() == Tree.Kind.PREFIX_INCREMENT)) hint(local(u.getExpression()), 6, word("count"));
        return super.visitExpressionStatement(t, v);
    }
    /** A local that the condition reads and the update steps is a position in the loop, not a count. */
    @Override public Void visitForLoop(ForLoopTree t, Void v) {
        var read = new HashSet<JavaNames.Variable>();
        new TreeScanner<Void, Void>() { @Override public Void visitIdentifier(IdentifierTree i, Void w) { read.add(local(i)); return null; } }.scan(t.getCondition(), null);
        for (var u : t.getUpdate()) if (step(u.getExpression())) { var d = local(((UnaryTree) plain(u.getExpression())).getExpression()); if (read.contains(d)) hint(d, 5, word("index")); }
        return super.visitForLoop(t, v);
    }
    @Override public Void visitLambdaExpression(LambdaExpressionTree t, Void v) { parameters(t.getParameters()); return super.visitLambdaExpression(t, v); }
    void parameters(List<? extends VariableTree> list) { for (var p : list) parameters.add(scopes.trees.get(p)); }
    /** A returned local is a result; a returned parameter is still an input. */
    @Override public Void visitReturn(ReturnTree t, Void v) {
        var d = local(t.getExpression()); if (!parameters.contains(d)) hint(d, 7, RESULT);
        return super.visitReturn(t, v);
    }
}
