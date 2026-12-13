# Station diagnostics — engine stats, log levels, console messages

The triage read of a running station. How a module logs, exposes spy pages and surfaces faults is in
`types/observability.md`; console triage is `toolbelt/triage-console.sh`. `[ev: retro n4-course-parity-observability-horizons Δ4]`
Thread dumps, a remote debugger and the launcher flags an author uses are § 4.

Derivations: course deck/lab screenshots in corpus B1255 (§1255.7), B1256 (§1256.3), B1257 (§1257.10), B1236
(§1236.2). Code: `V=organized/baja/baja/vineflower/com/tridium` (4.14.0.162 decompile, under niagara-research).

## 1 · Engine-thread stall: Resource Manager statistics

The engine's resource report (Workbench Resource Manager view) holds `engine.scan.peak`, `engine.scan.peakInterscan`
(the longest gap between two engine scans after steady state, with `engine.scan.timeOfPeakInterscan`) and
`engine.queue.actions` (actions waiting for the engine thread, shown as `<now> (Peak <n>)`), next to the short,
medium and long timer queues. [CERT] `V/sys/engine/EngineManager.java:169,414-431`. A long `peakInterscan` and a
high action-queue peak date a callback or action that held the engine thread; correlate the time with the console.

## 2 · Log levels `[ev: retro n4-course-lexicon-logging-testing Δ5]`

- **Default INFO.** Every logger starts at INFO (course Lab 7 step 10; corpus B1236 §1236.2), so FINE lines are
  invisible until someone raises the category.
- **Raise one category, do not log louder.** Add the logger name (the module name, `types/observability.md` § 1) at
  FINE in Services › DebugService (type `baja:LoggingService`, `baja.lexicon:311`) or through `spy:/logSetup`
  (`V/sys/Nre.java:730`). FINE lines then reach the console but not LogHistory (`types/observability.md` § 1,
  `minimumSeverity`).
- **Two spy pages for "is it loaded, is it logging":** Spy › Log Setup lists every logger the station defined,
  while the DebugService lists only configured categories; Spy › sysManagers › registryManager lists the installed
  modules and each module's types (the place to confirm a type registered after a deploy).
  `[ev: corpus B1418 §1418.2 f]` `[ev: corpus B1417 §1417.3 f]` `[ev: retro course-coverage Δ13]`
- **Per-frame and per-poll traces go at FINE** behind `isLoggable(Level.FINE)`; INFO in a poll or receive body floods
  the console and LogHistory of every site.

## 3 · Console messages and what they mean

| Console text | Meaning | Action |
|---|---|---|
| `ActionInvokeException` → `ServerException` → `AccessControlException` | a module permission is missing; read the innermost exception (B1257 §1257.10 rule 5) | raise logger `security.niagaraPolicy` (`V/security/UIPermissionGroup.java:40`) to FINE: it prints the permission and the ProtectionDomain that failed (B1255 §1255.4). If that domain is a framework jar (`fox-rt.jar` in the course), the check reached a caller lower on the stack: wrap your call in `AccessController.doPrivileged` |
| SEVERE `Cannot stop component: <name>` | something threw out of `stopped()`/`descendantsStopped()` (`V/sys/engine/EngineUtil.java:105,123`) | in the course it was `shutdownNow()` denied without `MANAGE_EXECUTION`; the threads leak (B1255 §1255.7) |
| WARNING `Could not validate certificate path for entry … in module …` | the jar's signer is not trusted; logged only while verification is not required (`V/sys/module/ModuleClassLoader.java:77,497-503`) | it loads at `low` and fails at `medium`/`high` (B1257 §1257.10 rule 3); sign per `build-verify.md` § Signing per deploy target |
| `ModuleException: Module <m> failed signature validation: Could not validate cert chain` | the station refused the jar at `medium`/`high`: a signer mismatch first, usually the per-machine development key (`Niagara4Modules`, "For Development Purposes Only") of a direct `gradlew` build whose root has no `niagaraSigning {}` block `[ev: issue #1481]` | read the jar's signer (`openssl pkcs7 -print_certs` on `META-INF/*.RSA`, or `verify-module.sh --expected-signer <alias>`) and compare it with the station's trust store before suggesting a certificate import; rebuild through `build.sh` with the root's signing block. Never import the development key's certificate into a production trust store |
| a UI label equal to its lexicon key, or untranslated text | see `types/issues-and-gotchas.md` K1 (diagnostic lexicon) | — |

**Spanish-locale consoles print localized level names.** OpenJDK 8 `sun.util.logging.resources.logging_es`:
SEVERE `Grave`, WARNING `Advertencia`, INFO `Información`, CONFIG `Configurar`, FINE `Detallado`, FINER
`Muy Detallado`, FINEST `Más Detallado` (read from `jre/lib/rt.jar` of OpenJDK 1.8.0, 2026-10-23). A live course
station printed them upper-case (`INFORMACIÓN`, `GRAVE`, `DETALLADO`). `triage-console.sh` recognises all seven,
upper-case, in UTF-8 and in Latin-1, the two-word FINER and FINEST included (`isLevel`,
`go/internal/triageconsole`; golden cases `truth-es-levels` and `truth-informacion-level`, `TestLevelFieldTwoWord`).
Matching is exact: the unaccented `INFORMACION` is no level. `[ev: retro n4-course-lexicon-logging-testing Δ4]` `[ev: retro doc-coverage-audit Δ4]`

## 4 · Debugging a running module: thread dumps, remote debugger, launcher flags `[ev: retro doc-coverage-audit Δ11]`

**Development or laboratory station only for § 4.2, and for every verb of § 4.1 except `threads`, `version`, `heap`
and `help`.** A debugger breakpoint suspends station threads, and a station whose engine thread is suspended runs no
control logic; `kill` exits without saving. On a controller that runs plant equipment, take a thread dump and read
the console, nothing more.

Guides: `GP/` = `niagara-help/versions/4.15.6.20/guides-clean/` (under niagara-research); corpus B1296 (station
console), B1297 (launcher flags), B1230 §1230.3 and B1249 §1249.1 (debugger). The console verbs and launcher flags
are read from 4.14.0.162 code; the 4.15 set is not certified yet (niagara-research B1296-G1), so run `help` first.

### 4.1 · Thread dump of a station

A thread dump prints the stack of every JVM thread to the **station output**; it is the first read when an action
never returns, a view hangs or the engine stalls (§ 1). Three ways reach the same `threads` console verb; the
fourth row (from the host) does not use it:

| Where | Steps | What you see |
|---|---|---|
| Platform › Application Director | select the station, press **Dump Threads** (also on the **Output Dialog** window) | the dump appended to the Application output area; **Stream To File** saves the output to a file first. [CERT-doc] `GP/Platform/platDaemon-ApplicationDirector.txt` |
| Supervisor › Provisioning station proxy | invoke the **Dump Threads** action of the station proxy | the dump in that station's console output; it needs the proxy's `Is Accepting Messages` true. [CERT-doc] `GP/Provisioning/provisioningNiagara-StationProxy.txt` |
| Station console (a station started with `station <name>` in a Niagara console) | type `threads` at the `niagara>` prompt | the dump in that console `[ev: corpus B1296 §1296.2]` |
| From the station host | `jcmd <pid> Thread.print` (`jcmd` with no argument lists the JVM process ids on the host `[INFER]`) | the dump on the caller's terminal, not in the station output; it needs host access and the same operating-system user as the station, and changes nothing in the station. Take two dumps some seconds apart, as below. [CERT-live] 4.14.0.162, one run on one lab station: a JDK 17 `jcmd` against the station's Java 8 VM worked; a controller (QNX) was not tried and 4.15 is not checked. `[ev: corpus B1477]` |

- **The buttons are the console verb.** The platform daemon writes the verb as a line to the station's standard input,
  so Application Director **Dump Threads** is `threads` and **Save Bog** is `save`; `plat tellstation <station>
  threads` scripts the same thing. `[ev: corpus B1296 §1296.3]`
- **A fifth way, from the course:** "Use Ctrl+Break command in a console to do a thread dump" (a keyboard with no
  Break key has a key combination for it) `[CERT-doc]`
  `sources/n4-dev-course/text/9 Multithreaded Development.txt:191-193`.
  It is a console key, not a station verb, and the deck does not say what it prints on a daemon-started station;
  use `threads` or Dump Threads there `[INFER]`.
- **Reading it.** Find your thread by name: engine callbacks run on `Nre:Engine` (`types/logic.md`, HogsPage
  bullet), the console itself is `Nre:Console` `[ev: corpus B1296 §1296.1]`, and the station thread map is corpus
  B1238. A thread parked inside your class on a lock or a socket read is the stall. Take two dumps some seconds
  apart: a frame that sits in both is blocked, one that moved is only slow `[INFER]`.
- **Risk.** A dump only prints `[INFER]`; it is the one debugging step acceptable on a production station. Start
  Stream To File before a dump you mean to keep: the daemon's output buffer has a fixed size (**Output Settings**,
  same guide page).

Station console verbs (the `help` text lists the first eight; no official guide page lists them; the page titled
"nre (station) commands" documents the `nre` launcher) `[ev: corpus B1296 §1296.2, §1296.5]`:

| Verb | Effect | On a production station |
|---|---|---|
| `help`, `version`, `heap` | usage; JVM, home, host id and versions; total, free and used memory | safe |
| `threads` | JVM thread dump to the station output | safe |
| `save` | asynchronous save of `config.bog` | safe |
| `gc` | runs `System.gc()` | a pause on a controller heap; not on a live plant |
| `quit` | orderly shutdown, then the JVM exits | stops the station |
| `kill` | exits at once with exit code 0: no save, no orderly stop, and the daemon reads a clean exit, so Restart on Failure does not bring the station back `[INFER]` `[ev: corpus B1296 §1296.4]` | never |
| `syncmodules` (hidden) | re-syncs the module registry with the jars on disk | laboratory |
| `settestargs`, `runtests` (hidden) | drive the `-watch` test loop (corpus B1300) | laboratory |

A console prompt appears only on a station started from a console; a daemon-started station has none and takes the
verbs through the daemon. Stop a console station with `quit`, never Ctrl+C: it would not save.
`[ev: corpus B1296 §1296.1-1296.2]`

### 4.2 · Attaching a remote Java debugger

1. **Licence.** The native launcher refuses any JVM option that contains `agentlib`, `agentpath` or `javaagent`
   unless the host licence holds the `developer` feature of the Tridium licence; the refusal is a `FATAL: Can not use
   Java agent argument` line. `[ev: corpus B1249 §1249.1]`
2. **Where the option goes.** On the console command line that starts the station (or Workbench), through the
   launcher's JVM pass-through `-@`: `station <name> -@agentlib:jdwp=transport=dt_socket,server=y,suspend=n,address=8000`.
   The launcher turns `-@X` into the JVM option `-X`, so the body carries no dash of its own. [CERT-doc] course Lab
   Instructions Appendix A `[ev: corpus B1230 §1230.3]`; `-@option` is the documented pass-through, [CERT-doc]
   `GP/User/dlStationConsoleCommands.txt`.
3. **What you see.** The console prints `Listening for transport dt_socket at address: 8000`; in the IDE create a
   Remote JVM Debug configuration (attach, socket, host and port 8000) and it reports the connection. Use
   `suspend=y` to stop at startup code such as `started()`. `[ev: corpus B1257 §1257.7]` `[ev: corpus B1230 §1230.3]`
4. **Switching it off.** The option lives only on that command line: `quit` the station and start it without it.

How to pass the agent option to a station the platform daemon starts is not covered by our sources; debug a station
you start from a console.

**Risks, and why this never goes on a production station.** A breakpoint on the engine thread stops every component's
`execute()` and every timer until you resume, so outputs hold their last value and safeties do not run `[INFER]`; a
station whose engine stops answering can be terminated `[INFER]` by the engine watchdog and then restarted by the daemon
(Restart on Failure, [CERT-doc] `GP/Platform/platDaemon-ApplicationDirector.txt`). `server=y` opens a listening TCP
port on the host for as long as the station runs.

### 4.3 · Launcher and console flags an author uses `[ev: corpus B1297]`

Every Java launcher shares one grammar: `-name:value`, split at the first colon, names case-sensitive (`-locale:en_US`
works, `-locale=en_US` does not); `-?`, `-help` and `-usage` print the usage. `[ev: corpus B1297 §1297.1]`

| Command | Use | Notes |
|---|---|---|
| `nre -modules:<pattern>` | list the installed modules that match | is my jar seen, and which version. [CERT-doc] `GP/User/dlStationConsoleCommands.txt` |
| `nre -buildreg` | force a registry rebuild | after replacing a jar by hand in a laboratory install |
| `nre -props`, `-hostid`, `-licenses`, `-version` | system properties, host id, licence summary, NRE version | `-licenses` answers "does this host hold my feature" (`types/security.md` § 5) |
| `nre -rp:<key>[,<key>]` (in the usage text, not in the guide) | restrict the runtime profiles loaded to `ux`, `wb`, `se`, `doc` | reproduces a controller that lacks `wb` on a workstation `[ev: corpus B1297 §1297.2]` |
| `<launcher> -@<jvm option>` | pass one option to the JVM | at least two characters after `-@`, no dash: `-@Xmx512m` `[ev: corpus B1249 §1249.1]` |
| `station <name> -bootFile:<file>` (no guide page) | boot from another file of the station folder instead of `config.bog` | try a saved copy without overwriting the live file `[ev: corpus B1297 §1297.3]` |
| `wb -profile:<type>`, `wb -locale:<x>`, `wb -theme:<name>` (`-theme` is not in the guide) | open Workbench in a profile, a locale or a theme | checks a lexicon or a theme module without changing user options `[ev: corpus B1297 §1297.4]` |
| `test <module>`, `test <module>:<Type>`, `test <module>:<Type>.<method>`, `-v:<1-10>` | run TestNG types | `types/moduleTest.md`; only registered `BTestNg` types run `[ev: corpus B1297 §1297.6]` |
| `nre -watch` / `test -watch` with console `settestargs` | the rebuild-and-rerun test loop | needs the `developer` licence feature `[ev: corpus B1297 §1297.2]` |
| `niagarad /console`, `/trace`, `/echostation` (no guide page) | run the platform daemon in the foreground, force every log filter to FINE, copy station output into daemon output | laboratory host only `[ev: corpus B1297 §1297.5]` |

- **A JVM property on the command line can be ignored.** `-@Dkey=value` over a key of the command-line blacklist
  (`niagara.moduleVerificationMode`, `program.requireSigning` among the defaults) is dropped with an `Ignoring command
  line property` warning unless the launching user can lock `defaults/system.properties`; edit that file with
  Workbench and the stations stopped instead. `[ev: corpus B1297 §1297.2]`
- **Station exit codes the daemon reads:** `-2` missing arguments, `-3` not licensed, `-4` station folder or boot
  file missing, `-5` database not loadable, `-7` boot failed or boot file locked; the daemon does not restart after
  any of them. `[ev: corpus B1296 §1296.4]`
- **`NRE_CONSOLE=false`** in the environment starts a station without its console thread. `[ev: corpus B1296 §1296.1]`

## 5 · Forced garbage collection `[ev: issue #1326]`

A forced full collection (`System.gc()`, `Runtime.getRuntime().gc()`) pauses every thread of the JVM, so on a
single-core controller it stops the engine for as long as the pause lasts. The platform forces collections only in a
few named places: the Spyder check on every call, the IRM check between retries, the system-monitor heap monitor
(every 15 minutes by default), the controller low-heap test and the Spyder load job
(`BSpyderConfigurationService.java:118`, `MemoryUtils.java:48`, `BHeapMemoryMonitor.java:131`,
`BSystemPlatformServiceQnx.java:737`, `BLoadJob.java:119`, `:162`, `:223`; 4.14.0.162, and the monitor slots and
constants are the same in 4.15.6.20) `[CERT]` `[ev: corpus B1489 §1489.5.2, §1489.7]`. Module code that forces one adds
to them. The length of the pause is not measured here; an older block quotes 100 to 500 ms on a 1 GB heap and 500 ms to
2 s on 4 GB without marking its source `[INFER]`.

- `toolbelt/lint-no-forced-gc.sh <src-root>` WARNs each of the three calls (`System.gc()`, `Runtime.getRuntime().gc()`,
  `Runtime.gc()`) in main source; `srcTest/` and a part's own `test/` and `build/` are not read, and a call in a comment
  or a string is not one. `report-module` runs it on every artifact's `src/`.
- A call that is meant (a laboratory-only path, an install-time step) stays, with its reason on the line above:
  `// gc-ok: <reason>`. A marker with no reason, one further up, or one that trails code does not silence it.
- The console `gc` verb in § 4.1 is not module code and stays: a pause on a controller heap, not on a live plant.

## 6 · A heap guard for an expensive operation `[ev: corpus B1489 §1489.3.1]`

An operation that can exhaust the heap (a large load, a discovery, a bulk import) may refuse before it starts. The one
guard of that kind in a vendor module is the Spyder check, and it is a poor model to copy. Four rules for a module's
own guard (Spyder classes at `organized/honeywellSpyderTool/honeywellSpyderTool/vineflower`, 4.14.0.162):

1. **Compare the free heap against `Runtime.getRuntime().maxMemory()`, not the committed heap.** The Spyder check
   divides `freeMemory()` by `totalMemory()`, the heap committed so far and not `-Xmx`
   (`BSpyderConfigurationService.java:119-122`); on a heap that can still grow it can refuse well before `-Xmx` is
   reached `[INFER]` `[ev: corpus B1489 §1489.3.1]`. The room left is `maxMemory() - (totalMemory() - freeMemory())`
   `[INFER]` (arithmetic on the three `Runtime` methods). The controller's own low-heap test also reads the committed
   heap, and acts only when it already equals the maximum (`BSystemPlatformServiceQnx.java:727-732`).
2. **Never force a collection to take the reading.** The Spyder check calls `Runtime.getRuntime().gc()` first, on every
   call, on the caller's thread (`BSpyderConfigurationService.java:118`); § 5 says what a forced collection costs and
   `toolbelt/lint-no-forced-gc.sh` WARNs the call. The controller test re-tests after a forced collection
   (`BSystemPlatformServiceQnx.java:737-738`); that one is the platform's own.
3. **Log the refusal with the numbers** (free, used, maximum and the limit). The Spyder check and its three callers have
   no log call; the refusal is a lexicon key `HeapLimitReached` (`BDeviceModeActions.java:243-246`)
   `[ev: corpus B1489 §1489.3.1]`. The controller test logs `Low HeapSpace: heapFree ... < minFree ...` at WARNING
   (`BSystemPlatformServiceQnx.java:741-743`).
4. **Keep the limit as a documented slot with its unit and default, and put the limit in the refusal text.** The Spyder
   share is a slot, default 30, unit percent, facets 0 to 100 (`BSpyderConfigurationService.java:50`), but its refusal
   text is "Cannot perform action. Heap space has reached the configured Limit." and names no number
   (`honeywellSpyderTool.lexicon:1546`).

The Spyder classes were read in 4.14.0.162 only: there is no Spyder module in the 4.15.6.20 install, so the check is
not verified there (block 1489, gap B1489-G4) `[ev: corpus B1489 §1489.3.1]`. No lint checks rules 1, 3 and 4 yet;
rule 2 is `lint-no-forced-gc`. `ORCHESTRATION.md` § 3.b item 14 asks the four at design time.

## 7 · Comparing a class between two installs and recording a query `[ev: issue #1329]`

A probe that compares a class or a member between two Niagara installs (a deprecated-API table, an API inventory for an
upgrade review) and a probe that records a query for later reading both fail the same quiet ways when written by hand.
Never trust an `IDENTICAL` from a script without the controls below: a table or a lint built on an "identical" that
nobody can trust inherits the mistake.

- `toolbelt/javap-diff.sh [--show] [--min-lines N] ROOT414 ROOT415 MODULE-JAR-GLOB CLASS [METHOD-REGEX]` prints
  `IDENTICAL`, `DIFFERENT`, `MISSING-414`, `MISSING-415` or `MISSING-BOTH` on its first line (exit 0, 1, 2) and stops with
  exit 3, a named cause and no verdict on a root that is not a directory, a glob that matches several jars, a `javap`
  failure that is not "class not found", output under 10 lines or a method regex that matches nothing on either side.
  The hand-written loop prints "identical" in each of those cases: it compares the error text of a class missing in both
  jars, an empty match against an empty match, two copies of one `javap` failure.
- `IDENTICAL` proves the same members with the same signatures and the same instruction sequence, operands, branch and
  switch targets and exception ranges (constant-pool indexes are ignored). It does not prove byte-identical class files,
  annotations, stack maps, line tables or anything outside the compared members, and `DIFFERENT` is no behavioural change
  until the `--show` diff is read.
- `toolbelt/q.sh [-C DIR] [-o LOG | -O LOG] [-e] LABEL COMMAND` runs one query under `pipefail`, records stdout and
  stderr in labelled sections with their line counts, never truncates, and records the real exit code: a `grep ... | head`
  that found nothing records 1, not the 0 of `head`. It exits 0 once the record exists (`-e` passes the command's exit);
  `-O` truncates the log first so a re-run does not append a second copy.
- `tests/probe-helpers.bats` runs each failure mode against the naive loop (which it fools) and against the helper (which
  it does not). Compiled output only: a source-level comparison needs the decompiled text and is another tool.
