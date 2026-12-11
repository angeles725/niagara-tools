<!-- review-status: pending -->
<!-- module: WymxPlanta3 -->
<!-- deltas: 10 -->
# 2026-12-10 · WymxPlanta3 · wymx-planta3-module

**Session**: Packaged a client 3D dashboard as WymxPlanta3 (4.15, -rt/-ux/-doc), using the scaffold, five gentle-ai-worker tasks and one read-only design shard. Not deployed.
**Delta count**: 10

## What happened
The client wanted the prototype 3D dashboard (a client plant: 10 transmitters, 5 gateways) as a signed Niagara 4.15 module with live station data. It also needed the client login inside the module, real alarms with acknowledgement, histories and station-stored limits.

The module was scaffolded with `scaffold-module.sh --type dashboard --with-doc`. It was then built up in six tasks:
- T1: baseline build.
- T2: viewer packaged into -ux.
- T5: login template.
- T3a: rt sensors and transmitters with stock out-of-range alarms and interval histories.
- T3b: ux JSON API.
- T4: viewer wired to that API.

Every task built signed with `build.sh` (verify ALL PASS, report 0 FAIL). Four kit gaps cost time or left a hole.

Follow-up the same day (commits efc5909, 1a7ef1b, fc7ed69, e015411): URL renamed to /<client-path>/, DXM700 65535
loss detection (off), a 16-page integration manual, then the first station test on the user's 4.15.6.20 station
(Prueba_4_15). That test found three more gaps: the dashboard answered 404 until the servlet was dropped by hand
(the scaffold's service does not add it), the alarm classes had to be created by hand, and every frozen child of
the service sat on Workbench's diagonal (no wsAnnotation; lint-ws-placement PASS clean). An `autoSetup` slot fixed
all three in the module; its first servlet count used `Sys.getServices` and added a duplicate servlet. After the fix
the user confirmed the dashboard, alarm classes and wire sheet on the station.

## Evidence
- Final build log `/tmp/wymx-build-t6.log`:
  - the build line names only `:WymxPlanta3-rt:… :WymxPlanta3-ux:jar`;
  - `WymxPlanta3-doc SKIP verify-module no built jar`;
  - 31 `-doc` lints report `env fault (exit 3) … no files to scan (K20)`, so report-module ends `INCOMPLETE (environment)` on an otherwise clean module.

  `[ev: /tmp/wymx-build-t6.log]`
- T3b worker report: `run-pure-test.sh WymxPlanta3-ux <class>` cannot compile ux model tests that import rt `model/*` classes. The wrapper's `-sourcepath` holds only the ux `src`, so the worker ran them through `go/bin/run-pure-test` with a hand-extended classpath. `[ev: 9df4712]`
- T2 worker report: the kit eslint parses ES2020, so the vendored-era prototype's top-level `await` and `||=` were parse FAILs. Both were rewritten (`boot()` wrapper; `a || (a = …)`). `[ev: e329bef]`
- T2 worker report: `lint-servlet` printed "no BWebServlet" for `BWymxPlanta3Servlet`, which is declared with `extends` on its own line, so the servlet rules were skipped silently. `[ev: e329bef]`
- Station test 2026-12-10 (user, Prueba_4_15): `/<client-path>/` 404 with only WymxPlanta3Service in Services; worked after dragging WymxPlanta3Servlet from the palette. The dashboard showed «Puesta en marcha pendiente: faltan clases de alarma». Wire sheet of the service: 10 transmitters stacked diagonally. `[ev: user screenshots 2026-12-10; /tmp/wymx-build-t7b.log lint-ws-placement PASS clean]`
- autoSetup v1 counted servlets with `Sys.getServices(type)`: a servlet the user had placed inside WymxPlanta3Service was not counted, a second was added under Services; after the first was deleted the path stayed 404 until a station restart. Fixed by a component-tree walk. `[ev: fc7ed69 → e015411]`
- Build t8: `lint-duplicate-helper` WARN, `alarmService()` in rt AutoSetupActivator and ux StationAccess (ux could call a public rt helper). `[ev: /tmp/wymx-build-t8.log]`
- `new-retro.sh` refused (exit 3) until a `build-state.v1` envelope for the module was hand-added to `BUILD-STATE.src.md`. Nothing in the scaffold or build path creates it. Not a delta: this is the documented hand-kept part.

- 2026-12-11 device-model rework (client commit 1252178): the generic particle-counter model was redrawn from the vendor manual figures. Checking it took a hand-rolled harness (`python3 -I -m http.server` over a symlink to the ux `src/rc`, a `preview.html?v=<device>` page that builds one device, Chrome headless with swiftshader) because `toolbelt/preview-shot.sh --serve` shoots a whole dashboard page and the dashboard type names no way to render one device model alone. `[ev: client 1252178; /tmp/apx-prev/preview.html]`
- Same session: the first model was a generic unit whose name ("R3p") did not match the installed variant ("R03p"); the user caught it against the manual figure. No source or variant was recorded for the model. `[ev: client 1252178]`

## Proposed kit deltas (propose-never-apply)
<!-- every kit/mcp-n4 delta becomes a GitHub issue: toolbelt/retro-issues.sh --apply --write-back <this retro> appends its #N to the row (CONTRIBUTING.md § 6.3) -->
| Δ | Delta | Target file / § | Token |
|---|---|---|---|
| Δ1 | APPLIED 2026-12-11 (Fixes #1400; branch fold/wymx-planta3-deltas: `build.sh` auto-detects the `-doc` part last and builds `:<MOD>-doc:clean :<MOD>-doc:jar` (no slotomatic: it registers no type), `go/internal/buildmodule` TestProfileSelection and TestDocPartTasks; `report-module` runs only verify-module and the lexicon lints on a `-doc` artifact and prints one SKIP `source-lints` row, `go/internal/reportmodule` TestDocPartIsNoEnvFault reproduces the evidence (INCOMPLETE (environment)) before the change. Not run against a real gradle build). Build the -doc part's jar when it exists, and skip (do not env-fault) the Java/rc lints for a doc-only part, so a `--with-doc` scaffold can reach a non-INCOMPLETE report #1400 | `toolbelt/build.sh` § build step; `toolbelt/report-module.sh` § per-part lints | `[ev: /tmp/wymx-build-t6.log]` |
| Δ2 | APPLIED 2026-12-11 (Fixes #1401; branch fold/wymx-planta3-deltas: `run-pure-test` adds the sibling `<Mod>-rt/src` to `-sourcepath` for a `-ux` or `-wb` part dir, one test and `--all`; `go/internal/puretest` TestUxTestSeesTheSiblingRtSources, RED before the change, also pins the `-rt` part and a `-ux` with no sibling unchanged. The automatic option was chosen over a `--with-part rt` flag). Add the sibling `-rt/src` to `-sourcepath` when running a `-ux` test (or take a `--with-part rt` flag), so ux pure tests that use rt pure classes run through the wrapper #1401 | `toolbelt/run-pure-test.sh` (go/internal/puretest) § USAGE | `[ev: 9df4712]` |
| Δ3 | APPLIED 2026-12-11 (Fixes #1402; branch fold/wymx-planta3-deltas: `lint-servlet` and `lint-servlet-write-guards` read the class header as one text, tests `go/internal/lint/rules/servlet` TestTruth "Δ3 …" and `servletwriteguard` golden truth-no-csrf-2; a clean servlet is now PASS in report-module, `reportmodule` TestServletMemberTellsCleanFromNone. The retro's own-line `extends` already matched; the SKIP came from "no row = no servlet"). Detect `extends BWebServlet` across a line break (multi-line class header) instead of reporting "no BWebServlet" #1402 | `toolbelt/lint-servlet.sh` § class detection | `[ev: e329bef]` |
| Δ4 | APPLIED 2026-12-11 (Fixes #1403; branch fold/wymx-planta3-deltas: the smaller option, the ES2020 floor documented. `types/dashboard.md` § HMI kiosk gains the adaptation bullet with the rewrites for `\|\|=`, `??=`, `&&=`, top-level await, class fields, `#private`, `.at()`, `.replaceAll()` and `structuredClone`. The eslint parser stays at ES2020: the kit floor is the Chromium 83 panel engine (`types/dashboard.md` browser feature floor, `types/frontend-standard.md` § 11), which has none of them, so the retro's Chrome >= 89 premise holds for no `hmi` panel). Raise the eslint parser to ES2022 for -ux rc (Chrome ≥ 89 import-map floor already allows `\|\|=` and top-level await in modules), or document the ES2020 floor in the dashboard type so prototypes are adapted up front #1403 | `types/dashboard.md` § frontend / `toolbelt` eslint config | `[ev: e329bef]` |
| Δ5 | APPLIED 2026-12-11 (Fixes #1404; branch fold/wymx-planta3-deltas: `types/logic-authoring.md` §Wire-sheet placement gains the frozen-children rule and its placement code; `lint-ws-placement` gains WSP2, `go/internal/lint/rules/wsplacement` golden wsp2-frozen-1, RED before the rule. Declared limits: only a type extending BComponent, BAbstractService or BFolder is read, because the driver scaffold's own types (BNNetwork, BNDevice, ...) would WARN and `tests/scaffold-module-report.bats` TC-REP1 needs the scaffolds warn-free; a B-named enum or struct property is not told from a component). Extend §Wire-sheet placement and `lint-ws-placement` to frozen component properties: a `@NiagaraProperty` of a BComponent type (a service holding fixed children, e.g. 10 transmitters with 5 sensors each) gets no `wsAnnotation` either, so Workbench stacks it on the diagonal; the lint only matches `add(name, new B…)` and reported PASS clean. Doctrine: place frozen children at `started()`/`stationStarted()` (add-if-absent, READONLY, slot order) as WymxPlanta3 AutoSetupActivator does; lint rule WSP2: a type with a BComponent-typed `@NiagaraProperty` and no `wsAnnotation`/`WsGrid` mention anywhere in the type WARNs #1404 | `types/logic-authoring.md` §Wire-sheet placement; `toolbelt/lint-ws-placement.sh` (go/internal/lint/rules/wsplacement) | `[ev: user station test 2026-12-10, build t7b lint-ws-placement PASS clean]` |
| Δ6 | Dashboard type: the scaffolded service gets an `autoSetup` slot (default true) that, at `stationStarted()`, adds what the dashboard needs and is missing, never changing what exists: the -ux servlet (type resolved by name, the rt part cannot import ux), the alarm classes the points name (routed alarm→routeAlarm to the ConsoleRecipient), and a WsGrid position for its frozen children; then saves the station. Template: WymxPlanta3 `AutoSetupActivator` + pure `model/AutoSetup` with tests. Without it a first install answers 404 and loses alarms to defaultAlarmClass #1405 | `types/dashboard.md` § Commissioning; `templates/` dashboard scaffold (`scaffold-module.sh --type dashboard`) | `[ev: fc7ed69, e015411, station test 2026-12-10]` |
| Δ7 | APPLIED 2026-12-11 (Fixes #1406; branch fold/wymx-planta3-deltas: `types/service.md` § 3 holds the rule, `types/logic-authoring.md` § `service:` lookup scheme and `types/dashboard.md` § Deploy on a JACE point to it). Text-only delta: no runnable behaviour, so no RED). Doctrine: to find instances of a service type (a BWebServlet is a BAbstractService) do not trust `Sys.getServices(type)`: an instance placed outside the service container is not registered and is not returned. Walk the component tree (or BQL) before adding one; a duplicate servlet takes the same mount and the survivor only mounts at the next start #1406 | `types/logic-authoring.md` § services; `types/dashboard.md` § servlet | `[ev: e015411]` |
| Δ8 | APPLIED 2026-12-11 (Fixes #1407; branch fold/wymx-planta3-deltas: `types/dashboard.md` § Deploy on a JACE, the commissioning-checklist bullet. The scaffold has no commissioning.md template, so the rule is written for the module checklist and manual that the bullet names). Text-only delta: no runnable behaviour, so no RED. Dashboard checklist / manual template: state where the servlet goes (`Services`, next to the module service, one instance) and that a servlet added, moved or deleted in a running station only (re)mounts its path at the next station start #1407 | `types/dashboard.md` § Commissioning; `templates/` commissioning.md of the dashboard scaffold | `[ev: user question 2026-12-10 «¿el servlet va dentro del servicio o en Services?»]` |
| Δ9 | Dashboard type § 3D device models: give a single-device render path for a reviewed model change, e.g. `preview-shot.sh --serve <rc> --path '/model.html?device=<id>'` against a scaffolded `model.html` that builds one device from `devices/index.js` on a neutral background, front and three-quarter view, so a model edit is checked without a station and without an ad-hoc HTTP server #1408 | `types/dashboard.md` § 3D models; scaffold `-ux/src/rc`; `toolbelt/preview-shot.sh` USAGE | `[ev: client 1252178]` |
| Δ10 | APPLIED 2026-12-11 (Fixes #1409; branch fold/wymx-planta3-deltas: `types/dashboard.md` new § 3D device models, the source, variant and approximate-dimension rules and the review check; the single-device render path of Δ9 will extend that section). Text-only delta: no runnable behaviour, so no RED. Dashboard type § 3D device models: each third-party device model records its source (manual, revision, figure numbers) and the exact model variant in a comment at its builder, and a model whose real dimensions the source does not give is marked approximate; the review checks the variant name against the installed unit before drawing #1409 | `types/dashboard.md` § 3D models; dashboard checklist | `[ev: client 1252178]` |

## Lessons
- A stock `BOutOfRangeAlgorithm.highLimit` is not OPERATOR-writable. Dashboard-editable limits belong in OPERATOR slots on the point, copied into the stock extension.
- For "no data", drive `out` to STALE (not NULL): the alarm extension then holds an open alarm instead of returning it to normal.
- A link's `enabled` flag only stops propagation, so the server must also check `hasEnabledLink()` before trusting `in`.
- When packaging a working tree that another session keeps editing, snapshot it with a manifest (sha256 + time + HEAD) before building, and ship only what the app actually loads.
- A module that needs station objects (servlet, alarm classes) should add them itself at station start; a written checklist step is the one that gets missed in the field.
- Frozen BComponent properties need a wire-sheet position just like code-added children; Workbench never assigns one.
- Workers cannot delete files. Plan the parent's `git rm` step into each handoff instead of leaving dead placeholders.

---
**Status**: PENDING — INDEX row generated from the header: `| 2026-12-10-wymx-planta3-module.md | WymxPlanta3 | 2026-12-10 | pending | 8 |`
