# Known issues & gotchas — N4 module development

Cross-cutting traps a builder MUST know.  Format per entry:
**Symptom** / **Root cause** / **Fix/avoidance** / Evidence + kit coverage.

---

## A — Schema & upgrade safety

### A1 · Slot retype → station fails to boot (OUTAGE)
**Symptom:** station refuses to load (`App Failed`, `Cannot load station`, `ClassCastException`
in `ValueDocDecoder`) after deploying a module update.
**Root cause:** the `.bog` file binds each slot by Java type; if the on-disk stored type no
longer matches the class, `ValueDocDecoder` cannot decode → OUTAGE.
**Fix:** NEVER retype a live slot.  ADD a new slot with the new type; optionally migrate
the value in `started()` by detecting the orphaned dynamic slot name; deprecate the old slot.
[ev: corpus B739 §739.2] — **Kit coverage: METHODOLOGY.md § Schema / upgrade safety + schema-risk.sh (FOLDED)**

### A2 · Remove/rename stored enum tag → OUTAGE
**Symptom:** station fails to boot or throws `InvalidEnumException` on a `.bog` with a stored
enum value whose tag was removed.
**Root cause:** `.bog` stores enum values by tag name; the `getRange().get(staleTag)` path throws
`InvalidEnumException` unwrapped.  `@Range` enum-tag changes are NOT auto-detected by
`schema-risk.sh parse_slots()` — it harvests only `@NiagaraProperty` entries.
**Fix:** ADD enum tags, never remove or rename a tag deployed to a live station.  Manually diff
`@Range({...})` declarations before a schema-change deploy.
[ev: corpus B754 §754.6] — **Kit coverage: METHODOLOGY.md § Schema / upgrade safety + schema-risk.sh; @Range blind spot
= schema-versioning-upgrade-safety-deltas Δ4 (PENDING)**

### A3 · Cross-module @NiagaraProperty type= → Missing class at station load
**Symptom:** `Missing class <module>:<EnumType>` at station load; `verify-module.sh` and
`gradlew build` are both GREEN.
**Root cause:** A `compileOnly(files(...))` dep makes the foreign class visible to `javac`
but NOT to the Niagara gradle plugin classpath; the type is not bundled in the module jar;
at load time the station cannot resolve it.  [ev: corpus B740 §740.2]
**Fix:** Use a plain `double` (or a local re-declaration of the enum) for cross-module values.
If you must share the type, declare it as an `nre()` runtime dep (not `compileOnly`).
**Proposed check:** `check_cross_module_type` WARN in verify-module.sh (schema-versioning Δ5 PENDING)
[ev: corpus B740] — **Kit coverage: schema-versioning-upgrade-safety-deltas Δ5 (PENDING)**

### A4 · Renumbering enum ordinals is safe for .bog but breaks Fox/binary links
**Symptom:** a supervisor reads the wrong enum tag from a JACE point over Fox; no error logged.
**Root cause:** `.bog` is tag-based (safe); Fox protocol encodes enum values as integer ordinals;
renumbered ordinals decode to the wrong tag silently on the remote side.
**Fix:** Never renumber enum ordinals on a value that crosses a Fox link.  The `schema-risk.sh`
CSV entry `renumber_enum_ordinals,SAFE` is technically correct for .bog but hides the Fox hazard.
**Proposed check:** `schema-risk.sh` WARN row for this kind (schema-versioning Δ6 PENDING)
[ev: corpus B754 §754.6] — **Kit coverage: schema-versioning-upgrade-safety-deltas Δ6 (PENDING)**

### A5 · Missing class at station start: class-name/module-version mismatch
**Symptom:** `SEVERE sys.registry: Missing class for "Module:Type"` logged at station start
after a module deploy; affected components fail to instantiate or the station loads only
partially.
**Root cause:** the deployed jar carries a different class name or module version than the
`.bog` file that references it; the registry cannot resolve the type at runtime.  Distinct
from A3 (compile-only dep not bundled): here the class exists in the jar but the symbolic
identity does not match what the .bog stored.
**Fix:** after every deploy, grep the station log for `Missing class` before marking the
deploy complete.  A post-deploy gate (currently manual) should block commissioning until the
log is clean.
[ev: mem panccadia-station-audit-log] — **Kit coverage: none (post-deploy gate = PENDING)**

---

## B — Timer / clock lifecycle

### B1 · Self-armed timer only in atSteadyState() → silently never fires at commissioning
**Symptom:** a periodic timer-driven action (defrost cycle, compressor rotation, poll)
never executes when the component is mounted onto a station that is already running
(e.g., drag-drop during commissioning or after a component enable).  No error is logged.
**Root cause:** `atSteadyState()` fires ONCE during station bootstrap, after the steady-state
timeout (default 10 s).  A component mounted AFTER the station reaches steady-state receives
`started()` but NOT `atSteadyState()`.  Arming only in `atSteadyState()` leaves the ticket
permanently un-armed for late-mounted instances.
**Fix:** Override BOTH hooks with the Tridium canonical idiom:
```
  atSteadyState(){ if(isRunning()) arm(); }
  started(){ super.started(); if(Sys.atSteadyState()) arm(); }
  clockChanged(BRelTime shift){ try { arm(); } catch(Throwable t){ … } }  // optional, cheap
```
The `started()` + `Sys.atSteadyState()` guard fires exactly-once across both paths and avoids
the NotRunningException race on boot.  Missing `clockChanged` leaves a stale absolute
next-fire target after an NTP or manual clock step of 1 s or more (a daylight-saving change does not call
`clockChanged`; wall-clock work that must follow local time belongs to a `TriggerSchedule`, `types/logic.md`
§ Safety fail-modes & timers). `[ev: corpus B1482 §1482.1, §1482.2]`
**Live case:** BDefrostController (ModuleA-rt), client A, defrost never fired.
[ev: corpus B729 §729.4; retro self-firing-timer-needs-started-not-only-atsteadystate #1] — **Kit coverage: types/logic.md § Safety fail-modes & timers (FOLDED)**
**Lint check:** `lint-timers.sh atSteadyState-only-timer` WARN — detects a class that arms in
`atSteadyState()` without a `started()` override.
[ev: retro 2026-09-18-insights-issues-catalog-deltas Δ2]

### B2 · Clock.schedule/schedulePeriodically with delay ≤ 0 → IllegalArgumentException
**Symptom:** a timer silently fails to arm; the action never fires; no startup error visible
unless debug logging is enabled.  The component appears healthy (running, no fault).
**Root cause:** a nonpositive relative delay or period raises `IllegalArgumentException`.
[ev: docSource `javax/baja/sys/Clock.java:168-169,220-221` (relative overloads)]
**Fix:** validate `delay > 0` before every `Clock.schedule`/`schedulePeriodically` call;
set the property's `min` facet > 0 so the UI enforces the constraint.
[ev: corpus B801] — **Kit coverage: METHODOLOGY.md § Kit maintenance + lint-delays.sh FAIL check (FOLDED)**

### B3 · State/anchor slots must be set BEFORE calling Clock.schedule
**Symptom:** after a schedule that throws (e.g., `NotRunningException` in `activateLinks`),
the display anchor slot (e.g., `nextDefrostTime`) remains null/uninitialized permanently.
**Root cause:** if the `Clock.schedule(...)` line throws, subsequent lines in the same method
(including `setNextX(...)`) never execute, leaving UI state orphaned.
**Fix:** write all state and anchor slots BEFORE calling `Clock.schedule(...)`.  Guard any
`Clock.schedule` that is reachable from `activateLinks`/`changed` with
`if(!Sys.atSteadyState()) return;` to prevent early scheduling on boot.
[ev: corpus B729 §729.4; retro self-firing-timer-needs-started-not-only-atsteadystate #3; retro self-firing-timer-needs-started-not-only-atsteadystate #2] — **Kit coverage: retro self-firing-timer-needs-started-not-only-atsteadystate
(FOLDED); not yet a lint check**

### B4 · Clock.schedule zero-delay: Math.max(0L, delay) floor at 0 is still rejected
**Symptom:** a self-firing timer silently never arms despite a `Math.max(0L, delay)` guard;
the component appears healthy (running, no fault) and logs nothing.
**Root cause:** `Math.max(0L, delay)` can still yield zero. See B2 for the `lint-delays.sh` FAIL check.
[CERT] `com/tridium/sys/engine/EngineManager.java:327-328,365-366` rejects nonpositive relative delays and periods.
**Fix:** validate the setting and set its `min` facet to at least 1 ms. If clamping is appropriate for this timer,
use `Math.max(1L, delay)` for a delay in milliseconds. This is not a guarantee of when the action will run.
[ev: mem coldroompan-defrost-time-le-0-bug] — **Kit coverage: METHODOLOGY.md § Kit maintenance (FOLDED)**

**Timer API:** `Clock.schedule` and `Clock.schedulePeriodically` require a mounted, running component.
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/execution.txt:36-38`
`lint-clock-zero-floor.sh` WARNs on `Math.max(0…)` and `Clock.schedule` in one file. Check whether the delay uses it.

---

## C — Test infrastructure

### C1 · Plugin 7.6.17 moduleTestAnnotationProcessor bug → niagaraTest 0 tests
**Symptom:** `gradlew niagaraTest` completes successfully with `Total tests run: 0`; no
diagnostic message explains why.
**Root cause:** `com.tridium.niagara-module` plugin 7.6.17 — the `moduleTestAnnotationProcessor`
does not generate `moduleTest-include.xml` for `@NiagaraType` test classes in srcTest.
`writeTestModuleXml` task finds no input and produces no output; `niagaraTest` discovers zero types.
**Fix (current workaround):** use pure-JUnit tests (no Baja types, no BTestNg) as the WSL gate.
These run via standalone `javac + junit-4.13.2.jar`, not via `niagaraTest`.  When Tridium
ships a fix: add `BTestNg`-extending class + BAJA AUTO region + `testModuleManifest {}` block
to srcTest; verify `moduleTest-include.xml` is produced; check `niagaraTest` count > 0 on Windows.
**Note:** even without the bug, `niagaraTest` ONLY runs BTestNg/TestNG tests discovered via the XML.
Pure `org.junit.Test` classes are never run by `niagaraTest` regardless of plugin version.
[ev: corpus B807, B1028 §1028.2] — **Kit coverage: retro qa-stack (FOLDED); proposed verify-module.sh
WARN for missing moduleTest-include.xml = sdk-examples-kit-deltas Δ2 (PENDING)**

### C2 · BComponent cannot be constructed in plain JUnit / WSL (offline instantiation boundary)
**Symptom:** `NullPointerException` or `ExceptionInInitializerError: Sys not initialized`
when constructing a `BComponent` subclass in a plain JUnit test or WSL environment.
**Root cause:** `BComponent` construction requires `Sys.init()` + the NRE kernel; `BAbsTime.make()`,
`Sys.loadType()`, `BComponent.getSlotValue()`, and all Baja slot machinery are non-functional
without the full runtime environment.
**Fix:** extract all logic that can be unit-tested into Baja-free static helper methods (no imports
from `javax.baja.*`).  Test those with plain `org.junit.Test` in WSL.  For lifecycle and
link-graph tests, use BTestNg + a test station (Windows only, requires niagaraTest fix).
[ev: corpus B741, B1028 §1028.5, memory baja-offline-instantiation-boundary] —
**Kit coverage: retro qa-stack (FOLDED)**

### C3 · rt lifecycle seam (cancelRunTickets vs cancelTicket) invisible to pure JUnit
**Symptom:** outputs lock OFF (or ON) permanently after a refactor; all lint checks and pure
JUnit tests stay GREEN; the defect surfaces only on a live station.
**Root cause:** the choice between `cancelRunTickets()` (cancels ALL tickets) and
`cancelTicket(t)` (cancels ONE ticket) inside a lifecycle method (`stopped`, `atSteadyState`,
etc.) is not observable by static lint or by pure JUnit — there is no live NRE seam in WSL.
The incorrect cancel intent silently passes every offline check.
**Fix:** include a read-level review step that audits ticket-cancel intent against the
described lifecycle contract; supplement with a live-harness or BTestNg station check on
Windows.
[ev: mem coldroompan-defrost-time-le-0-bug] — **Kit coverage: none (gap; live harness check
recommended per the C9 bless gap in the same memory)**

### C4 · -ux modules missing Jasmine → silent browser-side test failures
**Symptom:** no JavaScript/Jasmine tests run for a `-ux` module; the build stays GREEN;
`niagaraTest` may also report 0 tests (see C1 for the Java-side plugin 7.6.17 bug).
**Root cause:** `-ux` module scaffolding does not add Jasmine as a devDependency by default,
so browser-side test suites are never discovered or executed.  The two issues are independent:
the missing Jasmine dep silences ux tests even when the plugin bug (C1) is resolved.
**Fix:** add Jasmine (and any required test runner) to the `-ux` module's `package.json` or
build config; see `types/dashboard.md` DUX-TEST1 for the required devDeps.  Also pin the
plugin away from 7.6.17 as described in C1.
[ev: corpus B1028] — **Kit coverage: types/dashboard.md DUX-TEST1; C1 covers the Java-side
plugin angle**

---

## D — Build & tooling false positives

### D1 · report-module.sh plano FAIL false positive on a 3D / non-plano SPA
**Symptom:** `report-module.sh` exits non-zero with `plano Rc: IMG_W/IMG_H not found`; the
module is a 3D three.js SPA with no plano overlay.
**Root cause:** `report-module.sh` auto-runs the plano check on any -ux profile; the check is
only meaningful for 2D plano-overlay dashboards.
**Fix/avoidance:** read the module's UI kind before treating the FAIL as a defect; it is a false
positive for any 3D or non-plano SPA.  Pending: make `--plano` opt-in only.
[ev: corpus B1015 §1015.5] — **Kit coverage: umbrelladashboard-module-creation Δ1 (PENDING)**

### D2 · verify-module.sh phantom-dep false WARN on Gradle project-dependency form
**Symptom:** `verify-module.sh` emits `WARN phantom-dep` for a dep declared as
`api(project(":MOD-rt"))` in `build.gradle.kts`.
**Root cause:** the phantom-dep check recognizes only string-form deps (`api(":x")`,
`nre(":x")`); Gradle project-dependency form is not parsed.
**Fix/avoidance:** this is a known false positive; the dep is legitimate.  Pending: fix
phantom-dep to recognize `project(":")` form.
[ev: corpus B1015 §1015.4] — **Kit coverage: umbrelladashboard-module-creation Δ2 (PENDING)**

### D3 · Gradle plugin version 7.6.17 is coupled to the N4.14 SDK family
**Symptom:** build fails to resolve the plugin (`Plugin [id: 'com.tridium.niagara-module',
version: '7.6.17'] was not found in any of the following sources`) when `niagara_home`
points to a different SDK version.
**Root cause:** the `pluginManagement` block in `settings.gradle.kts` pins plugin 7.6.17; the
plugins resolve from `niagara_home/etc/m2`; mixing SDK families creates a version mismatch.
**Fix:** keep `gradlePluginVersion` in `settings.gradle.kts` aligned with the SDK family in
`gradle.properties niagara_home`.  Changing the SDK requires a matching plugin version change.
[ev: corpus B1016 §1016.2] — **Kit coverage: n4-client-build-config-standard Δ1 (PENDING)**

### D4c · Split-package first-dependency-wins silent shadow `[ev: retro module-hardening-failure-modes-deltas Δ12]`

**Symptom:** a class from module B is silently replaced by a same-named class from module A; no error or warning is logged; behavior differs between stations with different module deployment orders.

**Root cause:** N4 is **NOT OSGi** — there is no package-level isolation between modules. When the same Java package (e.g. `com.vendor.common`) appears in two modules (A-rt and B-rt), the `ModuleClassLoader` uses **first-dependency-wins** (resolved by declaration order in `module.xml` + a `lastModuleScanned` cache). The second module's version of any class in that package is **silently shadowed** — no error, no warning, no diagnostic.

**Rule:** one Java package belongs to exactly one module. If a class must be shared, put it in a dedicated shared module and list it as a dependency (`nre()` dep), never copy it into two modules.

**Check:** `toolbelt/split-package-check.sh [--strict] <project-root>` — one WARN row per Java package declared under the `src/` of two or more modules (a module = a directory with `module-include.xml` or `build.gradle[.kts]` next to `src/`; each -rt/-ux/-wb artifact counts). Project-level, so `report-module.sh` (one module) does not run it: run it on the project checkout before a release; `--strict` (exit 1) is the client-repository gate (issue #142): the push-time hook `templates/client-pre-push`, installed with `scripts/install-client-hooks.sh <client-repo>`, or the GitHub Actions template `templates/split-package-check.yml` for a client repo with CI. Loader evidence: `ModuleClassLoader.nfind()` asks the parent, then the module's own jar, then its dependencies (a sticky last-hit cache, the deps whose manifest types declare the package, then every other dep) and the first hit wins (`com/tridium/sys/module/ModuleClassLoader.java:186-294`; package map from `<types>` only, `NModule.java:333-335`). [ev: retro module-hardening-failure-modes-deltas Δ12]

[ev: corpus B1125] — **Kit coverage: see types/structure.md `module-include.xml` authoring**

### D4b · Bytecode version > Java 8 (major > 52) → raw `UnsupportedClassVersionError` bypasses catch(Exception) `[ev: retro module-hardening-failure-modes-deltas Δ11]`

**Symptom:** station log shows `UnsupportedClassVersionError: Unsupported major.minor version` on module load; no `Exception` is caught by the module's own error handlers; the module fails to load entirely. The build succeeds with no warning.

**Root cause:** N4's `ModuleClassLoader` does NOT wrap `UnsupportedClassVersionError`. This error is a `LinkageError` (extends `Error`, NOT `Exception`) — `catch(Exception)` does not catch it. Any class compiled with Java 9+ (major ≥ 53) in the module jar or in a bundled ext-jar triggers this error at class-load time. A module compiled at Java 8 (major 52) that bundles a third-party ext-jar compiled at Java 11+ (major 55) fails the same way.

**Fix:** pin `sourceCompatibility = JavaVersion.VERSION_1_8` (major 52) in the module's `build.gradle.kts`. For bundled ext-jars: verify the class-file major version of each bundled jar (`javap -verbose <path>/Foo.class | grep major`) before bundling. Reject any bundled jar with major > 52.

**Lint:** `toolbelt/lint-bundled-jar-class-version.sh` FAILs a bundled ext-jar under the module root whose sampled classes have a class-file major above 52 (up to 20 per jar; `META-INF/versions/` entries are skipped). `report-module.sh` runs it once per module and relays its FAIL rows; `verify-module.sh` does not run it.

[ev: corpus B1124] — **Kit coverage: build-verify.md verify gate (every class at bytecode major 52)**

### D4 · `LocalSigningProfile` auto-generates a dev cert on missing alias → silent station load failure
**Symptom:** `gradlew build` succeeds and the jar is signed, but the station rejects the module at
load time with a `ValidationException` (BLD1 trust failure).  No build error.
**Root cause:** under the default `LocalSigningProfile` a missing or renamed signing alias triggers
`generateCert()` which auto-creates a self-signed dev cert — the build SUCCEEDS with a
signed-but-untrusted jar.  Under `RestrictedSigningProfile` (CI/release) the same condition throws
`IllegalArgumentException` and FAILS the build.  A missing profile FILE fails with
`ProfileNotFoundException` regardless of profile type.
**Fix:** before a release build, verify `niagara.signing.profileType` in
`~/.tridium/security/niagara.signing.xml` and confirm the intended alias exists in the keystore.
Treat "build signed OK but station rejects" as the tell-tale of a dev-profile auto-generated cert.
[ev: corpus B1135] — `[ev: retro module-hardening-reqexec-closed-deltas Δ3]` —
**Kit coverage: types/distribution.md §5 signing-profile build-triage (FOLDED)**

### D5 · WSL: running `gradlew` directly (not via `build.sh`) can auto-detect a Windows JDK and die with `URISyntaxException` `[ev: retro wb-mapping-ord-npe-and-wsl-windows-jdk Δ2]`

**Symptom:** a direct `./gradlew :Module-wb:jar` on WSL (bypassing the kit `build.sh`) fails in a
couple of seconds with:
```
java.net.URISyntaxException: Illegal character in opaque part at index 2: C:\Program Files\Zulu\zulu-8
```

**Root cause:** Gradle's Java-toolchain auto-detection finds a **Windows** JDK 8 install (visible
from WSL under `/mnt/c/...`); its backslash/colon Windows path is not a legal toolchain URI on
Linux. `build.sh` never hits this because it always passes
`-Porg.gradle.java.installations.paths=$J8` explicitly (a Linux JDK 8 path); a developer running
`gradlew` by hand skips that pin.

**Fix:** pass the toolchain pin yourself, or just use `build.sh`:
```
-Porg.gradle.java.installations.paths=/usr/lib/jvm/java-8-openjdk-amd64 \
-Porg.gradle.java.installations.auto-detect=false
```
See `types/structure.md §L10` for the full JDK-pinning rule this symptom points back to — this
entry only adds the recognizable WSL symptom string; the pinning fix itself was already documented
there.

[ev: gradle URISyntaxException 2026-09-21; structure.md §L10] — **Kit coverage: this entry
(FOLDED); fix already in types/structure.md §L10**

### D6 · Initialize the singleton before loading its type

**Symptom:** pure tests, build, verify and report passed, but a 4.14 lab station refused the type:
`INSTANCE field is null; insure getType() comes last` (2026-11-23). [ev: issue #847]

**Fix:** declare `INSTANCE` before `TYPE = Sys.loadType(...)`. A `BSingleton` must provide a static final
`INSTANCE`. That is the documented field requirement, not a general ordering rule for every `@NiagaraType`.
[CERT-doc] `niagara-help/versions/4.15.6.20/bajadoc-clean/javax/baja/sys/BSingleton.txt:9-12`
The 4.15.6.20 singleton introspector reads `INSTANCE` and rejects a null value on a concrete class.
[CERT] `com/tridium/sys/schema/SingletonIntrospector.java:12-13`, `com/tridium/sys/schema/Introspector.java:102-114`.

**Kit check:** `lint-instance-type-order` FAILs on `INSTANCE` after `TYPE` in a class with `@NiagaraType` or a
`TYPE = Sys.loadType(...)` field. It checks source order. A class without `@NiagaraSingleton` whose superclass chain,
followed through the scanned files, ends without `BSingleton` is left alone. It ignores comments and string literals
and does not flag a missing `INSTANCE` or one declared before `TYPE`. [ev: go/internal/lint/rules/instancetypeorder]

---

## E — Client / HMI compatibility

### E1 · EC-Net 4.3/Hx browser: a fixed-value `set` button on a NumericWritable fails silently
**Symptom:** a Px button that invokes `set` with a fixed `actionArg` on a `NumericWritable` in the EC-Net 4.3/Hx browser HMI
silently has no effect; the output value does not change and no error is reported.
**Root cause:** Hx passes the `actionArg` as a raw `BString`; it is not decoded to the `BDouble`
that `BNumericWritable.set` takes, so the invoke fails silently (Workbench decodes it).
**Fix:** model the control as a `BooleanWritable` HOA with states `active` / `inactive` /
`auto` (empty Override); drive the point through the `/set` dialog and use
"Paste Special → Keep all links" when wiring.  Do not rely on a direct `set(value)` call
from EC-Net 4.3/Hx.
[ev: corpus B853] — **Kit coverage: none**

---

## F — Security

### F1 · Destructive HTTP GET endpoints → CSRF / accidental data loss
**Symptom:** a configuration or dataset can be wiped by loading a URL (e.g., via a stray
browser pre-fetch, an `<img src="…/reset">` tag, or a link click) because a state-changing
operation is exposed over HTTP GET with no CSRF protection.
**Root cause:** state-changing operations (delete, reset, overwrite) exposed as GET endpoints
carry no CSRF protection; any same-origin `<img>`, link, or redirect can trigger them without
user intent.
**Fix:** require HTTP POST + a CSRF token for every endpoint that mutates state.  Audit all
`GET` routes in web-facing module servlets and move destructive actions to POST handlers.
[ev: corpus B143, B145] — **Kit coverage: none (security audit = PENDING)**

### F2 · A `static` `-ux` session/token store evicted only lazily survives a servlet re-mount → session-fixation shape `[ev: retro live-diagnosis-hardening-deltas Δ6]`

**Symptom:** no crash and, by itself, negligible heap growth (a session that never logs out is a
small stranded entry, not the dominant leak class). The real risk surfaces on a servlet
re-mount/redeploy cycle: a reused container session id (e.g. `JSESSIONID`) can inherit an
already-authenticated WRITE session from before the remount.

**Root cause:** a `-ux` session store implemented as a `static ConcurrentHashMap<sessionId,Entry>`
inserts on login, removes on an explicit logout call, and evicts expired entries ONLY lazily —
when the same id happens to be queried again. Being `static`, the map's lifecycle is the
CLASSLOADER's, not the servlet instance's: it survives a servlet re-mount, so a stale or reused
container session id can still resolve to a live, authenticated entry after the remount — a
session-fixation shape, not primarily a memory leak.

**Fix:** sweep expired entries ON INSERT (not lazy-only) or run a scheduled/size-bounded
eviction; question whether the map needs to be `static` at all (instance scope tied to the
servlet's own lifecycle closes the re-mount window); bind authentication to
user-identity+issue-time rather than the bare container session id; audit the write path. A
correctly INSTANCE-scoped store with the same put/remove shape (e.g. `ConfigSession`, R14) does
not have the re-mount survival problem — `static` is the load-bearing distinction.

**Lint check:** `lint-session-store-lazy-evict.sh` WARN — a `static Map<...>` field with a
`.put(` call whose enclosing method has no same-method `.remove(` (sweep-on-insert) and no
`Clock.schedule`-driven purge anywhere in the file.
[ev: corpus B1160; <client-path>/site-b/DashboardConfigSession.java:31-126] — **Kit coverage:
lint-session-store-lazy-evict.sh (FOLDED)**

---

## G — Boot and deployment recovery

### G1 · Station stuck at boot due to bad/wrong-version module → Platform Software Manager recovery
**Symptom:** station will not boot after a module deploy; log shows `App Failed` or a
`MissingClass` / `ValidationException` for the deployed module; the station cannot be started
from Workbench.
**Root cause:** the deployed module is incompatible — wrong version, unsigned/untrusted (BLD1/BLD7),
or a bad manifest (BLD5).  The station cannot load the module at boot; it halts.
**Fix:** recover at the PLATFORM level while the station is DOWN (platform daemon must be running):

1. Connect to the **Platform node** in Workbench (NOT the station node).
2. Open **Platform > Software Manager**.
3. Identify the offending module by status: "Bad Target" (bad manifest or unusable) or "Out of Date".
4. Choose a remediation action — Downgrade, Uninstall, Import+Re-Install, or
   **Rebuild Module Signatures** (repairs the trust failure; station must be not-running).
   **Downgrade caveat:** it works only when the known-good lower version is still in the local
   software database — with one jar file name for every version it usually is not (copying the
   new jar overwrites it). For a module that boots but misbehaves, the kit default is ROLL-FORWARD
   to a pre-built revert build under a higher version (`BUILD-LOOP.md` §4.c / §6,
   `types/distribution.md` §10), not a downgrade. `[ev: retro roll-forward-recovery Δ1]`
5. Click **Commit**; restart the station.

**Critical gotcha:** NEVER use the File Transfer Client to deploy or replace module JARs —
it copies raw bytes without applying runtime profiles or signing chains, producing the same
BLD1 trust failure on next boot even with a correct JAR.
[ev: corpus B1139] — `[ev: retro module-hardening-reqexec-closed-deltas Δ7]` —
**Kit coverage: types/distribution.md §10 (FOLDED)**

### G2 · wb-profile component in an rt-station .bog → silently dropped or load failure `[ev: retro module-hardening-failure-modes-deltas Δ7]`

**Symptom:** a component that works in Workbench is missing from the station tree after a cross-target deploy or restore; no error is shown to the operator; the station appears healthy.

**Root cause:** a component whose type belongs to a `wb`-profile (or `ux`/`se`-only) module is loaded by an `rt`-station's BOG decoder. The `rt` station does not have the `wb` module installed. The decoder either (a) SILENTLY DROPS the element (logs at FINE — not visible in default log level) or (b) fails the ENTIRE station load with `failFast` enabled. `BOnMissingType` does NOT stub wb-profile components — they are simply absent.

**Fix:** keep all components that must exist on an rt station in `rt`-profile modules. Before a cross-target deploy (rt station ← wb-authored bog), verify that every component type in the bog is present on the target station. Use `bog-nav types` to enumerate component types in the bog and cross-check against the target station's installed modules.

**Lint candidate:** `cross-target-profile-component` — flag a component in a `.bog` destined for an rt station whose module declares a non-`rt` runtimeProfile.

---

## H — Driver / import-learn

### H1 · Import-learn precision-facet mismatch → silent history value skew [ev: retro wb-vendor-ux-wave3-vendor-drivers-deltas Δ14]
**Symptom:** imported history records display values with a different number of decimal places than the live proxy point; no error is logged; the mismatch is visible only by comparing the history view with the point's live value.
**Root cause:** the history import hardcodes `facet precision=N` (e.g. `precision=4` for M-Bus meter values) independently of the proxy point's `-exponent` facet (e.g. `-exponent=2`). When the two diverge, the history renders at a different precision than the live value — a silent skew. The M-Bus `mbus` driver (corpus B1100) is the observed instance: `precision=4` history vs. proxy `-exponent` mismatch.
**Fix:** in a `BHistoryImport` subclass or the `BHistoryDeviceExt` learn path, derive the history precision from the same source as the proxy ext's exponent facet:
```java
// Derive history precision from the proxy ext's exponent facet — keeps them in sync
BNumericPoint proxy = (BNumericPoint) getParent();
int exponent = proxy.getFacets().getInt(BFacets.UNITS_EXPONENT, 0);
int precision = (exponent < 0) ? -exponent : 0;  // exponent=-2 → precision=2
BFacets histFacets = BFacets.make(BFacets.PRECISION, BInteger.make(precision));
histImport.setFacets(histFacets);
```
**Proposed lint check** (not yet in `toolbelt/`):
- `precision-facet-learn-mismatch` — flag a `BHistoryImport` subclass that hardcodes `BFacets.PRECISION` to a literal integer without reading the parent proxy ext's `UNITS_EXPONENT` facet.
[ev: corpus B1100] — **Kit coverage: none (lint candidate; actionable for mbus/field-bus drivers)**

### H2 · `BHttpClientService.enableNonDriverClients=false` blocks non-driver outbound HTTP `[ev: retro wb-vendor-ux-rt-wb-pattern-deltas Δ18]`

**Symptom:** a module's `HttpClientBuilder` client never sends: `sendSync()` returns `""`, no exception, and the client's health shows a fault "Non driver clients are disabled in the HttpClientService". (An earlier version of this entry said a `ServiceException` is thrown; no such exception exists in httpClient-rt — the refusal is caught and written to health, vineflower httpClient-rt 4.14.0.162 `BHttpClientService.java:231-252`; javap 4.15.6.20 agrees.) `[ev: retro devguide415-r3-drivers-integration Δ4]`
**Root cause:** `httpClient-rt BHttpClientService.enableNonDriverClients` defaults to `false`, and every builder client is a non-driver client (`BHttpClient.isDriverBasedClient()` is final false), whichever module creates it.
**Fix:** in the commissioning runbook, set `enableNonDriverClients=true` on the station's `HttpClientService`, mount the client with `mountAtOrd`, and read the client's health. Alternatively, use `HttpURLConnection` or okhttp from `bin/ext` (`nre(...)`) directly — these bypass the gate entirely because they are plain JVM calls, not routed through `BHttpClientService`. Ladder: `types/cloud-connector.md` § 7.
**Key gotcha:** raw `HttpURLConnection` / OkHttp are NOT gated. Our Apillm importer uses `HttpURLConnection` exactly for this reason. Document the choice in the module README so integrators know whether the station-side gate applies.
**See also:** `types/security.md §10` for the full outbound-vs-inbound security axis separation (PD-23). `types/cloud-connector.md §7` for the full gotcha with a commissioning note template.
[ev: corpus B1069] — **Kit coverage: commissioning-note rule in `types/cloud-connector.md §7`**

### H3 · A `-wb` manager mapping `point.getSlotPathOrd()` into a `BOrd` `set()` can NPE on a null ORD `[ev: retro wb-mapping-ord-npe-and-wsl-windows-jdk Δ1]`

**Symptom:** a `-wb` manager wizard (e.g. an importer's "Add Mapping" dialog) creates a writable
point, adds it to the target folder, then reads `point.getSlotPathOrd()` to build a mapping's
target-ORD property. A `NullPointerException` is thrown from inside `BComplex.set`, not from the
manager's own code — no validation error, no fault.

**Root cause:** `BComponent.getSlotPathOrd()` returns `null` when `getSlotPath()==null`, i.e. the
component is not yet mounted/resolvable at that instant (a freshly-created point in a manager/view
context is not guaranteed to be resolvable right after `parent.add(slotName, point)`). Passing that
null straight into a `BOrd`-typed property setter (e.g. `BApillmImportMap.setTargetOrd(BOrd)`)
reaches `BComplex.set`, which dereferences `value.getSlotMap()` and NPEs when `value==null`.

**Fix:**
1. Never pass a possibly-null ORD to `set()` — guard with `if (ord == null || ord.isNull()) { … }`.
2. When `getSlotPathOrd()` is null, build the ORD from the resolved parent-folder ORD plus the new
   slot name (`BOrd.make(folder.getSlotPathOrd() + "/" + slotName)`, with a `folderOrd` fallback if
   the folder itself is unresolved).
3. Mount the mapping component (`parent.add(name, mapping)`) BEFORE setting a `BOrd` property that
   carries a `targetType` facet.

**Two different checks:** `BOrd.NULL` is an ORD object encoded as `"null"`.
[CERT-doc] `niagara-help/versions/4.15.6.20/bajadoc-clean/javax/baja/naming/BOrd.txt:33-34`
Check `ord == null` first. Calling `ord.isNull()` requires a Java object and checks its identity against the sentinel.
[CERT] `javax/baja/naming/BOrd.java:871-873,967-969` (docSource).

**Lint:** `toolbelt/lint-set-null-ord.sh` (advisory WARN, run by `report-module.sh`) flags, within one method, a
`getSlotPathOrd()` call passed straight as a `set…(…)` argument (SNO1) and a local assigned from `getSlotPathOrd()`
that reaches a `set…(…)` argument with no `== null` / `!= null` / `.isNull()` / `requireNonNull` check in between
(SNO2). It does not overlap `lint-null-context-write` (§1.1 of `types/security.md`): that lint targets a null
*Context*, this one a null *value*. Tridium's own importers pass `getSlotPathOrd()` straight to setters where the
component is already mounted, so a row is a question ("can this component be unmounted here?"), never a FAIL.
SNO2 recognizes `ord.isNull()` by itself as a guard. A clean report does not prove that `ord` was safe to call.
[ev: go/internal/lint/rules/setnullord/setnullord.go] The `BOrdFE` chooser fallback is a separate issue
(`types/wb-widgets.md` § Field editors, PD-FE1).
Vineflower: [ev: code javax/baja/sys/BComponent.java:321-324] [ev: code javax/baja/sys/BComplex.java:386-390]
[ev: retro wb-mapping-ord-npe-and-wsl-windows-jdk Δ1]

The Apillm-wb fix of 2026-09-21 (`BApillmImporterManager`) is recorded in that retro.
[ev: code BComplex.java:850-851; code BComponent.java:630-635; retro wb-mapping-ord-npe-and-wsl-windows-jdk Δ1] —
**Kit coverage: this entry (FOLDED); lint LANDED (`toolbelt/lint-set-null-ord.sh`)**

### H4 · A Modbus point reads `{ok}` with zero or an absurd value `[ev: retro devguide415-r2-drivers-protocols Δ6]`

**Symptom:** a Float, Long, Double or Long 64-bit Modbus proxy reads `{ok}` but shows 0, a huge number or a
sign flip; the device's own display shows a sane value.
**Root cause:** the registers carry no type: the driver assembles them with the byte order set on the network or
the device (default `Order3210`), so a device that uses another order decodes as garbage and the read still
succeeds `[INFER]` (guide 4.15.6.20 `Modbus/modbusAsync-ModbusAsyncNetwork.txt:25-28` "the byte-order used to assemble or receive floating-point"). An off-by-one address
(zero-based wire addresses, `Modbus/ModbusRegisters-5E427D5B.txt:33` "Data addressing (at least in decimal and hex") gives the same picture.
**Fix:** at commissioning, compare one known value per data type with the device display; set the byte order on
the device when devices differ. `types/driver-authoring.md` § 11.3. `[ev: corpus B1327 row 10]` —
**Kit coverage: this entry (FOLDED); no lint (field-only check)**

### H5 · An exported enum never appears on BACnet, with no error `[ev: retro devguide415-r2-drivers-protocols Δ5]`

**Symptom:** a BACnet export descriptor for an `EnumPoint`/`EnumWritable` is configured, but peers never see the
Multi-State object.
**Root cause:** the range must start at ordinal 1 and be contiguous; otherwise "the object does not export to
BACnet" (guide 4.15.6.20 `Bacnet/TypesOfObjectsToExportBACnet-540D731F.txt:17` "Multi State Input"). Our 0-based `BFrozenEnum`
ranges (`auto/hand/off` = 0/1/2) hit this.
**Fix:** export an enum through a point whose range is 1..n (or a numeric point); `types/driver-authoring.md`
§ 11.1. `[ev: corpus B1327 row 6]` — **Kit coverage: this entry (FOLDED); owed Go lint G86
`bacnet-export-enum-range`**

---

## I — Runtime & persistence discipline

### I1 · A hot `changed()` re-runs a heavy control method at INPUT RATE and writes a persisted slot every call `[ev: retro live-diagnosis-hardening-deltas Δ2]`

**Symptom:** a station restarts every 2–3 days from tenured-gen heap exhaustion (engine
watchdog `terminate`). Nothing in the module looks wrong structurally — no growing collection,
no subscriber leak, no uncancelled timer ticket. The class is otherwise disciplined.

**Root cause:** a `changed(Property p, Context cx)` override re-runs the full control cycle
(`execute()`) on ANY of a large fan-in of linked inputs (~30 `p == <prop>` branches), with no
rate guard. Under a churning field bus (a flapping IO-34 relay drove ~18 msg/s), `execute()` ran
25–90x over its intended tick rate on the single engine thread — a callback-RATE hazard, distinct
from the timer-ticket-lifecycle shape `lint-timers.sh` already covers and the subscriber-retention
shape `lint-subscribe-without-unsubscribe.sh` already covers. Each over-execution also wrote
non-transient slots (see I2), compounding the cost.

**Fix:** add a leading-edge time debounce on the callback path (`Clock.millis()` delta gate),
with an explicit bypass for any input that must act immediately (e.g. a `faultReset` toggle).
Keep integrating elapsed time (`ctl.step(Clock.millis(), …)`); limit call frequency, not the elapsed interval.
A graph save omits transient properties.
`[CERT-doc]` `niagara-help/versions/4.15.6.20/bajadoc-clean/javax/baja/sys/Flags.txt:10-12`
**Kit check:** `lint-changed-hot-write.sh` WARNs when `changed()` has at least six `p ==` or `p.equals(` branches,
calls `execute()`,
has no `Clock.millis()` or `Clock.schedule` guard and writes a non-transient property directly or via `execute()`.
The branch count is a lint threshold, not a framework limit. See the callback at lines 1850-1871 and the hours writes
at 2019-2021 in the historical example quoted in B1158. [ev: corpus B1158 §1158.2]
**Kit coverage:
lint-changed-hot-write.sh (FOLDED)**

### I2 · A correctly non-transient accumulator is WRITTEN every cycle instead of on a checkpoint tick `[ev: retro live-diagnosis-hardening-deltas Δ4]`

**Symptom:** the persistence half of I1's flood — the station config is marked dirty and every
link off the accumulator slot fires on EVERY control cycle, not just when the value actually
needs to survive a restart.

**Root cause:** a run-hours (or similar) accumulator is correctly declared non-transient — it
MUST survive a restart for fair lead/lag rotation or similar sequencing — but the code WRITES
the persisted slot every cycle instead of only on a periodic checkpoint. The read side is often
already correct (a `seedHours()`-style guard that seeds ONCE on start), which makes the write-side
cadence bug easy to miss in review.

**Fix:** integrate the accumulator in memory (a plain in-memory field or a pure-model struct);
checkpoint the non-transient slot on a periodic tick (not every `changed()`/`execute()` call) AND
in `stopped()` (so a clean shutdown does not lose partial accumulation); seed the in-memory value
once on start from the persisted slot.

**Kit check:** `lint-persist-hot-write.sh` WARNs on a non-transient setter in `changed()` or a one-hop callee
(zero-arg, or private with parameters) without a cadence guard (`Clock.millis()` or counter test) before it on the
same line or in the five lines above
in that method. Unlike `lint-changed-hot-write.sh` (I1), this checks each call site, not the callback's fan-in.
`NON_CRITICAL` alone does not exempt this path. It does exempt the separate timer check in `types/logic.md`.
See the historical example at lines 326, 1403 and 2019 quoted in B1159. [ev: corpus B1159 §1159.1]
**Kit coverage:
lint-persist-hot-write.sh (FOLDED)**

### I3 · A machine- or session-specific default path ships in source `[ev: retro modular-line-efficient-quality Δ5]`

**Symptom:** a tool or module works on the machine that built it and fails elsewhere: a file is not found at a
developer-home, scratchpad or `/tmp` path, or a value is read from another station's install directory, often long
after the session that created the path has ended.

**Root cause:** a convenience default (a password file, an export directory, a station home) was written as a
literal default value; nothing creates that path on another machine, and a slot default persists into every station
that instantiates the type.

**Fix/avoidance:** remove the literal; take the value from a slot, a station-relative ORD, an environment variable,
or the module's site table (`METHODOLOGY.md` § Domain correctness), and fail with a clear message when it is unset.
Review check: search the diff for `/home/`, `/tmp/`, `C:\Users\`, scratchpad and station-name literals in default
values. METHODOLOGY K8 and K16 state the same rule for kit checks and fixtures.

Evidence: quality round 8, obix-nav kept a stale scratchpad path as its password-file default. — **Kit coverage: this
entry + `METHODOLOGY.md` § rt (FOLDED); advisory lint `toolbelt/lint-machine-default-path.sh` (G43: Java, rc JavaScript and .properties defaults)**

## J — Control contracts & requirements signals

### J1 · A field wire-sheet workaround bypassing a module's rule is a requirements signal, not a support ticket to close `[ev: retro panccadia-defrost-sequencing-hmi-reload-deltas Δ4]`

**Symptom:** an integrator or operator builds kitControl `Equal`/`Not`/`And`/`Or` blocks on the
wire sheet to defeat a module's own precedence rule from OUTSIDE the module — e.g. forcing an
evaporator fan OFF during an air defrost when `BEvaporatorUnit`'s comment states "their HOA
never overrides defrost" and the code has no `enabled`/disable slot for that path.

**Root cause:** the module's HOA/automatic-mode precedence contract does not cover a case the
field actually needs. Nothing in the module surfaces this as a gap — the wire-sheet bypass
"works" well enough that it can sit unnoticed for a long time, and the module's own doc looks
internally consistent (defrost overriding HOA is deliberate, documented behavior — see
`types/logic-authoring.md` "Defrost has priority over HOA").

**Why this matters:** a wire-sheet bypass is fragile (it depends on the integrator remembering
the exact block wiring on every future site), invisible to code review, and — per the
`Relay-OR trap` already documented in `types/logic-authoring.md` — easy to get subtly wrong
(feeding a multi-state value into a boolean `Or` converts "not zero" to "true", forcing every
non-default state ON instead of isolating the one state that should be).

**Fix:** treat the wire-sheet workaround as a design review trigger, not noise to route around.
Add the missing case to the module's HOA precedence contract (see `types/logic.md` "RT control
logic" § HOA precedence contract) — either a code derivation/rejection at the source, or an
explicit new slot (e.g. a per-unit `defrostEnable`) — and retire the wire-sheet bypass once the
module itself supports the case.

**Lint candidate:** none proposed — this is a design-review discipline, not a statically
detectable code shape (the bypass lives on the wire sheet / in the bog, not in module source).

---

## K — Lexicon & i18n

### K1 · A label shows its key, raw camelCase or English, and nobody knows which lexicon key backs it `[ev: retro devguide415-lexicons-ux-i18n Δ4]`

**Symptom:** a Workbench or browser label is untranslated, shows `toFriendly` text, or equals a dotted key, and
reading `module.lexicon` does not tell which module and key the framework asked for.

**Root cause:** the key is absent from the language file and the root `module.lexicon`, so `getText` returned the
key and a display name fell back to `toFriendly` (`types/lexicon.md` § 1); or the key exists in another module or
form than the one the framework reads (`types/structure.md` § Lexicon key catalogue).

**Fix/avoidance:** on a development Workbench, open Sys Home › `defaults/system.properties`, add
`niagara.lexicon.diagnostics=true` and `niagara.lexicon.diagnostics.prefix=lexiconModule.lexiconLang.lexiconKey=`,
and restart Workbench: every lexicon value is prefixed with its module, language and key; a label without the prefix
did not come from a lexicon. `.suffix`, `.addMissing` and `.onlyMissing` (Java lexicon only) also exist. Remove the
lines afterwards; every `Lexicon.make` returns the diagnostic lexicon while the flag is set.

Evidence: guide `Lexicon/AddingDiagnosticLexiconFeature-56CED5AA.txt:10-38` "To enable the Diagnostic Lexicon feature, you need"; [CERT]
`organized/baja/baja/decompiled/com/tridium/util/DiagnosticLexicon.java:30-34,138-140`,
`organized/docSource/docSource-doc/extracted/baja/javax/baja/util/Lexicon.java:69-76`; corpus B1305 §1305.1 row 13,
B1251 §1251.9. — **Kit coverage: this entry; `types/diagnostics.md` § 3**
