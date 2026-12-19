# NEXT runtime evidence — close measurable platform gaps
Continue NEXT at 0c5f48156. No global changes, no credentials or private sessions. Use synthetic tests only.
## Specs
S1 «Pero con eso si puedes ver la consola y ver todos los errores, que salen??» «O sea necesitamos que tambien la plataforma este completa, tu continua hasta completar con el objetivo»
S2 «Implementar la instrumentación experimental de métricas.» «sin acceder a credenciales ni conversaciones privadas.» «O sea necesitamos que tambien la plataforma este completa, tu continua hasta completar con el objetivo»
S3 «Ejecutar comparaciones reales entre Stable y NEXT.» «Validar componentes, acciones, servlets y comportamiento mediante las interfaces autorizadas.»
## Tasks
T1 S1 · worker · sanitized console evidence from lab-station output · done · 118f33e6c
T1b S1 · parent · bound malformed stack frame matching · done · ca6e3a834
T2 S2 · worker · offline event attribution and reconciliation using metrics.py · done · a48899b4e
T3 S3 · parent · validate and record observed runtime and remaining boundaries · done for available evidence · 30ed96089
## Log
L1 O sea necesitamos que tambien la plataforma este completa, tu continua hasta completar con el objetivo
L2 Console evidence must not replace the existing Java/Go tools or confer authority. Differentiate workbench and station. Reuse metrics.py with synthetic metadata, never raw Pi messages. No live collector installed. No real log access for workers. Use bash n4-platform/.lab/check-VVgsofpO/run /usr/bin/python3 -I -B n4-platform/test_NAME.py and umask 077 for test isolation. No /tmp or external writes.
L3 118f33e6c + ca6e3a834: 14 console tests, both sources, real NRE header and bounded malformed frames. a48899b4e: 5 attribution tests; replay 18 selected reviewer calls, 505323 tokens, match on counts only. Three RDD approvals. 30ed96089: 124 tests, 54 links, 8 packet checks, 32 budgets, 7 legacy, 3 negative. Both Windows processes responding. Live readback and full role accounting blocked, not certified.
