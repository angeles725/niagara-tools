# NEXT — lab retention and citation scope
feature/n4-engineering-platform · 5581b311c · isolated Python CLI checks, unmodified Go resolver

## Specs
S1 «Crear y probar el comando, sin borrar datos reales» «Simulación por defecto, protección de evidencias y pruebas de borrado solo en copias desechables.»
S2 «Sí, tras verificar el fallo y buscar duplicados» «Crear la incidencia si no existe o aportar la evidencia a una equivalente. Sin cambiar el validador en NEXT ni hacer push.»
S3 «Lo retiro yo para activarlo bajo demanda»
S4 «Sí, corregir y verificar localmente» «Mantener el límite de 120 caracteres y las dependencias completas. Sin cambiar el validador de citas ni hacer push.»

## Tasks
T1 S2 · parent · done · equivalent #1753; verified issue comment 7879161479 · external only
T2 S1,S3 · parent + verifier · done · isolated CLI checks and review-99880b928c367449 · f83d96b60
T3 S4 · parent · done · dashboard width and complete dependency excerpts · 100b0deee

## Log
L1 «Crear y probar el comando, sin borrar datos reales»
L2 «Sí, tras verificar el fallo y buscar duplicados» — github.com/angeles725/niagara-tools, kit-cite-resolve tracked files only.
L3 «Lo retiro yo para activarlo bajo demanda». No Pi config access, no real lab deletions, no push or gate modification.
L4 Risk: item 1 (destructive CLI if misapplied). One local implementation slice. Keep records, recovered logs, review files and unknown evidence. The separate #1752 documentation edit predates this unit.
L5 Unchanged kit-cite-resolve built from 5581b311c in private scratch. A synthetic tracked card with [ev: BqlLexHelper.java] and one tracked Java source resolved under --strict (0). Adding an identical ignored n4-platform/.lab/copy/BqlLexHelper.java caused AMBIGUOUS (1) with clean status. An indexed second copy also gave 1. Search: 23 open/closed hits; #1753 already covers this behavior and git ls-files. Asked for in-place form alignment; no duplicate.
L6 Broad inventory walks exceeded 15s and 12s. Direct path checks confirmed repeated sources without walking unrelated lab contents. No production deletion. RED: four missing-command errors. GREEN: four tests on Python 3.12 and 3.15. Disposable Git copy using a dispatch manifest: preview 2 sources / 3250 bytes, removed 2, preview 0; record unchanged. A recent live record was refused in preview mode.
L7 #1753 form aligned. Added and read back https://github.com/angeles725/niagara-tools/issues/1753#issuecomment-7879161479. Verifier mxv7jn0c-y-ee41 found no blockers in T2; one external probe miscounted 57 bytes as 59. Native review approved with nine advisories, no correction.
L8 «Sí, corregir y verificar localmente». RED: dashboard.md 142 lines over 120 vs 141 allowed. filesize already passes.
L9 Both dashboard dependency tests failed on a wrapped fixture with the one-line selector. Four source lines (100/103/105/93 characters) now match the original text after joining. Six EN/ES CLI probes verified exact quotes for dashboard and existing facade, no dependency excerpt for PX. n4kit, cardwidth, filesize, gofmt and vet passed.
L10 scripts/ci-local.sh --changed --range 2dfa6344b..100b0deee -j 2 exited 0. One launcher check skipped (not installed). Warnings: disk 91%, PR size 10964 lines in 119 files against 400; split before publication. Not a push or a full pre-push gate. No changes to the citation resolver, hooks, size limits or Stable.
