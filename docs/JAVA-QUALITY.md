# Compare offline Java source views (NEXT)

Use a JDK 17+ with Java 8 source support, not the kit's Java 8 build JVM. From NEXT:

```sh
java -XX:-UsePerfData scripts/JavaQuality.java --help
java -XX:-UsePerfData scripts/JavaQuality.java views.tsv
```

Supply a UTF-8 manifest without a header. Each row has a label, key and two or more UTF-8
`.java` paths separated by literal tabs. Use trusted, stationary regular files without symlinks.
Paths are absolute or relative to the manifest. Keep view positions consistent across rows:

```text
sample	p/A	current/p/A.java	historical/p/A.java	extra/p/A.java
sample	p/B	current/p/B.java	historical/p/B.java
```

Stdout is UTF-8 TSV in input order. Each `file` row reports a one-based view. `choice` repeats the
first clean whole-file view (current wins ties), or `unresolved`. Each `total` counts files for
that view and times chosen; the last row counts unresolved keys. Flags can overlap:

- `syntax`: Java 8 parser error. `hard`: failure marker, no top-level type or likely stub throw.
- `flow`: irreducible or suspicious flow marker. Text matches include comments and literals.
- `missing`: a current top-level type or public method name and parameter types were not found.
  This uses parsed declarations, not resolved types; imports and parser recovery can affect it.
- `clean`: none of these flags. Exit 0 includes unresolved rows; input errors exit 2 without TSV.

The reporter only calls `JavacTask.parse()` with processing disabled. It never compiles, runs,
decompiles or changes candidates. Clean does not prove fidelity or compilation: an unreachable
`break` after a terminating switch branch can parse successfully. Check compilation separately.

[Recorded benchmark and limitations](JAVA-QUALITY-BASELINE.md)
