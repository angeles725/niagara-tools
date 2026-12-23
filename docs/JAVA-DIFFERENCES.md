# Read one-sided Java declarations (NEXT)

After [JavaReference](JAVA-REFERENCE.md), use the same isolated JDK 17+ lab:

```sh
java -XX:-UsePerfData -Djava.io.tmpdir="$TMPDIR" scripts/JavaDifferences.java report.tsv > hints.tsv
```

Use a stationary local UTF-8 regular file, not a symlink. Use the complete unedited report
with unique pair keys, not a selection of rows: removing an overload can hide ambiguity.
The command checks the header, row shape, status and line fields, not the origin or completeness
of the report. Exit 0 includes unresolved differences. Invalid input exits 2 without a report.
Keep the private output separate from the input. Unmatched rows must fit in memory.

Output columns (UTF-8 TSV, JavaReference escaping retained):
`key owner kind signature status line hint otherLine`. Matched rows are omitted.
Read `line` on the side named by `status`. Error rows have no line.

| Hint | What to inspect |
|---|---|
| `qualification` | Compare `otherLine` on the opposite side. Check imports, package and nested types. |
| `no-arg-constructor` | Check the actual constructor, initialization and other constructors. A missing explicit declaration does not establish a default constructor. |
| `unavailable` | The original pair reported a parse, owner or ambiguity problem. Do not draw conclusions about its members. |
| `review` | Inspect the original difference, including any competing overloads. |

For each pair key, qualified owner and member kind, the tool groups unmatched signatures
by their final identifiers, retaining punctuation. It suggests a link only for two rows on
opposite sides where every changed name is a dotted suffix of the other. For example,
`f(java.util.Map)` versus `f(Map)` can get a hint; `f(x.Map)` versus `f(y.Map)` cannot.
This is a spelling heuristic, not import resolution. Neither status becomes `matched`;
no documentation is transferred. No hint establishes compilation, API or behavioral equivalence.
