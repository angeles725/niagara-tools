# Compare declarations for a local reading guide (NEXT)

From the [isolated lab](../n4-platform/docs/ISOLATION-POLICY.md), use a JDK 17+ supporting Java 8 source:

```sh
java -XX:-UsePerfData -Djava.io.tmpdir="$TMPDIR" scripts/JavaReference.java pairs.tsv
```

One headerless UTF-8 TSV row per pair: key, fully qualified top-level owner, docSource `.java` path,
candidate `.java` path. Use unique keys and paths relative to the manifest. Keep all inputs stationary,
regular, UTF-8 and free of symlinks. Invalid input exits 2 without TSV. Exit 0 includes differences.
Only `JavacTask.parse()` runs with `-proc:none`, 64 pairs per batch. No compilation or execution of
inputs, classpath resolution or source writes. The manifest and output must fit in memory.

Stdout is UTF-8 TSV with header:
`key owner kind signature parameters summary referenceLine candidateLine status` (tabs).
Lines start at 1; absent values are empty. Backslash, tab, CR and LF become `\\`, `\t`, `\r`, `\n`;
other controls and Unicode line separators become spaces. Keep data private and escape it for Markdown.
Only reference rows carry comma-separated parameter names and first-sentence Javadoc text from
DocTrees (whitespace flattened, HTML tags and inline tags omitted; wording can be incomplete).

Read `type` first (including inheritance), then direct public `field`, `constructor` and `method`
declarations, including implicit interface members, plus protected methods. No inherited, nested,
private or generated members. Each kind and printed signature must match exactly within that owner:
visibility, static/instance, declared types, names, generic bounds, argument types and throws lists.
Parameter names, annotations, other modifiers, initializers and bodies are not compared.
Varargs use javac's printed parameter suffix. No import resolution: identical spelling may refer to
different types and qualified spelling can differ for the same type.

`matched` means syntax only, **not** behavior or fidelity. Reference order includes `reference-only`
rows; `candidate-only` rows follow. A parser error (`syntax`), missing expected owner (`owner-mismatch`)
or duplicate owner/signature (`ambiguous`) replaces the pair with one status row and no declarations.
Cross-check artifact and version separately as in [JavaReading](JAVA-READING.md).

For a separate, non-authoritative explanation of unmatched rows, see [JavaDifferences](JAVA-DIFFERENCES.md).
