# NEXT P12 — MinimalDash on local Supervisor 4.15.6.20
Target Prueba_4_15 only. Protected signing via the project build, no private data access.
## Specs
S1 «Ejecutar la compilación mediante un mecanismo protegido de firma autorizado.» «Verificar los JAR y el firmante esperado.» «necesito que veas /build-n4-module»
S2 «Ejecutar prechecks y respaldo.» «primero detener el workbench, despues poner losjars en  C:\Niagara\Niagara-4.15.6.20\modules, iniciar workbench para leer el log, y tambien reiniciar o iniciar la station»
S3 «Validar componentes, acciones, servlets y comportamiento mediante las interfaces autorizadas.» «Comprobar recuperación y rollback.»
## Tasks
T1 S1 · parent + explorer · done · operational, no source commit
T2 S2 · parent · done · operational, no source commit
T3a S3 · parent + independent check · done for files and startup only · 0465f488e
T3 S3 · parent · partial · MinimalDash placement and offline configuration rollback verified; authenticated HTML/XHR still needed · 308f45cba
## Log
L1 Tienes permitido esto: │ P12 — Firma y estación   │ 🔒 Bloqueado                              │ Requiere mecanismo protegido de firma                 │ y esto no recuerdas como se hacia con niagara-research  Para completar la certificación real sigue siendo necesario:

 1. Ejecutar la compilación mediante un mecanismo protegido de firma autorizado.
 2. Verificar los JAR y el firmante esperado.
 3. Ejecutar prechecks y respaldo.
 4. Instalar en la estación de pruebas.
 5. Validar componentes, acciones, servlets y comportamiento mediante las interfaces autorizadas.
 6. Comprobar recuperación y rollback.?? y tambien necesito que veas /build-n4-module y tambine permitido cargar el modulo, iniciar la station y realizar las pruebas, recuerda que estamos en un workbench de laptop, que seria como el supervisor, entonces para cargar modulos nuevos a niagara y a la station, lo que se tiene que hacer es: poner los jars actualizados aqui: primero detener el workbench, despues poner losjars en  C:\Niagara\Niagara-4.15.6.20\modules, iniciar workbench para leer el log, y tambien reiniciar o iniciar la station, y de ahi cargas todo
L2 Isolated kit-main 2c42ef02, lab p12-oU3l3BzM, full fixture from 0c5f48156, private mirror excludes both target jars. WB/station not running in Windows process snapshot, no previous MinimalDash jars. Preview shows status from mock; lab-station dry run points to 4.15.6.20. No live changes.
L3 Build first returned 53 for missing deployment baseline. Confirmed new install. Corrected --first-deploy: 69 PASS / 0 FAIL / 16 skip / 1 advisory; 33 gate PASS. CheckSigned verified 5+26 signed entries, code signing validity and same leaf. Negative unsigned control rejected.
L4 Stage deploy and rollback to absence passed. Windows unsigned ps1 rejected; native tasklist and WSL path checks succeeded before build and at gate. Real ng-deploy A exit 0; no prior jars to archive, both final signed jars matched; records supervisor1.log, supervisor.installed.
L5 refcurda que tiene que ser en C:\Niagara\Niagara-4.15.6.20\bin\console.exe
L6 WB 54460 via wb.exe before L5, responds. sys.registry Module added MinimalDash-rt; unrelated module certificate warning. Native console via cmd invoked exact path, pipe timed out after 10s, separate console window PID 55196 (highestAvailable), child cmd 53244. Zero station.exe. No fallback station launch at that time. WSL pipe cannot confirm control of elevated console.
L7 «Sí, usar lab-station sin UAC (recomendado)» supersedes console.exe requirement for starting Prueba_4_15. Use the 4.15.6.20 lab-station controller, not the Windows service.
L8 «O sea necesitamos que tambien la plataforma este completa, tu continua hasta completar con el objetivo»
L9 Prueba_4_15 STARTED and answered version 4.15.6.20. Windows process path verified, ports 8443 and 4911. 7 unrelated chain warnings, default TLS warnings, BACnet timeout. verify-live exited 3 (credentials unavailable); HTTPS trust failed in Windows and WSL. No writes via MCP. See next-runtime-evidence T3 for report.
L10 Continúa con el MASTER GOAL de N4 Engineering Platform NEXT desde donde terminamos la sesión anterior. Recupera el contexto de Engram y continúa autónomamente hasta completar el objetivo.
L11 Okey, enotnces que necesitas? recuerda que tu puedes hacer todo, desde arrancar una station, detnerla, etc
L12 Trial job-1 already launched before L11. Transient removal observed: both installed files absent, both retained files match the original digests. Windows tasklist check timed out at 10s; not proof of process absence. A copy of config.bog before shutdown is not a restorable station backup. Do not rerun the trial.
L13 Trial log reached done. Separate boot captures: removal ux and startup 141137ms; addition rt and startup 159627ms. Matched both installed and retained files and documented digests; only two MinimalDash files present. One station process at exact 4.15.6.20 path owns 8443/4911, PID WSL 972830 / Windows 36164, console version confirmed. Strict TLS exit 3 (verification 18). No MCP. Static review mxuv89cz-3-sg4d: do not rerun; no proven backup, hard-coded WB PID risk, restoration not guaranteed on failure. Workbench absent post-run. Job-2 started for WB only.
L14 Independent process read-back: WB 56044 correct home, window and responding; station 36164 unchanged, responding. 38 local links verified; 0465f488e passive. No further restart or install.
L15 dale ahora ve con el objetico, hasta completar el objetivo
L16 MCP available only with project override, disabled by default. n4_describe_session: 0.9.5, only Prueba_4_15, disconnected, writes-allowed. Five drift checks passed. Installed pair and running PID confirmed. Process metadata shows --insecure-tls for local HTTPS 8443. Strict TLS still refuses self-signed before HTTP (18). No authentication or mutation.
L17 Strict TLS verifier callback preserved rejection: non-expired self-signed leaf, one DNS SAN, neither localhost nor 127.0.0.1 matches. The source guard go/internal/mcpn4/readtools/connect.go refuses insecure TLS before credential lookup absent a separate opt-in. No bypass; running build is modified. That historical inference about MCP is superseded by L18; no global policy change. T7x requires a fresh attributed event source separate from MCP.
L18 --insecure-tls for Prueba_4_15 is a deliberate operator decision for the local lab; not a blocker (user, 2026-12-19)
L19 n4_connect succeeded on the configured build. Backup and extracted BOG verified, NextProbe saved (7ee742ffa) and recovered on restart (f7b3d76b5). Neither proves MinimalDash behavior or a complete restore. 2c42ef02 is the isolated kit revision, not a NEXT change.
L20 Follow-up: next-live-closure T1–T2. Five verified batches; BOG restored and rolled back offline, never over the running station. Java route/handler tests 9/9 and one JS contract passed; anonymous 302 is not authenticated evidence.
