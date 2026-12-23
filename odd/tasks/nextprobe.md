# NEXT — NextProbe 1.0.0 · P3 (temperature facets and boot smoke)
Target: Prueba_4_15, local Niagara 4.15.6.20 only. Preserve Stable, MinimalDash, private material and station data.
## Specs
S1 «Crea un módulo» «Crear NextProbe (recomendado)» «Módulo nuevo y aislado. Convierte °C a °F con datos simulados: 0 → 32 y 100 → 212. Permite comprobar el resultado dentro de Niagara sin controlar equipos.»
S2 «compílalo, fírmalo»
S3 «instálalo en la estación de pruebas»
S4 «verifica que funciona»
## Behavior decisions
| Decision | Answer |
|---|---|
| Scope | Selected NextProbe; two simulated Celsius examples only. No equipment, control logic, operator actions or external I/O. |
## Checks skipped
No dashboard, controls, clients, device writes, links or migration. No source baseline for a first deployment.
## Tasks
T1 S1 · worker and parent · done · rt component and tests · 6c71cb50d
T2 S2 · parent · done · protected build and verification · 6c71cb50d
T3 S3 · parent · done for installation and restart · source 6c71cb50d · deployment evidence below
T4 S4 · parent + verifier · done · detached 41df987c5, mounted 7ee742ffa, restart f7b3d76b5 · loader trust warning remains
## Log
L1 Crea un módulo, compílalo, fírmalo, instálalo en la estación de pruebas y verifica que funciona
L2 Selected «Crear NextProbe (recomendado)» — «Módulo nuevo y aislado. Convierte °C a °F con datos simulados: 0 → 32 y 100 → 212. Permite comprobar el resultado dentro de Niagara sin controlar equipos.»
L3 Historical preflight (local transport decision superseded by L16). Existing isolation and P12 safeguards apply. No global changes, no insecure authentication or direct credential access; no configuration writes without restorable backup, MCP scope, dry run, confirmation and read-back. No forced process termination. Station 972830 already running. New NextProbe-rt.jar absent at initial check. Risk: item 5 (lab deployment).
L4 Kit resolution 2c42ef02 under n4-platform/.lab/nextprobe-U150IVpu/kit, generated index, orient-guard PASS. Use BUnit.convertTo (javap on 4.15.6.20). Two simulated read-only outputs, no link-in targets or consumers.
L5 Worker mxuwvsu4-c-k1v2 RED: compilation missing BNextProbe. Plain JVM preflight fails initializing Sys.loadType (Niagara runtime needed). First Gradle build generated both slots, succeeded, verify 17 PASS, but handoff exit 50: System.out lint FAIL and module map WARN. Replaced output with java.util.logging and added strict module map; no installation attempted.
L6 Strict map follow-up: compiler and 17 checks passed, handoff exit 50 (L3 role package, MM5 real srcTest required). Added Sys.getType registration assertion and srcTest output verifier. Empty, mutated and duplicated synthetic transcripts rejected; positive control passed. Real NRE run remains required.
L7 build-3.log CLEAN 39/0/0, 8 skips, one advisory, verify 17/0/2. SHA-256 9606fd7425c4307f3f584f55c0da1b662407d8fdd246e9a29f59f4779ca3f936; same signing leaf as previous signed module. Corrected local acceptance assertion: name NextProbe-rt vs moduleName NextProbe. Independent mxux5vhh-e-m8mt checked bytecode and JAR, approved RDD review-e9f2d3b3be3f9e44. S3/S4 pending. No global trust or configuration changes.
L8 Isolated ng-deploy C --with-slotomatic --first-deploy stage exit 0; signed pair comparison against existing MinimalDash signer, acceptance and byte comparison successful. Removed only staged copy to stage/recovered; rollback to absence passed. Deployment, not configuration editing.
L9 Workbench closed normally, shutdown marker 15:26:37; initial idle check failed before deploy began. No target JAR or deploy log. Windows confirmed old PID absent, zero WB/station processes and zero listeners. Job-13 uses a fresh Windows precheck plus original guards, not another shutdown.
L10 Job-13 ng-deploy C --with-slotomatic --first-deploy exit 0. 16 + 17 passes, type 1/1, no older JAR; installed b1240c63bb79f54e11c7205d056209543a9f64616b029bac27a65e76a2f716b4. Byte-identical to fresh build. Relative to rehearsal, two identical classes and palette/lexicon; module.xml only buildMillis changed. WB job-14, station job-15, listener-bound native proof job-16.
L11 WB discovery line 4, Prueba_4_15 startup line 47, total 172633ms. New station PID 1012263 WSL / 30208 Windows. Console 4.15.6.20, one station owns 8443/4911, WB responsive. No NextProbe error found. Native nre job-16 exit 0; registered type, detached component and both getters passed. Not a mounted station instance.
L12 Native log strict check failed on line 9 (loader: Could not validate cert chain). Signature intact but no proof of signer trust. Station console triage exit 0. NRE numeric check and transcript verifier passed independently. Evidence in 41df987c5; 17 local links and installed SHA-256 verified.
L13 Native nre-tool deps exit 0, output exactly baja. Installed checksum unchanged. Stable still 2dfa6344b, status digest 7ed253f34dc1bcab7512ecf42bcf25a2653b34c14f0b5c83f700aebf7106dec9.
L14 Local kit retro 2026-12-19-nextprobe-native-trial.md pending with 2 proposals. Generated state and index sweep exit 0. No publication. Risk: item 5 (first install on lab Supervisor).
L15 User: «Solo hazlo:  - Integración dentro de la estación: ejecuté el componente con el runtime real de Niagara, pero todavía no lo he
   colocado en un Wire Sheet de Prueba_4_15. Para hacerlo quedan pendientes la conexión autenticada segura y el
   respaldo restaurable de la configuración.» Selected «Ejecutar en WsDemo». User: «Dale, conitnua».
L16 T4 live follow-up complete 7ee742ffa. MCP n4_connect succeeded with existing lab policy, three verified batches. Backup ZIP hash and config recovery checked, no live restore. WsDemo/NextProbe handle 71391 and 4,40,22 confirmed in saved XML. Read 32,0 °F and 212,0 °F after save. No links. MCP retrospective: no new deltas. Strict signer and HTTPS trust not established.
L17 Restart verified 71391, placement and both conversions. The original detached trial retro is preserved under n4-platform/docs/retros/ with two pending proposals. 2c42ef02 belongs to the isolated kit.
