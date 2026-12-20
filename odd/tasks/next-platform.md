# NEXT — N4 Engineering Platform
feature/n4-engineering-platform · 6a6718282 · Stable 2dfa6344b · gates: n4-platform/docs/{DEVELOPMENT-PLAN,ACCEPTANCE-CRITERIA,ISOLATION-POLICY}.md
## Specs
S1 «Fase 2: Engineering Lab.» «Desarrolla una línea base reproducible del sistema actual.» «Compara Stable y NEXT utilizando escenarios equivalentes.» «Registra resultados, diferencias, regresiones, rendimiento, consumo de recursos y consumo de tokens cuando sea medible.»
S2 «Fase 3: Engine Foundations.» «Evoluciona n4kit y aprovecha los paquetes Go existentes.»
S3 «Fase 4: Performance.» «Optimiza CPU, RAM, almacenamiento, tiempos de ejecución, consumo de tokens, resiliencia, modularidad, mantenibilidad, compatibilidad y calidad de los resultados.»
S4 «Fase 5: CLI Evolution.» «No debilites pruebas ni elimines controles para obtener mejores resultados.»
S5 «Fase 6: Context Engineering.» «La plataforma debe reconocer las necesidades técnicas implícitas de los módulos, conservando el conocimiento y las capacidades de la skill actual sin introducir funcionalidades innecesarias.»
S6 «Fase 7: Agent Integration.» «Utiliza los subagentes existentes cuando aporten valor.»
S7 «Utiliza fixtures y entornos de pruebas aislados.» «Utiliza Java 8 real y el wrapper Gradle y plugin correspondientes a cada distribución Niagara.» «No modificar el entorno Stable.» «No reemplazar ni modificar la skill instalada.» «No modificar configuraciones globales.» «No instalar agentes globalmente.» «No modificar el PATH global.» «No cambiar NIAGARA_HOME global.» «No reemplazar los espejos existentes.» «No modificar proyectos de clientes.» «No acceder a material privado ni credenciales.» «No realizar operaciones en estaciones reales.» «No ejecutar despliegues.» Exception for the disposable local Prueba_4_15 only (L38): «es una station de pruebas por lo que puedes hacer lo que quieras». Protected lab installation, restart and changes are authorized. No field equipment, customer, Stable or global changes.
S8 «Prioriza reutilizar, después extender y solamente entonces desarrollar componentes nuevos.» «No consideres una tarea terminada sin evidencia verificable.» «La decisión de adoptar NEXT se tomará posteriormente conmigo.» «Tienes permitido relaizar commit + push + pr + pr view + issues + merge + worktrees»
## Tasks
T1 S1,S7–8 · worker · done · P2 dispatch replay + negative control · 0392248b4
T1b S1,S7–8 · worker · done · lab isolation and error reporting follow-up · fe9fc5635
T2 S1,S7–8 · worker · done (offline only) · P2 synthetic workloads and #1748 timing · e94a3ab85, 26cde4921, afff805ac, d2ac0721b
T2x S1,S7 · parent · done · 4.15.6.20 distribution checks and Gradle; #1748 not reproduced · 2e7671a3b
T3 S2,S7–8 · worker · done · P3 offline operation · dbff431bf
T4 S3,S7–8 · worker · done (synthetic) · P4 matched measurements · d8a02eb2f, 7094a1aec, 6eebcc3c6, be134064b
T5 S4,S7–8 · worker · done · P5 structured CLI · d85bfe5ae, 290ec776d
T6 S5,S7–8 · worker · done · P6 dashboard evidence · f2f98c44d, 3c67cbb07
T7 S6,S7–8 · existing roles · done (pilot) · P7 paired evaluation · 1f5dbc6d2
T7d S5–8 · worker + parent · done for pilot · dashboard dependency citation and matched P7 follow-up · 14f4e6d21, 23d44a6a3
T7x S6–8 · blocked · two requests reconciled; complete parentage, compaction and billing unavailable · c9cf12119
T8 S1–8 · parent · done · comparison and recommendations · 5b258ff27
## Log
L1 Quiero iniciar el MASTER GOAL de N4 Engineering Platform — NEXT.

   Trabajaremos exclusivamente en:

   ~/modulos_niagara_n4/n4-engineering-platform/

   Rama: feature/n4-engineering-platform

   Este proyecto forma parte de Niagara N4 Engineering Ecosystem.
   Nuestra base de trabajo es Gentle Shell + Gentle AI, utilizando
   ODD, RDD, Engram, CodeGraph y Research-SDD.

   Antes de realizar modificaciones, lee:

   1. n4-platform/docs/SESSION-HANDOFF.md
   2. n4-platform/docs/MASTER-GOAL.md
   3. n4-platform/docs/ISOLATION-POLICY.md
   4. n4-platform/docs/DEVELOPMENT-PLAN.md
   5. n4-platform/docs/ACCEPTANCE-CRITERIA.md
   6. n4-platform/README.md

   Recupera las decisiones y antecedentes relevantes de Engram.
   Consulta selectivamente los documentos arquitectónicos de:

   ~/niagara-research/docs/n4-ecosystem/

   OBJETIVO

   Te autorizo a desarrollar localmente las fases 2 a 7 de NEXT:

   - Fase 2: Engineering Lab.
   - Fase 3: Engine Foundations.
   - Fase 4: Performance.
   - Fase 5: CLI Evolution.
   - Fase 6: Context Engineering.
   - Fase 7: Agent Integration.

   Comienza por la primera tarea pendiente y continúa progresivamente
   hasta completar los objetivos verificables de todas las fases.

   AUTONOMÍA

   Toma las decisiones técnicas ordinarias de manera autónoma.

   Investiga, diseña, implementa, prueba, mide, compara, corrige,
   documenta y continúa sin solicitarme confirmación en cada paso.

   Utiliza los subagentes existentes cuando aporten valor.
   Paraleliza trabajos independientes cuando sea adecuado.
   Mantén el seguimiento mediante ODD y Engram.

   Crea commits locales pequeños, coherentes y verificables.

   Si una tarea queda bloqueada, continúa con las demás tareas
   independientes que estén autorizadas.

   Respeta los controles de revisión y consentimiento obligatorios.

   PRINCIPIOS DE INGENIERÍA

   Antes de crear código, comandos, paquetes o agentes nuevos,
   comprueba si ya existe una solución en:

   - niagara-tools.
   - niagara-go.
   - niagara-research.
   - Gentle AI.
   - Gentle Shell.
   - Engram.
   - CodeGraph.
   - Research-SDD.

   Prioriza reutilizar, después extender y solamente entonces
   desarrollar componentes nuevos.

   Evoluciona n4kit y aprovecha los paquetes Go existentes.

   Optimiza CPU, RAM, almacenamiento, tiempos de ejecución,
   consumo de tokens, resiliencia, modularidad, mantenibilidad,
   compatibilidad y calidad de los resultados.

   Utiliza Java 8 real y el wrapper Gradle y plugin correspondientes
   a cada distribución Niagara.

   La plataforma debe reconocer las necesidades técnicas implícitas
   de los módulos, conservando el conocimiento y las capacidades
   de la skill actual sin introducir funcionalidades innecesarias.

   AISLAMIENTO OBLIGATORIO

   - No modificar el entorno Stable.
   - No reemplazar ni modificar la skill instalada.
   - No modificar configuraciones globales.
   - No instalar agentes globalmente.
   - No modificar el PATH global.
   - No cambiar NIAGARA_HOME global.
   - No reemplazar los espejos existentes.
   - No modificar proyectos de clientes.
   - No acceder a material privado ni credenciales.
   - No realizar operaciones en estaciones reales.
   - No ejecutar despliegues.
   - No publicar, hacer push, crear PR ni fusionar NEXT en main.

   Utiliza fixtures y entornos de pruebas aislados.

   COMPARACIÓN

   Desarrolla una línea base reproducible del sistema actual.

   Compara Stable y NEXT utilizando escenarios equivalentes.
   Registra resultados, diferencias, regresiones, rendimiento,
   consumo de recursos y consumo de tokens cuando sea medible.

   No debilites pruebas ni elimines controles para obtener
   mejores resultados.

   CONTINUIDAD

   Mantén actualizados los documentos de seguimiento y las
   evidencias necesarias para retomar el proyecto después de
   una compactación o interrupción.

   No consideres una tarea terminada sin evidencia verificable.

   ENTREGA FINAL

   Cuando hayas completado el trabajo autorizado, entrega:

   - Estado de cada fase.
   - Arquitectura implementada.
   - Funcionalidades desarrolladas y reutilizadas.
   - Resultados de pruebas.
   - Comparaciones Stable vs NEXT.
   - Mejoras de rendimiento medidas.
   - Consumo de recursos y tokens.
   - Riesgos y limitaciones.
   - Validaciones pendientes.
   - Recomendaciones sobre qué conservar, sustituir,
     mejorar o descartar.

   El objetivo es construir una alternativa funcional, medible,
   robusta y verificable, sin interrumpir el sistema actual.

   La decisión de adoptar NEXT se tomará posteriormente conmigo.

   Comienza ahora por la Fase 2 — Engineering Lab.
L2 Tienes permitido relaizar commit + push + pr + pr view + issues + merge + worktrees
L3 L2 supersedes publication restrictions, not adoption. Stable status SHA256 7ed253f34dc1bcab7512ecf42bcf25a2653b34c14f0b5c83f700aebf7106dec9; historical staging restriction superseded by L39. Pinned niagara-research architecture 54fe299a9 CAPABILITY-MATRIX + CLI-SPEC: reuse n4kit help, not forwarded --help. Engram 23754,23758.
L4 en toda la sesion tienes permititdo esto:  Tienes permitido relaizar commit + push + pr + pr view + issues + merge + worktrees
L5 Y tambien, si rdd pide permiso, dale permiso en toda la sesion, de igual forma en gentle-ai pide revision, dale permiso
L6 Session preference recorded; native consent still requires human UI. T1 worker mxu8mtop-2-hsul. No existing comparator per explorer; reuse Go n4kit, avoid go-tool.sh links.
L7 y puedes hacer algo para que salga el diaglo de Gentle AI, asi como provocarlo para que yo de el consentimeinto en el dialogo?
L8 Explicit review requested for first real slice, use committed range to exclude unrelated .atl drift and local ODD. T2 preflight: Java 8 present, cached Gradle JUnit 4.13.2 and Hamcrest 1.3 found (SHA256 prefixes 8e495b63, 66fdef91); puretest scans HOME/.gradle not GRADLE_USER_HOME. Research mxu8n41l-3-rdka: extra adapter javac with home; cause not proven.
L9 listo, ya lo hice, y seleccione la opcion 3, pero lo puedes volver a mostrar para ver si la puse bie…
L10 Slice 6a6718282..0392248b4 (613 lines incl tests/docs; 819 cumulative, split delivery later). RED 12 failures → GREEN 23; replay 12/12 dispatch-osikjuka and dispatch-j7dynblh, status/stdout/stderr injections each exit 1. RDD approved closed review-da8f1e038e69dfb0, 120096 reviewer tokens only, see n4-platform/.lab/review-da8f1e038e69dfb0.md. Independent verifier needed commit IDs and precise commands, supplied. Worker reported out-of-scope /tmp scratch logs; do not reuse.
L11 Independent PASS 0392248b4 dispatch-vein3x0x 23.4s, 23 tests, 12/12 + 3 controls, 244 MB lab, 259 MB largest child, Stable unchanged. T1b: verify tree before hashing after tests, enforce effects, isolate test tmp and distinguish infrastructure errors.
L12 si esta todo bien, tu continua hasta completar el objetivo
L13 T2 independent preparation during T1b: synthetic Java 8 module, public JUnit cache artifacts and offline compile/lint probes. Do not time competitive benchmarks during parallel work.
L14 Slice 0392248b4..fe9fc5635 380 changed lines; review-855982e3e7863eae closed (104943 reviewer tokens only); warning R3-001 launcher permissions may be inconclusive, never accept nonzero. Differential 341.7s old FIFO hung 90s, new BLOCKED; 40 green, clean dispatch-pgn0j88c. T2 preflight 12 tests pass, fix lab root refusal and JVM temp placement before committing.
L15 P2 independent workload worker mxu9r2gl-b-dqxr. P3 map mxu9pupp-9-y25k: buildmodule/profiles.go candidate; fixture empty scaffold != CLI --profiles empty; preserve CLI baseline. #1744/45/49 not verified tracker facts.
L16 Independent PASS fe9fc5635, dispatch-jkg4omyp 12/12, 3 controls, 12 checks; 23+17=40 tests 1.13s, replay 23.7s, lab 244MB, peak single child 272MB. Stable unchanged. T2 active, no timing claim under parallel load.
L17 Slice fe9fc5635..e94a3ab85 582 lines fixture with tests/docs. Parent full-tree check only permits jvm/calls.log append, 14/14 PASS java-fixture-lydns8gj 12.293s. RDD inventory drift preflight resolved via inspect; review-1c2ab3ebf888132b approved 112927 reviewer tokens; six advisories in .lab. T2 measurement workers mxu9wapi-c-bcw5 and mxu9r2gl-b-dqxr.
L18 Java fixture independent PASS 14/14 java-fixture-c47hsiy2. Slice e94a3ab85..26cde4921 765 lines review-637a119a606cee93 closed; py_compile bytecode moved to .lab/timing-bytecode-FqRI51mP. Independent timing job lost exit/log (partial); parent saved both exit 0, 16 tests, 20 samples java-fixture-timing-irlapi99 at afff805ac. Slice 26cde4921..afff805ac 925 lines review-02b51821a2cd0b43 approved, 21 tests, 10x3, 4 controls. Review forecasts/claims in .lab/review-*.md. No speed claim. Publish only in reviewable slices.
L19 Independent afff805ac 21/21 and workloads-_uokgg9h PASS, exact interrupt stderr 143 no surviving group. d2ac0721b freezes offline baseline, 113 lines passive, links/metrics verified. T3 mxuan8vr-j-he3y.
L20 T4 research mxuarla9-k-cm52: puretest/release.go compileFlags called by run.go and adapters.go. Candidate reuse only within one build, never cache failed probes or across operations. Preserve both actual compile checks and unmodified strict historical oracle; future paired candidate oracle must require exactly one probe and compare outputs/artifacts. Before trial declare target >=5% warm median improvement with synthetic home, no >5% no-home median regression beyond 25ms noise, same Java 8, 9 rounds alternating, no concurrent benchmark, no functional differences.
L21 P3 dbff431bf, 290 diff lines. RDD review-6bbc759221986b4d approved. Independent go test ./internal/buildmodule PASS 16.168s, .lab/engine-verify-IeDiCzWX. Initial 18/18 differential r2 precommit; committed replay job-3. /usr/bin/javac resolves to JDK8. Isolation incident: git post-commit -> post-merge rebuilt kit-state in shared ~/.cache/niagara-tools/bin (361→362); Stable HEAD/status unchanged. Do not remove shared files. Future commits via bash n4-platform/.lab/git-hooks-9rBIrelO/commit.sh with XDG, TMPDIR and Go caches in NEXT, no hooks disabled. P4 workers mxuass9c-l-2fxi, mxuayzhm-o-u4ig, mxuaz8gq-p-neol.
L22 P3 PASS exact commits d2ac0721b vs dbff431bf .lab/engine-p3/committed-dbff431bf.log 18/18 exit/streams/effects, previous public cases pass. Parallel P5 development mxub184a-r-15pt depends on P3, commit after measured P4.
L23 Timing worker mxuaz8gq-p-neol failed context_length without edits, replaced with narrower mxub3bpj-s-xafi. T6 map mxub3gmg-t-vwp9: no intent router found. Reuse kit types/dashboard.md and quickref/dashboard.md, check livedoctrine allowlist, niagara-go README exit 3 unavailable not absence; no inferred writes or second facade. Keep missing evidence explicit.
L24 d8a02eb2f passive classpath trial: only 9u0mfgkf accepted for quota; prior two cp SIGXFSZ may have reached WSL crash helper, no Windows access. Do not repeat. Hook cache count remains 362; kit-state aborted while Go changed, removed 3 ignored generated indices. Regenerate with lab env after Go edits finish. T4 Go worker 19/19 precommit, 36 tests; wait for oracle before committing Go.
L25 After Go sources stabilized, .lab/git-hooks-9rBIrelO/regenerate.sh exit 0, all three generated files nonempty, kit-state symlink under .lab cache, shared count 362 Stable unchanged. Use .lab/git-hooks-9rBIrelO/commit.sh going forward.
L26 d85bfe5ae T5 independent commit before puretest (677 lines), RDD review-83aa891d6eb86f12. Isolated doc test RED -> GREEN after canonical go/cmd/n4kit/PLAN-JSON.md. Independent job lost status; parent exit 0 dispatch-dsz18xnm. Link guard worker mxubha81-y-64px. T4 comparator 7094a1aec (194 lines) review-c2cb6a11a6abe6d8, 23 tests independent PASS. Optimization 6eebcc3c6 198 lines approved review-263f629920973d2a. Trial job-8 --rounds 9 --single-probe, no-home bound 1.05×Stable + 25ms as frozen before trial. Shell env: bash n4-platform/.lab/check-VVgsofpO/run /usr/bin/python3 -I -B ... .
L27 Trial job-8 exit 0 .lab/java-fixture-timing-9pxycyd3 TARGET_MET. 18/18 pairs, 3 controls, warm home median 1.2835 vs 1.172s (-8.69%); no home 0.7725 vs 0.7755s. Synthetic only, not distribution evidence. Follow-up mxublq9q-11-pv7m strict historical and optimized suite. P6 worker mxublb5u-10-7bie.
L28 P5 290ec776d RDD review-7d02daeb9481bbb6, 56 lines, independent 24 tests incl docs and generated table. Parent rebound full dispatch-1mkl_u1n and workloads-n4zwf3s4 PASS. Verified 7 worker logs written in /tmp moved into .lab/recovered-logs-vI7IgOLi. T4 Go independent PASS.
L29 be134064b 117 diff lines medium, 24/24 default and historical override PASS; formal synthetic trial .lab/java-fixture-timing-9pxycyd3 before unrelated CLI fix. P7 lab roles-HS6Q0Pr7/protocol.md predeclared.
L30 f2f98c44d RDD review-e5dec91bef90c903 approved with advisories (.lab/review-e5dec91bef90c903.md); 32 tests, 19 legacy cases, dispatch-62204kgo PASS. Corrected N4KIT_ROOT to build-n4-module-kit after exit 3; generated A/B/C. Independent B1 reproduced trailing --budget 400 using 4096. Separate follow-up mxuc7ett-15-nbf7. P7 pilot inputs frozen before corrections.
L31 P7 paired pilot 1f5dbc6d2. Five batches, input hashes rechecked. Explicit dependency coverage still missing. No model or usage certification. RDD not due.
L32 Independent verification B1 closed. 3c67cbb07 native medium not due. dispatch-l5810tl4, workloads-1w7tfmq8 PASS. 34 tests and three exact packets, late option exit 2, no excerpt exit 3.
L33 5b258ff27 COMPARISON.md and continuity. Links, post-doc A/B/C parity, Stable status hash PASS, native passive. T2x and T7x external gates remain. No migration.
L34 Continúa con el MASTER GOAL de N4 Engineering Platform NEXT desde donde terminamos la sesión anterior. Recupera el contexto de Engram y continúa autónomamente hasta completar el objetivo.
L35 T7d: frozen A dependencies field only quotes --profiles rt,ux. Keep existing servlet-registration and preserve unknown completeness. Original five inputs sha256sum -c PASS from project root (not relative to the manifest directory). Run fresh Stable/NEXT A–E with existing roles and original protocol; no inferred cost or generalization.
L36 T7d 14f4e6d21: RED 3, GREEN 3 + n4kit suite (N4KIT_CHECK=1), vet and worker differential 15/15. Workspace assess refused unrelated untracked inventory; exact committed assess medium/no review due. Direct B historical equality assertion failed solely on three README references moved by six lines. .lab/p7-retest-DiNAYRm6/check.py compares to isolated 0465f488e and frozen inputs: exact B, A/C only dependency evidence and budget, 12235 bytes total. Same protocol.
L37 Dispatch-ox7azfwp PASS 12 cases, 3 negative controls, matched fingerprint. Fresh role responses A: Stable 2/6 both, NEXT 5/6 and 6/6; one still cited a pattern instead of naming dependencies. See AGENT-TRIAL.md for caveats. T7d report 23d44a6a3, 29 local links checked, assess medium/no review due. No cost claim. Stable status hash unchanged.
L38 es una station de pruebas
 por lo que puedes hacer lo que quieras
L39 Current scope: see next-lab-audit.md L1 for the NEXT task allowlist. L2–L5 record prior session decisions, not current permission to publish or grant native consent. T2x superseded by next-certification T1; T7x still needs end-to-end events.
L40 next-live-closure supersedes the Git wrapper recommendation: standard caches for Git, isolated .lab for testing. Two new measurements do not retroactively account for the role pilot. The operator owns Pi settings; do not rerun RPC or access settings. See next-live-closure T1–T6 before resuming.
