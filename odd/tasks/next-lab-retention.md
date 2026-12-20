# NEXT — lab retention and citation scope
feature/n4-engineering-platform · 5581b311c · isolated Python CLI checks, unmodified Go resolver

## Specs
S1 «Crear y probar el comando, sin borrar datos reales» «Simulación por defecto, protección de evidencias y pruebas de borrado solo en copias desechables.»
S2 «Sí, tras verificar el fallo y buscar duplicados» «Crear la incidencia si no existe o aportar la evidencia a una equivalente. Sin cambiar el validador en NEXT ni hacer push.»
S3 «Lo retiro yo para activarlo bajo demanda»

## Tasks
T1 S2 · parent · blocked · equivalent #1753; awaiting in-place form alignment before commenting · no write
T2 S1,S3 · parent + verifier · active · retention CLI, disposable tests and docs · pending

## Log
L1 «Crear y probar el comando, sin borrar datos reales»
L2 «Sí, tras verificar el fallo y buscar duplicados» — github.com/angeles725/niagara-tools, kit-cite-resolve tracked files only.
L3 «Lo retiro yo para activarlo bajo demanda». No Pi config access, no real lab deletions, no push or gate modification.
L4 Risk: item 1 (destructive CLI if misapplied). One local implementation slice. Keep records, recovered logs, review files and unknown evidence. The separate #1752 documentation edit predates this unit.
L5 Unchanged kit-cite-resolve built from 5581b311c in private scratch. A synthetic tracked card with [ev: BqlLexHelper.java] and one tracked Java source resolved under --strict (0). Adding an identical ignored n4-platform/.lab/copy/BqlLexHelper.java caused AMBIGUOUS (1) with clean status. An indexed second copy also gave 1. Search: 23 open/closed hits; #1753 already covers this behavior and git ls-files. Asked for in-place form alignment; no duplicate.
L6 Broad inventory walks exceeded 15s and 12s. Direct path checks confirmed repeated sources without walking unrelated lab contents. No production deletion. RED: four missing-command errors. GREEN: four tests on Python 3.12 and 3.15. Disposable Git copy using a dispatch manifest: preview 2 sources / 3250 bytes, removed 2, preview 0; record unchanged. A recent live record was refused in preview mode.
