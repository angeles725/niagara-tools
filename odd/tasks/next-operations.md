# NEXT — operational context
Read-only evidence selection on feature/n4-engineering-platform, baseline 72c17c858. No live operation.
## Specs
S1 «dale continua» «En la parte de angeles, la firma y todo lo que requieras, el flujo de trabajo, para que reucuerdes» «Compila para Niagara 4.15» «Firma con Ángeles»
S2 «Instálalo en la estación de pruebas» «Comprueba que funciona» «Investiga por qué falla» «Optimiza la compilación»
S3 «Todo ello sin introducir credenciales en el contexto del modelo ni confundir un antecedente histórico con autorización para actuar.» «Primero consultar lo que ya sabemos. Después comprobar lo que ya tenemos. Reutilizar antes de extender, extender antes de crear e investigar cuando la evidencia disponible sea insuficiente.»
## Tasks
T1 S1–3 · extend context selection, test/document · done · a7962e71f
T2 S1–3 · independently check operational evidence and compatibility · done · a7962e71f
## Log
L1 dale continua
L2 Previous prompt: En la parte de angeles, la firma y todo lo que requieras, el flujo de trabajo, para que reucuerdes
L3 Historical ModuleE in BUILD-STATE.src.md:214–218, Gradle signing flow build-verify.md:509–519. No reads of profiles or personal material, no live requests. Existing dashboards and errors must remain compatible where possible. Preserve prior NEXT isolation boundaries.
L4 38dbe91b3: alias with deliberately missing profile exits 1, no JAR, six source hashes unchanged. T1 oracle 72c17c858 build request unrouted exit 3. Local checks operations-check-LpJlBfhT.
L5 Worker tests, parent RED for 4.15.other and generic diagnosis, GREEN suite, vet, 7 requests + 7 budget + 8 legacy checks. Commit a7962e71f.
L6 RDD review-340f436a93daca9c closed, advisory text under .lab. dispatch-ac5avkb1 PASS, 39 package tests, 8 exact previous cases, 7 real-source packets, 7 short budgets and 3 combinations PASS. Stable hash unchanged.
L7 Independent verification S1–3 PASS, 14 exact prior cases and 7 exact real packets. Verifier status snapshot outside lab matched git status byte for byte and was relocated into operations-check-LpJlBfhT. Caveats: literal negation, accent filtering, short budgets and history vs live approval.
