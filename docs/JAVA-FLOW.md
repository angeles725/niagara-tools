# Navigate Java method calls (NEXT)

In the [isolated lab](../n4-platform/docs/ISOLATION-POLICY.md), use a JDK 17+ with Java 8 source support:

```sh
java -XX:-UsePerfData -Djava.io.tmpdir="$TMPDIR" scripts/JavaFlow.java views.tsv
```

Use `--help` for usage. Supply the [JavaHierarchy manifest](JAVA-HIERARCHY.md): headerless UTF-8 TSV,
unique key, expected qualified top-level owner, relative `.java` path from the manifest (`..` allowed).
Keep all inputs stationary, regular, UTF-8 and free of symlinks. Invalid inputs exit 2 without TSV.
`JavacTask.parse()` uses `-proc:none --source 8` in batches of up to 128. The manifest, one batch
and buffered output must fit in memory. No compilation, execution or edits of the input sources.

Private UTF-8 TSV, in manifest order: `key owner method methodLine line receiver call arity slot context status`.
Exit 0 includes one row per invocation (`call` status), outer before nested, or just key, owner and status:
`syntax` (parse error), `owner-mismatch`, `ambiguous` (same owner twice in one file) or `empty` (no calls).

- Only direct public or protected methods with bodies, including implicit public interface methods.
  No constructors, field or class initializers, nested types or lambda bodies. No expression text or values.
- `method` is the name; `methodLine` is the declaration start as `line:column` to distinguish overloads.
  `line` is the invocation start. Positions are one-based. `call` is the name; `arity` counts arguments.
- `receiver` is `this` (also implicit), `super`, a simple identifier or `?` for complex expressions.
- `slot` is `x` for first argument `x` or `this.x` on implicit or explicit `this` only. Match exactly
  `get` (one argument) or `set` (two or three), optionally suffixed `Boolean`, `Int`, `Long`, `Float`,
  `Double` or `String`. Otherwise blank. Same-spelled unrelated methods and local names can match.
- `context` is `plain` or the nearest lexical `if-test:N`, `then:N` or `else:N`, where N is the
  condition's start line. It describes nesting, not evaluation order, reachability or data flow.

These are reading aids only. No symbol resolution, property identification, runtime behavior or
fidelity to original source is established. Check each candidate in the relevant view and version.
