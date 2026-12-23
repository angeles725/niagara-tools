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
T1 S1,S6 · parent · blocked · live facade and servlet verified, waiting for authenticated HTTP/XHR client · partial 308f45cba
T2 S2,S6 · parent · done offline · two configuration graphs, rollback, live bytes unchanged · 308f45cba
T3 S3,S6 · parent · blocked · two reconciled requests; no live compaction or provider bill · c9cf12119
T4 S4,S6 · worker + verifier · done · Go summary, Unicode caveat, review-69d6c8bba25d8046 · 5ff331f84
T5 S5,S6 · worker + verifier · done · focused and automatic comparisons passed · 8b4994939, f3073517b, b2a246a78
T5a S5,S6 · parent · done · file-size PASS; unchanged declaration blocks and 22 CLI comparisons · be5145351, 390ded228
T6 S6 · parent · done · shared Git caches, isolated tests, verified citations and evidence · 0bacb3465

## Log
L1 Si tienes permitido realizar todo eso
L2 2026-12-19 Direct selections: «Los tres objetivos y las mejoras de arquitectura» and «Compartir en Git y aislar las pruebas (recomendado)». Accepted option descriptions in S1–S6. No publication, private material, live restore or field operations.
L3 Forecast ~1000 authored lines; separate local slices for T4, T5, live evidence, telemetry and closure. T4 risk 3 (shared CLI), T5 risk 5 (CI). Baseline Stable 2dfa6344b. MCP connected at 4.15.6.20; both MinimalDash types returned zero instances, three thermostat points healthy.
L4 308f45cba: MCP saves b9edf35c and c0fdf825; 5/5 verified. MinimalDash setpoint 22.5, healthy servlet; anonymous 302 only. Offline BOG 1920 → 1922 → 1920 handle nodes. Station released.
L5 Pi RPC r1/r2 match 1009/3104 tokens. No live compaction. RPC setters for retry and compaction persisted outside the lab despite ephemeral history. Stop this route; no configuration recovery by the agent.
L6 «Me encargo yo; no tocar la configuración»
L7 T4 mxv1tj8r-p-40bj verified by mxv26krb-t-c3uq; T5 mxv1tj8w-q-gep4 verified by mxv26ley-u-ilep. Separate reviews per commit. File-size gate: T4 findings fixed by splitting formats; pre-existing 454/251-line files remained at that step.
L8 T4 78 goldens, 16 comparison cases and 11 legacy CLI differentials. Python Unicode 15 and Go Unicode 17 can disagree on newly assigned letters. T5 review-da750fb1856fe2b2: f3073517b fixed automatic selection with ordinary Git checkout trust; mxv43n92-v-l1x3 verified. Review-a0b766fd231d704c and mxv473ma-w-s59d verified b2a246a78 on pinned ShellCheck 0.10. Both CI reviews and T4 closed. Seven new Bats plus seven external probes pass. Broader shell lint also reports three pre-existing SC2034 diagnostics in ci-local-kitlinks.bats:136.
L9 T5a: gate failed on modulecontext.go and plan.go. Separate contracts be5145351, route and excerpt handling 390ded228. No ratchet change. Declarations identical to b2a246a78; 22 public differential cases matched; Go test/vet including the size check passed. No modulecontext package tests; n4kit exercises the CLI.
L10 scripts/ci-local.sh --changed --range 1433906bd..390ded228 -j 2: zero blocking failures. PR-size warning: 1569 lines across 23 files, limit 400. Review separately: live/restore, attribution, Go summary, CI plus fixes, contracts, context split, closure docs. Split before publication or seek a maintainer exception; no push. Host disk warning 91% on /mnt/c. Automatic selection tested on a minimal workflow with real engines, not a full workflow replay.
L11 scripts/ci-local.sh --next at 390ded228: dispatch-lc2v3f6a and workloads-2n00lsaq in n4-platform/.lab, 12 contracts, 10 workloads and seven negative controls PASS. Git status identical. Hook binary resolved into the shared cache. Two stray verifier status snapshots matched the expected bytes and owner and were removed. This does not establish global isolation.
L12 T6 integration: the real selector returned 0 but omitted test-window and install-order with anchor_missing after earlier wording changes. Restore both phrases without changing the lab exception. No deployment follows from selection.
L13 Eight public queries with the full source tree resolved all excerpts; the new CONTEXT.md check passed at default budget. Go test (n4kit, filesize, triageconsole), vet and 90 local links passed. The Java router/handler tests (9/9) and JS contract (one route) are offline only. The additional 13-call projection has no independent token total; never count it as end-to-end telemetry. L2 supersedes the historical Git wrapper recommendation in next-lab-audit L6.
L14 1433906bd..0bacb3465: --changed passed with zero blocking failures, PR-size warning 1655 changed lines across 30 files. Stable 2dfa6344b and its status digest unchanged. No shared hook or hosted workflow diff. No adoption or publication. T1 and T3 still blocked; no more station operations or RPC tests.
