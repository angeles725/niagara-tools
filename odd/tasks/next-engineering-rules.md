# NEXT engineering rules and comparison evidence
Local documentation only. Freeze Stable 2dfa6344b and NEXT 74b52a192. Split guide and comparison for review.

## Specs
S1. «Autorizo crear n4-platform/docs/ENGINEERING-RULES.md con las indicaciones que te pasó
 │ niagara-research (compilación Go, tamaño de archivos, tokens, disciplina), citando la
 │ fuente de cada regla, enlazarlo desde SESSION-HANDOFF»
S2. «y que la comparación Stable vs
 │ NEXT reporte tiempo de compilación, crecimiento de caché, tamaño de archivos y tokens.»
S3. «A. Motor y suites completas», «A. Casos negativos por regla», «D. Robustez y aislamiento»,
    «Piloto de MinimalDash: 6 ejecuciones», «Solo restauración offline comparada», «Hasta un 10 % más por tarea».
S4. «Exportar solo código, guías y pruebas versionadas».
S5. «Y deja preparado todo para una nueva sesion». «Despues de esto cerramos sesion».
S6. «retoma las pruebas pendientes sin repetir las ya realizadas.»
    «Tambien checa todo lo que has visto, eso checalo en engram»

## Tasks
T1 [S1] Guide, sources and link verified. Inline, closing commit with this file.
T2 [S2–S4,S6] Measurements and limits. Inline + Go evidence workers, 586fefd96.
T3 [S5] SESSION-HANDOFF checkpoint and storage T1. Inline, closing commit with this file.

## Log
L1. Autorizo crear n4-platform/docs/ENGINEERING-RULES.md con las indicaciones que te pasó
 │ niagara-research (compilación Go, tamaño de archivos, tokens, disciplina), citando la
 │ fuente de cada regla, enlazarlo desde SESSION-HANDOFF y que la comparación Stable vs
 │ NEXT reporte tiempo de compilación, crecimiento de caché, tamaño de archivos y tokens.
L2. The selected comparison predates documentation authorization. Lab pair.WFgEIKrV; read-only source exports
with private writable scratch. Restored old/new/old with identical summaries; both audits flagged CHECK11.
No station, telemetry RPC, global settings, publication or adoption. Unknown token usage is not zero.
Documentation checks: links, citations, metric recomputation and diff, not a new behavior test.
L3. Y deja preparado todo para una nueva sesion
L4. Despues de esto cerramos sesion
L5. See n4-platform/docs/SESSION-HANDOFF.md first. COMPARISON.md has the interim tables. Both Go runs passed,
34 CLI pairs matched, 130/131 Go IDs have detections, one INFO. Eight timed builds; outer CPU/RSS unusable.
L6. Stable Bats TAP: 3609 pass, 82 skip, CN1/CN2 fail on omitted paths. No final exit. No job remains.
Next: NEXT Bats, both CI replays, wrapper evidence, resource counters inside sandbox, final docs and gates.
Six pilots done. No valid token/time verdict. Preserve private lab and prior edits; no push.
L7. Continúa con el MASTER GOAL de N4 Engineering Platform NEXT. Recupera Engram #23781 y
 │ #23780, lee SESSION-HANDOFF.md y retoma las pruebas pendientes sin repetir las ya
 │ realizadas.
L8. Tienes permitido realizar commit + push + pr + pr view + merge + issues + worktrees
L9. en toda la sesion tienes permitido eso Tienes permitido realizar commit + push + pr + pr view + merge + issues +
worktrees
L10. Tambien checa todo lo que has visto, eso checalo en engram
L11. Engram #23780–81 match the pinned pair and Stable status. #23762 and #23778 cover earlier revisions;
#23779 records the ignored-copy citation issue (#1753). No earlier NEXT TAP or full replay found for this pair.
Use records/resume-suites.tsv and */results/{bats,ci}.{out,err} for the serial continuation. No staging while sampling.
L12. NEXT standalone 3611 pass / 82 skip / 7 fail. Stable CI 25/2/19 and NEXT 25/3/19 (pass/fail/skip).
With umask 022, five CG/CL cases and the targeted tests from nine packages pass in both boxes. CN1/CN2 still
lack tracked inputs. NEXT changelog gate failed. Both frozen black-box comparisons passed. Wrapper index 132/side.
Stable vs NEXT inner CPU 97.17/160.15 s, peak RSS 404540/402208 KiB; 90 hashes repeated per side. No speed verdict.
L13. The historical pair is now excluded, even for reads. Delivery is deferred; see SESSION-HANDOFF for scope.
Checked local link targets, line ranges, headings, cited Git revisions and both external guides at 54fe299a9.
The first link checker misread GitHub line anchors as headings. After distinguishing them, 164 references passed.
L14. Final integration at fdee9c86e passed separately from the frozen comparison. See next-storage.md L26.
The final docs include 167 verified references. The changed gate passed. A rejected historical example was
rewritten without the identifier and accepted by the normal commit hook in 586fefd96. No delivery or migration.
The next session starts at n4-platform/docs/SESSION-HANDOFF.md. No cleanup approvals remain.
