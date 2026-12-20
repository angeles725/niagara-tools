# NEXT storage workflow
NEXT only, base 74b52a192. Local slices by task (~1,400 changed lines forecast); ask-on-risk.

## Specs
S1. «que dispatch, workloads y pure_timing reutilicen una sola exportación por par de commits»
S2. «que java_fixture reutilice un fixture por versión de herramientas en lugar de uno por ronda»
S3. «un guardia que no arranque trabajos pesados con menos de 60 GB libres en /mnt/c»
S4. «que las exportaciones desechables no alimenten los binarios compartidos»
S5. «sacar CONTEXT.md y PLAN-JSON.md de go/ dejando una sola copia»
S6. «ampliar lab_retention a todos los tipos de corrida, conservando las 2 últimas y la evidencia citada.»
S7. «Todo con tests primero.» «No toques Stable ni el launcher compartido.»
S8. «Para borrar corridas históricas de .lab, muéstrame antes qué se borra y cuántos GB se liberan,
y espera mi confirmación.» «Primero NEXT guarda la evidencia que citan sus documentos (logs y resultados pequeños)»
S9. «Una sola autorización vigente en el handoff → Sí, primero.»
S10. «Para este primer borrado, autorizo bajar la espera de 7 días a 1 día solo para corridas
 │ que no estén citadas ni sean de las dos últimas de su tipo. Muéstrame la lista con los
 │ GB por tipo antes de borrar y espera mi confirmación. La regla permanente sigue en 7
 │ días.»

S11. «Sí, borrar solo lo listado»
S12. «Autorizo cambiar la retención del laboratorio: en corridas terminadas, conservar solo
 │ resultados (record.json, logs .jsonl/.txt, manifiestos) y eliminar lo regenerable
 │ (go-build, gocache, cache, go/pkg, bin, tree y copias de código). Primero muéstrame la
 │ lista con GB por tipo y por corrida, sin borrar nada; no toques el par activo
 │ pair.WFgEIKrV ni nada citado que no sea regenerable. Borro solo después de que confirme
 │ esa lista.»

S13. «8,478 GB · Conservar las dos últimas de cada tipo»

## Tasks
T1 S9,S7 · inline · scope checked; see closing handoff slice
T2 S6–S8,S10 · worker + inline · 912d780dc + ae0be0391 reviewed · Risk: item 1
T3 S1,S3–S5,S7 · worker + inline · 3631ca760 + dde817dde + 943681f26 · Risk: items 4,5 · verified
T4 S2,S3,S7 · worker + inline · fdee9c86e verified and reviewed · Risk: item 4 · done
T5 S6–S8,S10 · inline · evidence and one-day preview verified; private manifest, see T6

T6 S7,S8,S10,S11 · inline · one-time removal verified; private receipt, no replay · Risk: item 1

T7 S7,S12 · inline · ada35d512 read-only inventory verified, no removal

T8 S7,S12–S13 · inline · verified one-time subset and preservation, private receipt · Risk: item 1 · done

## Log
L1. Autorizo corregir el flujo de almacenamiento de NEXT como propuso niagara-research: (1)
 │ que dispatch, workloads y pure_timing reutilicen una sola exportación por par de
 │ commits; (2) que java_fixture reutilice un fixture por versión de herramientas en lugar
 │ de uno por ronda; (3) un guardia que no arranque trabajos pesados con menos de 60 GB
 │ libres en /mnt/c; (4) que las exportaciones desechables no alimenten los binarios
 │ compartidos; (5) sacar CONTEXT.md y PLAN-JSON.md de go/ dejando una sola copia; (6)
 │ ampliar lab_retention a todos los tipos de corrida, conservando las 2 últimas y la
 │ evidencia citada. Todo con tests primero. Para borrar corridas históricas de .lab,
 │ muéstrame antes qué se borra y cuántos GB se liberan, y espera mi confirmación. No
 │ toques Stable ni el launcher compartido.
L2. «Primero almacenamiento y handoff (recomendado)». T15, tokens, console retirement and PRs are later work.
L3. Historical cleanup requires a separate confirmation. No compaction. Frozen comparison runs in pair.WFgEIKrV.
L4. S9 initial structural check failed on contradictory scope. Single scope, added-line width and diff now pass.
Parallel ownership: retention, export integration, Java template, n4kit docs. Seam checks after all writers return.
L5. T2 RED missing --all and coverage for standalone runs. Initial GREEN 17 tests. First preview: 51/51 cited
roots protected, but two public Go source names disqualified whole trees. RED reproduced the false exclusion;
GREEN 18 tests with both names protected and sibling caches still checked. Never apply on real data in tests.
L6. T3 RED missing guard and pair sharing. GREEN 8 storage, 40 dispatch and 21 workload tests. Help moved from
Go only after the structural check failed and canonical help blocks matched. T4 RED seven template failures and
one low-space CLI failure. GREEN 8 template and 3 scratch tests. No broad builds alongside frozen CI.
L7. T5 inventory at .lab/storage-evidence-23785/citations.json. Kept cited roots and verified copies of 28 offline
records (1,716,151 bytes). The owner requested progress updates to niagara-research.
L8. Para este primer borrado, autorizo bajar la espera de 7 días a 1 día solo para corridas
 │ que no estén citadas ni sean de las dos últimas de su tipo. Muéstrame la lista con los
 │ GB por tipo antes de borrar y espera mi confirmación. La regla permanente sigue en 7
 │ días.
L9. RED unknown --first-cleanup-preview; GREEN 19 tests, including refusal with --apply and unchanged normal age.
Normal preview: zero eligible. First preview: 44,488 files, 2,172,153,856 allocated bytes in 20 runs, no removals.
Private manifest and summary: .lab/storage-evidence-23785/preview-24h.{json,tsv}. All 51 citations excluded;
checked latest two independently by directory and record. Dispatch 744,673,280 B; timing 1,427,480,576 B.
L10. Low space at direct prepare and NEXT host admission reproduced then fixed: 9 fixture, 3 scratch, 8 Bats pass.
Concurrent cold pair readers produced one publication. No changes to the shared launcher or Stable.
L11. «Sí, borrar solo lo listado». Exactly 44,488 files, 2,172,153,856 B. Stop on drift. One time only.
Plan 1d0cc2f4bf84631c2fb12d96ece78207386dc860209e85329539ee69d8d5fec7.
L12. T6 operator test RED missing once.py; GREEN synthetic digest/citation drift, exact receipt, replay denied.
Independent scratch: 19 retention + 1 operator test passed. Parent verified manifest SHA-256 and 28 record copies.
Preserved-before inventory: 287,515 unselected files and eight record hashes within the 20 runs.
L13. Isolated retention slice 74b52a192..ae0be0391 (three paths; keep implementation, tests and docs together).
R3-1 RED emphasized citation admitted as disposable. GREEN 20 tests plus one operator test. Review approved.
L14. T6 completed once after exact revalidation: 44,488 files, 2,172,153,856 allocated bytes. Confirmed absent,
287,515 other files unchanged, eight local records and 28 copies matched, 51 cited roots preserved. Seven days.
Private removed.jsonl SHA-256 cca54a4ea6f3495ce56827b3ae4713d5e800ea570486646a66bd9b7938f00bab.
The global WSL free-space delta includes independent maintenance elsewhere; never attribute it to this run.
L15. Read-only inventory after removal: 37,061,857,280 allocated bytes including pair and diagnostics.
N4KIT_CHECK=1 passes (both help pages and the committed table), 14 real Java 8 tests pass with fresh lab paths.
Synthetic seam tests: 9 storage, 40 dispatch, 21 workloads passed. No warm performance inference.
L16. Autorizo cambiar la retención del laboratorio: en corridas terminadas, conservar solo
 │ resultados (record.json, logs .jsonl/.txt, manifiestos) y eliminar lo regenerable
 │ (go-build, gocache, cache, go/pkg, bin, tree y copias de código). Primero muéstrame la
 │ lista con GB por tipo y por corrida, sin borrar nada; no toques el par activo
 │ pair.WFgEIKrV ni nada citado que no sea regenerable. Borro solo después de que confirme
 │ esa lista.
L17. RED missing lab_results.py; GREEN two isolated proposal tests. First inventory omitted nested Java outputs.
RED six missing paths in the real-java-run shape. GREEN three tests including stable/next outputs. Read-only only.
No prior approval carries over. Verify each row and all allocations before presenting a new list.
L18. Initial changed gate failed on SC2015 and the missing n4kit reader. Added the explicit shell conditional
and registered the reader; the next run required FreshPkgs for subprocesses. Registered it. Package and changed
checks pass. T3 and T4 independent synthetic checks passed, including concurrent publication in four processes.
L19. T7 results-preview-02.{json,tsv}: 525,485 files in 55 runs (10,081,525,760 B), all under seven days.
Excluding latest two: 47 runs, 8,477,958,144 B. All 51 non-real-java-run rows matched the first scan.
Inventory 0bf385d2152f077ce8739a33fa5c2bfe437779f3529ecd346063ca10c7bb66ce. Not approval. No files removed.
L20. «8,478 GB · Conservar las dos últimas de cada tipo». Only 443,477 files in 47 non-latest runs, 8,477,958,144 B.
Keep all eight latest runs, evidence and all pair workspaces. One exception only. Stop on drift.
L21. T8 RED missing approved47.py. GREEN synthetic refusal on wrong byte count, drift and replay, verified receipt.
Independent scratch 3+1 passed. No citation drift; latest two matched by both dates among completed records.
L22. Removed the confirmed 443,477 files only. Compared 538,075 retained files, 55 record hashes and eight latest
runs unchanged. The active pair was excluded. Private results-removed.jsonl, SHA-256:
3d2e14e3c2bab71538d0ce32af8bc57e5e7ccdb9260a1eb74e480e920b339a09. Approval spent. Do not repeat.
L23. 3631ca760 is the guide move + reader gates slice (536 changed lines including 216 deleted guide lines).
N4KIT_CHECK=1 passed. SC2015 and missing reader/freshness gates failed first; fixes passed cisteps and --changed.
L24. Do not deliver 3631ca760 without dde817dde (exporter includes the moved pages). Both reviews closed after
943681f26 restored exact --help output for all three replays (RED +146 bytes each; GREEN identical).
The independent -trimpath test exposed a pre-existing runtime.Caller path failure in TestCommittedTableIsCurrent
on both revisions. The two guide checks passed with -trimpath. Full n4kit tests passed without that test flag.
L25. T4 fdee9c86e (429 lines) published the cache and checks; Java 8 14/14, cache 9/9, scratch 3/3 passed.
Java fixture help differential failed (+72 B) then matched exactly. Review closed. Integration pinned here.
L26. On fdee9c86e, --next passed 12 dispatch and 10 workloads; timing tests 24/24, single-probe 10/10 pairs.
All records reported the same two archive IDs. The sealed pair fingerprint was unchanged after both timing steps.
Storage integration only, not a speed claim. This record closes T3. Keep both cleanup receipts private.
