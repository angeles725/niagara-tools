# Direct Java navigation candidates (NEXT)

In the [isolated lab](../n4-platform/docs/ISOLATION-POLICY.md), use a JDK 17+ that supports Java 8 source:

```sh
java -XX:-UsePerfData -Djava.io.tmpdir="$TMPDIR" scripts/JavaHierarchy.java views.tsv
```

Headerless UTF-8 TSV: unique key, expected fully qualified top-level owner, relative `.java` path
(from the manifest; `..` allowed). Keep inputs stationary, regular, UTF-8 and free of symlinks.
Invalid input exits 2 without TSV. Exit 0 includes parser failures as data. Only `JavacTask.parse()`
with `-proc:none --source 8` runs on inputs, in batches of up to 128. No resolution, compilation,
execution or writes to sources. The manifest and navigation rows must fit in memory.

Private UTF-8 TSV: `key owner kind name line target status` in manifest order. Lines start at 1; absent cells are empty.

- `type`: simple name and `ok`. A parser error (`syntax`), missing owner (`owner-mismatch`) or
  repeated owner in one file (`ambiguous`) gives just this row with name and line empty.
- `extends`: explicit superclass. `implements`: interfaces, including interface parents. Names omit
  type arguments and annotations. Dotted names require an exact match (`qualified`); simple names
  try explicit `import`, same `package`, then non-static `wildcard`. No global short-name fallback.
  Explicit imports block fallback even if missing or static. Only one valid manifest match yields
  a target key. Conflicts and duplicate owners give `ambiguous`; absent or invalid matches give
  `unresolved`. These links are candidates, not proof of type identity or fidelity.
- `property`, `action`, `topic`: direct public static fields (including implicit interface fields)
  spelled Property, Action or Topic, optionally prefixed by `javax.baja.sys.`. Name is the field,
  status `declared`. No inferred direction, runtime behavior or inherited slots.

Only direct edges are reported. Callers following them must detect cycles and check artifact versions.
