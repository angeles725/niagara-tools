# NEXT — offline certification and measurement
Continuation of next-platform T2x/T7x. Isolated NEXT only; no migration.
## Specs
S1 «dale continua hasta completar el objetivo» — «Preparar el laboratorio aislado para Niagara 4.15.6.20.» «Compilar módulos sintéticos con dependencias reales.» «Validar Gradle, Slot-o-Matic y empaquetado.»
S2 «Implementar la instrumentación experimental de métricas.» «Inicialmente sería una investigación de solo lectura de la documentación, interfaces públicas, capacidades de instrumentación y métricas disponibles, sin acceder a credenciales ni conversaciones privadas.»
S3 «Ejecutar comparaciones reales entre Stable y NEXT.» «Preparar la validación posterior de firma y estación.» «de la firma, yo digo que firmes con la firma de angeles, por favor.»
S4 «mantener todavía la estación fuera de las primeras pruebas.» «Trabajaremos exclusivamente en:» «~/modulos_niagara_n4/n4-engineering-platform/»
## Tasks
T1 S1,S4 · isolated Gradle and #1748 checks done · 2e7671a3b
T1x S1,S3 · done · protected MinimalDash packaging and installation · 0465f488e
T2 S2,S4 · metrics · done · e64d011b3
T3 S3–4 · comparison and remaining gates · done (offline comparison and preparation) · f33f10b8c, 72c17c858
## Log
L1 dale continua hasta completar el objetivo
L2 P8 read-only: distribution /mnt/c/Niagara/Niagara-4.15.6.20; Java 8, wrapper 7.6, vendor 7.6.22, settings 7.6.3. No private data, external writes, signed release, live access or proposed migration. See n4-platform/docs/ISOLATION-POLICY.md. Base 5b258ff27.
L3 recuerda que aqui C:\Niagara\Niagara-4.15.6.20\bin\console.exe puedes utilizar los comandos, para iniciar worbench, station, etc. Tambien recueda que se tiene el mcp-n4 de la startion de Pruebas
L4 Confirmed console.exe and local mcp-n4 executable, no exposed station tool or live validation. Gradle lab gradle415-o2akYRng slotomatic and rt PASS; jar requires protected signing.
L5 Java A/B 16 comparisons twice; generated ux direct javac major 52. Metrics 6 tests; 142294 tokens 4 normalized calls, no cost. RDD review-0a0cd54bf516f222 closed; extra manual 1 MiB/+1, batch and stop checks PASS.
L6 72c17c858 links PASS, native passive. No live test; protected signer and per-role attribution unresolved. Stable hash unchanged.
L7 Later P12 evidence supersedes L4/L6 for signing. Both parts verified; artifact integrity does not establish issuer trust or complete telemetry.
