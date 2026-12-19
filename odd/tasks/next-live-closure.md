# NEXT — live evidence and independent verification
feature/n4-engineering-platform · 1433906bd · ask-on-risk · Go, Bats, Python -I -B, MCP-N4

## Specs
S1 «Probar MinimalDash y HTTP/XHR autenticado en Prueba_4_15»
S2 «demostrar una restauración integral en una copia aislada»
S3 «medir tokens y costes por solicitud, incluidos subagentes, reintentos y compactaciones.»
S4 «incorporar el resumen sanitizado a Go con pruebas de paridad»
S5 «integrar las comprobaciones en ci-local y documentar la regla de caja negra.»
S6 «Compartir en Git y aislar las pruebas (recomendado)» «Usar las cachés habituales para Git y reservar .lab para las pruebas y mediciones aisladas. No cambiar la configuración global.» «sin tocar Stable ni los hooks compartidos»

## Tasks
T1 S1,S6 · parent · blocked · live facade and servlet verified, waiting for authenticated HTTP/XHR client · pending
T2 S2,S6 · parent · done offline · two configuration graphs, rollback, live bytes unchanged · see MINIMALDASH-LIVE-415.md
T3 S3,S6 · parent · active · request-level measurement and completeness · pending
T4 S4,S6 · worker + verifier · delegated mxv1tj8r-p-40bj · Go summary with Python oracle · pending
T5 S5,S6 · worker + verifier · delegated mxv1tj8w-q-gep4 · ci-local verification and black-box contract · pending
T6 S6 · parent · pending · policy, seam checks and final evidence · pending

## Log
L1 Si tienes permitido realizar todo eso
L2 2026-12-19 Direct selections: «Los tres objetivos y las mejoras de arquitectura» and «Compartir en Git y aislar las pruebas (recomendado)». Accepted option descriptions in S1–S6. No publication, private material, live restore or field operations.
L3 Forecast ~1000 authored lines; separate local slices for T4, T5, live evidence, telemetry and closure. T4 risk 3 (shared CLI), T5 risk 5 (CI). Baseline Stable 2dfa6344b. MCP connected at 4.15.6.20; both MinimalDash types returned zero instances, three thermostat points healthy.
