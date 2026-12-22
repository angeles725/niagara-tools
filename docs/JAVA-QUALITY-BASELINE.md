# NEXT Java view baseline — 2026-12-22

[Run the comparator](JAVA-QUALITY.md) from `2f04d836e` with a local four-view manifest. The unit is a relative module/Java path, not a method. The sample contains 2,943 differing pairs from the historical/current corpus for which both benchmark alternatives exist. No Java from the corpus was compiled or run. The manifest and report stay local.

## What changed for readers

| Position | Existing view | No flags | Chosen |
|---|---|---:|---:|
| 1 | Current | 2,266 | 2,266 |
| 2 | Historical | 1,477 | 41 |
| 3 | Benchmark VF | 2,244 | 58 |
| 4 | Benchmark CFR variant | 2,698 | 398 |

2,763 paths have a candidate (93.88%); 180 are unresolved. Of 497 additional candidates, 40 replace views with a syntax error and 457 replace views flagged only for flow. 34 current syntax errors have no accepted alternative. All 24 previously identified Spyder initializer exceptions remain unresolved. Never infer repaired logic from a missing warning.

The current view defines the public-method baseline. The label of a directory is not proof of the engine, its version, or identical input bytes. The earlier 2,888 figure used fewer checks, including a narrower warning list and no method comparison. It is not directly comparable. Historical and current inputs came from different processing stages. Never merge these outputs or use the table as evidence of equivalent behavior.

## Independent functional control

Only an original synthetic Java 8 class was round-tripped. Its static table was `[0,5,10,25]`. For every integer x from -128 through 127, four switch arms returned x plus the sum of entries at indices <= x, a clamp to [-50,50], integer 200/x with -999 on division by zero, or 1 when x > 10 and 0 otherwise. A second method evaluated `x > 12 || (prior && x >= 4)` with prior true for even modes.

Compare public `javap` output and all 1,024 output pairs against the original. CFR 0.152, Vineflower 1.11.1 and JADX 1.5.6 matched on Java 8u514 and JDK 21 targeting Java 8. Procyon 0.6.0 emitted an unreachable `break` after a returning try/catch and failed compilation on both. The flattened-switch variant also failed on JDK 21. No output was hand-edited. A parser alone cannot verify reachability or runtime behavior.
