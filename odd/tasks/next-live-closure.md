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
T2 S2,S6 · parent · done offline · two configuration graphs, rollback, live bytes unchanged · 308f45cba
T3 S3,S6 · parent · blocked · two reconciled requests; no live compaction or provider bill · ATTRIBUTION.md
T4 S4,S6 · worker + verifier · active · Go summary with Python oracle · pending
T5 S5,S6 · worker + verifier · verified in fixtures · real comparisons pending · pending
T6 S6 · parent · pending · policy, seam checks and final evidence · pending

## Log
L1 Si tienes permitido realizar todo eso
L2 2026-12-19 Direct selections: «Los tres objetivos y las mejoras de arquitectura» and «Compartir en Git y aislar las pruebas (recomendado)». Accepted option descriptions in S1–S6. No publication, private material, live restore or field operations.
L3 Forecast ~1000 authored lines; separate local slices for T4, T5, live evidence, telemetry and closure. T4 risk 3 (shared CLI), T5 risk 5 (CI). Baseline Stable 2dfa6344b. MCP connected at 4.15.6.20; both MinimalDash types returned zero instances, three thermostat points healthy.
L4 308f45cba: MCP saves b9edf35c and c0fdf825; 5/5 verified. MinimalDash setpoint 22.5, healthy servlet; anonymous 302 only. Offline BOG 1920 → 1922 → 1920 handle nodes. Station released.
L5 Pi RPC r1/r2 match 1009/3104 tokens. No live compaction. RPC setters for retry and compaction persisted outside the lab despite ephemeral history. Stop this route; no configuration recovery by the agent.
L6 «Me encargo yo; no tocar la configuración»
L7 T4 mxv1tj8r-p-40bj verified by mxv26krb-t-c3uq; T5 mxv1tj8w-q-gep4 verified by mxv26ley-u-ilep. Separate reviews per commit. File-size gate: T4 findings fixed by splitting formats; pre-existing 454/251-line files remain.
