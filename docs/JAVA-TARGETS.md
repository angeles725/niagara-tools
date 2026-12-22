# Follow Java `this` calls (NEXT)

In the [isolated lab](../n4-platform/docs/ISOLATION-POLICY.md), use JDK 17+ with Java 8 source support.
Use one unchanged [manifest and hierarchy](JAVA-HIERARCHY.md) and its [calls](JAVA-FLOW.md).
All inputs must be regular UTF-8 files without symlinks. Keep the results private.

```sh
javac -J-XX:-UsePerfData -J-Djava.io.tmpdir="$TMPDIR" -proc:none -d "$TMPDIR/classes" \
  scripts/JavaFlow.java scripts/JavaTargets.java
java -XX:-UsePerfData -Djava.io.tmpdir="$TMPDIR" -cp "$TMPDIR/classes" JavaTargets views.tsv hierarchy.tsv calls.tsv
```

`--help` prints usage. On success (exit 0), stdout is UTF-8 TSV:
`key owner call arity target methodLine status`. Each distinct `key call arity` appears once, in first
occurrence order, only for implicit or explicit `this`. Invalid inputs (including inconsistent owner
labels or unknown keys) exit 2 without TSV. Checks cannot detect every stale or edited row.

- `unique`: target key and one-based declaration start `line:column` for one visible fixed-arity match.
  Include private methods on the caller, package access through an unbroken same-package chain,
  and empty or abstract declarations. No constructors, nested types or interface edges.
- Otherwise both target cells are blank: `cycle`, `varargs` (enough arguments for the fixed prefix),
  `ambiguous` (multiple visible matches, even overrides), `inaccessible` or `missing`.
  An ellipsis in an array parameter annotation can also cause conservative abstention.

Only supplied superclass links count; an unresolved edge ends the search. These are reading hints,
not type checks, dispatch predictions or fidelity evidence. No argument types, literals or bodies
are reported. Only `JavacTask.parse()` runs on views (`-proc:none --source 8`, batches up to 128).
The declaration index, one batch and distinct queries must fit in memory; call rows are streamed.
