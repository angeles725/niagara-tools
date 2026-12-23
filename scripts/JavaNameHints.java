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

    JavaNameHints(JavaNames.Scopes scopes) { this.scopes = scopes; }
    Map<Integer, JavaNames.Name> collect() { scan(scopes.unit, null); return best; }

    void hint(JavaNames.Variable d, int rank, JavaNames.Name name) {
        if (d == null || name == null || !d.generated() || ranks.getOrDefault(d.position, 99) <= rank) return;
        ranks.put(d.position, rank); best.put(d.position, name);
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
    /** Rejects one- and two-letter names, which obfuscated members often have. */
    static JavaNames.Name use(String s) {
        return s.length() > 2 && SourceVersion.isIdentifier(s) && !JavaNames.GENERATED.matcher(s).matches() ? word(JavaNames.lower(s)) : null;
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

    @Override public Void visitVariable(VariableTree t, Void v) { hint(scopes.trees.get(t), 1, origin(t.getInitializer())); return super.visitVariable(t, v); }
    @Override public Void visitMethod(MethodTree t, Void v) {
        String name = t.getName().toString(); parameters(t.getParameters());
        if (t.getParameters().size() == 1) hint(scopes.trees.get(t.getParameters().get(0)), 2, name.equals("equals") ? word("other") : name.startsWith("set") ? use(name.substring(3)) : null);
        return super.visitMethod(t, v);
    }
    @Override public Void visitEnhancedForLoop(EnhancedForLoopTree t, Void v) {
        var e = plain(t.getExpression()); String name = last(e instanceof MethodInvocationTree call ? call.getMethodSelect() : e);
        var getter = GETTER.matcher(name); if (getter.matches()) name = getter.group(1);
        if (name.length() > 4 && name.endsWith("s") && !name.endsWith("ss") && !name.endsWith("us")) hint(scopes.trees.get(t.getVariable()), 1, use(name.substring(0, name.length() - 1)));
        return super.visitEnhancedForLoop(t, v);
    }
    @Override public Void visitAssignment(AssignmentTree t, Void v) {
        var target = local(t.getVariable());
        if (t.getVariable() instanceof MemberSelectTree || target != null && target.field) hint(local(t.getExpression()), 3, use(last(t.getVariable())));
        return super.visitAssignment(t, v);
    }
    @Override public Void visitMethodInvocation(MethodInvocationTree t, Void v) {
        String name = last(t.getMethodSelect()); int count = t.getArguments().size();
        if (name.startsWith("set") && (count == 1 || count == 2)) hint(local(t.getArguments().get(0)), 4, use(name.substring(3)));
        return super.visitMethodInvocation(t, v);
    }
    @Override public Void visitArrayAccess(ArrayAccessTree t, Void v) { hint(local(t.getIndex()), 5, word("index")); return super.visitArrayAccess(t, v); }
    @Override public Void visitUnary(UnaryTree t, Void v) {
        if (t.getKind() == Tree.Kind.POSTFIX_INCREMENT || t.getKind() == Tree.Kind.PREFIX_INCREMENT) hint(local(t.getExpression()), 6, word("count"));
        return super.visitUnary(t, v);
    }
    @Override public Void visitLambdaExpression(LambdaExpressionTree t, Void v) { parameters(t.getParameters()); return super.visitLambdaExpression(t, v); }
    void parameters(List<? extends VariableTree> list) { for (var p : list) parameters.add(scopes.trees.get(p)); }
    /** A returned local is a result; a returned parameter is still an input. */
    @Override public Void visitReturn(ReturnTree t, Void v) {
        var d = local(t.getExpression()); if (!parameters.contains(d)) hint(d, 7, word("result"));
        return super.visitReturn(t, v);
    }
}
