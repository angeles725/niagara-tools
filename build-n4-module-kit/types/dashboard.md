# Type: dashboard (facade + servlet + SPA) — MATURE

Proven end-to-end on ModuleB (2026-08). A browser dashboard for an HMI, served by the module itself. NOT PX — a `BWebServlet` + a static ES5 SPA. Exemplar to copy: my-module-ux; cleaner reference: ModuleB.

## rt — the facade (no logic)
- One `BComponent` per equip/entity (`BRoomPanel`-style): **link-in display slots** (`BStatusNumeric`, `SUMMARY`) the integrator links from control points; **writable config slots** (`SUMMARY|OPERATOR`). No control logic.
- A `BAbstractService` root (`getServiceTypes()`) holding the entity components as frozen children — the ORD the servlet walks. Must sit at a fixed path (e.g. `station:|slot:/Services/DashboardService`).
- **Any pure-String static helper annotated "for WSL unit testing" MUST have a corresponding JUnit test in the rt-test profile — the comment is the author's intent contract:** a static method in an rt class whose Javadoc or inline comment mentions "unit test" / "WSL" with no test in `srcTest` is a silent coverage gap. `ModuleB`'s `_trimAuditRing` carries the comment but has zero `@Test` coverage in `srcTest` (ODA4-G1). Proposed lint sweep: grep `static.*_trim|static.*_audit|// .*WSL unit test` in `src/` and cross-check for a corresponding `@Test` method name in `srcTest/`. `[ev: retro our-dashboard-audit-deltas Δ4]`

## Facade contract & commissioning links
- **Link direction is fixed by role:** display telemetry flows control→facade (the integrator links each control point into a `SUMMARY` display slot); operator config and commands (setpoint, differentials, HOA modes, defrost, startDelay) flow facade→control; names and alarm limits stay in the facade, unlinked. [ev: bitácora 5cuartos §6]
- **A facade that forwards or mirrors an operator write requests NO station save for it; the owner of the
  persisted slot does:** operator config flows facade→control over a link (rule above), so one write changes a
  persisted slot in two modules, and a save requested by each is two `config.bog` writes for one change (a
  dashboard module and its control module each debounced their own: five of seven operator changes saved twice,
  2 s apart). The control component owns the value, the one `ConfigSaveScheduler` and the one
  `Sys.getStation().save()` call site; the dashboard module ships no scheduler for a linked config slot, and its
  servlet write path calls no `save()`. One station save writes the whole station, the facade slot included. A
  facade slot with NO control owner (a dashboard-only setting persisted on the facade) is its own owner: it uses
  the same reference scheduler, whose ticket skips when a station save started after the change. Rule, reference
  class and test: `types/logic.md` § Restart & persistence. The `station-save` row of `verify-module.sh --src`
  names every class that requests a save. `[ev: retro double-station-save Δ1]`
- **For a display input, use `SUMMARY` without `READONLY`.** The standard property-to-property check rejects
  a `READONLY` target (`LinkCheck.java:143-149`). A mirror with no working link can keep showing its default
  (one dashboard showed 0 h instead of 81.7 h). This check is not a guarantee that every code path calls it;
  see `types/logic.md` on `checkLink()` and `linkTo()`. Reserve `READONLY` for values the component sets itself.
  Omit `OPERATOR` on display inputs. Enforce the server-side write policy separately: reject read-only,
  transient and non-operator targets in the servlet.

  **Persistence is a separate decision.** A graph save omits `TRANSIENT` properties. A transient property can
  be designed for link input. [CERT-doc] `niagara-help/versions/4.15.6.20/bajadoc-clean/javax/baja/sys/Flags.txt:9-13`
  Persist operator mode and HOA settings: if a transient source defaults to AUTO on restart, its link can
  overwrite the saved control value with AUTO.

  **Kit checks** (`toolbelt/lint-link-target-flags.sh`):
  - LTF1 flags a `READONLY` target identified by a property comment, a class Javadoc link marker or a source
    in Table 2 of `--wiring-map docs/wiring-map.md`. In the class comment, write `links into {@code status}`.
    A bare name is ambiguous and does not mark a property. The check reads past `@NiagaraType`.
    `[ev: retro r10-ltf1-marker-reset Δ2]` `[deferred: retro r10-ltf1-marker-reset Δ1]`
  - LTF2 flags `OPERATOR` properties marked `TRANSIENT` whose names start with `hoa` or end in `Mode`, `Hoa`
    or `HOA` followed by optional digits. These names are kit conventions, not framework restrictions.
    `[ev: go/internal/lint/rules/linktargetflags/linktargetflags.go:48,113-116]`
- **Entity/room count is data-driven:** the reader walks an array (`ROOMS[]`) and the servlet/dispatch/RBAC take an arbitrary ORD — so adding an entity is one `@NiagaraProperty(name="CuartoN", type="BRoomPanel")` (slotomatic regenerates the AUTO region + type hash) plus one reader-array entry; every entity exposes the full slot set for free. [ev: retro dashboardpan-5rooms #3]
- **`SERVICE_ORD` and the room/slot array must be resolvable at runtime — hardcoding them in Java source requires a recompile on every new site:** `DashboardReader.java:75` (`SERVICE_ORD`) and `:78` (`ROOMS[]`) are hardcoded constants, making every new site a recompile. Two mitigation patterns: (a) walk `BDashboardService` children via BQL introspection (`BOrd.make("bql:select * from module:BRoomPanel")` under the service root) so the room list is derived at startup with no Java change; (b) expose `SERVICE_ORD` and the room array length as configurable `@NiagaraProperty` slots on the service type — the integrator fills them in Workbench. Document the tradeoff explicitly in the module README: the hardcoded form is intentional for a single-site build; multi-site deployments require (a) or (b). `[ev: retro our-dashboard-audit-deltas Δ2]`
- **Site data lives in one table:** `lint-inline-site-literal.sh` WARNs on an ORD, IPv4 or site name inline in logic.
- **A facade shows which instance is active:** `lint-status-parity.sh` WARNs on N>1 config slots, fewer status slots.
- **Keep the facade a PURE slot container — never `setOut` a child `ControlPoint` from `changed()`:** feeding points on every change re-triggers `changed()` (a re-entrancy flood) and a `ControlPoint.setOut` always logs "out set explicitly". If the module must own alarm points, guard `changed()` to real source slots + a deadband; the clean design keeps display/config/HOA/label slots only and lets the integrator build alarms in Workbench. [CERT-live 2026-09-01 · bitácora 5cuartos §7-§8]
- **Adding one operator config field is an end-to-end path, not a UI edit:** facade `@NiagaraProperty(SUMMARY|OPERATOR)` → reader field list (e.g. `BOOL_CONFIG_SLOTS`) → SPA field descriptor (`SP_COMMON`) → a linkmark facade→control. Miss any layer and the field is invisible or unwired. [ev: bitácora 5cuartos §11]
- **Removing a config slot is the same end-to-end path run backwards — an HMI timer nothing reads must go:** when a
  protection moves to another timer, delete the superseded facade slot, its reader entry, its SPA field descriptor
  and its facade→control link in the same release, and bump the version (`BUILD-LOOP.md` §4.c). A page the operator
  cached keeps showing the old field, and the operator keeps tuning a value the control code ignores (a live
  slot kept a 10 min delay that nothing read). Design check: `ORCHESTRATION.md` §3.b item 7.
  `[ev: issue #865]` (retro R1 ΔB1)
- **A live write check links each writable's cross-check partners too:** a write the servlet checks against another
  slot (a setpoint against its low and high limits, a minimum flow against its maximum) reads that partner from
  the station, and with the partner unlinked it is refused `limits-unknown`, fail-closed. A fixture that links only
  the writable under test sees that refusal, which is the design and not a broken write path. Commissioning links
  the partners with the writable. `[ev: issue #986]` `[ev: retro client-e-dashboard-live-check Δ2]`
- **A live write check runs against a fixture a script makes and removes, never against hand links:** on a fresh
  station every facade write slot is unlinked, so no write path can be checked. Make one writable test point of each
  kind the facade writes (`control:BooleanWritable`, `NumericWritable`, `EnumWritable`, `StringWritable`) in a
  scratch folder with `n4_create_component`, link each to one equipment's facade slots (and its cross-check
  partners, bullet above) in one `n4_create_link` batch, run the checks, then `n4_rollback` the link batch and the
  create batches, newest first. `toolbelt/live-write-check.sh` does this from a spec file and refuses a writable
  whose `requires_partners` the spec does not make and link. A pulse source keeps `minActiveTime` =
  `minInactiveTime` = 0. `[ev: issue #986]` `[ev: issue #1366]`
- **Wiring N facades at scale is Template I/O:** the facade panel is the template root, its proxy points are
  tagged, and the bulk deploy takes one sheet row per equipment with a Slot Path Scope. An unresolved scope
  silently searches the whole station, and a failed bulk link is only a WARN, so open the Template Manager after
  every deploy and check each row. Sources: `TmplUtil.java:236-265` (template-wb) and the guide page
  `Templates/ManagingIOLinks`. `[ev: issue #986]` `[ev: retro client-e-dashboard-live-check Δ25]`
- **Expose operator-runtime config on the HMI; leave commissioning-time enums in Workbench:** setpoints/limits/modes belong on the dashboard, but one-time commissioning choices (staging mode, defrost trigger mode) stay in Workbench unless the operator asks to surface them. [ev: bitácora 5cuartos §11]
- **A per-instance rearchitect (N children per entity — N evaporators per room, N zones per floor, etc.) MUST ship a `docs/wiring-map.md` commissioning aid before hand-off.** The wiring map lists every facade slot → rt slot pair for both directions: OPERATOR config slots (facade → control) and SUMMARY display slots (control → facade), plus physical mapping / crossing notes. The operator must not hand-derive the crossing. Run `toolbelt/generate-wiring-map.sh <facade-src-dir>` to scaffold the template; fill in the RT-slot and Notes columns before shipping. `[ev: retro live-commissioning-verification-gaps Δ6]` Every link-table row names the internal slot, its **Workbench display name** (the name the operator actually searches the live tree by) and the full ord: the generator fills the display name from the module lexicon (`--lexicon`, default `module.lexicon` beside the src dir; the bare slot key, the only key Workbench reads — see `types/structure.md` § Lexicon key catalogue) and marks a missing key `_(no lexicon key)_`. `[ev: retro panccadia-commissioning-lessons Δ9]` The filled source column is then the expected-links manifest: `toolbelt/obix-link-audit.sh` diffs it against the live links of the facade (read-only oBIX) during commissioning — `BUILD-LOOP.md` §6.b item 1. `[ev: retro panccadia-commissioning-lessons Δ4]`
- **Before creating any facade→control link, set the facade value to the LIVE control value:** the link pushes the facade's current (default) value into the control slot immediately, so linking a fresh facade overwrites the running setpoint/mode with a type default. Ship a live-values sheet (control slot → current live value → facade slot) with every new facade mirror, and fill each facade slot from it before its link is created. `[ev: retro panccadia-persistent-config-hoa Δ5]`

- **A facade that builds its own tree from code (an inventory sync, seeded entity children) places every node on the wire sheet:** each created child gets a grid `wsAnnotation` added only when absent with `Flags.READONLY`, never re-placed once present, inside the 600×600 sheet — otherwise the integrator opens the facade to a diagonal pile of overlapping glyphs and has to drag every node before linking. Index the grid by the inventory row, so a re-sync that recreates one node puts it back in its own cell. Derive the row spacing from the tallest node's SUMMARY slot count (`WsGrid.forSummaryCount(n)`; glyph = 2 + n + 1 wixels), never the fixed 10 of `standard()`, which overlaps any facade with more than 4 SUMMARY slots `[ev: retro ws-row-spacing Δ2]`. Recipe and helper: `types/logic-authoring.md` §Wire-sheet placement, `templates/ws-placement/src/com/angeles/wsplacement/WsGrid.java`; advisory check `toolbelt/lint-ws-placement.sh`. Nodes already on the sheet (older syncs, older grids) are re-placed only by a collision-checked relayout that moves by `set("wsAnnotation", ...)` and leaves a block that overlaps nothing where the user put it (`WsRelayout.java`, § Relayout of existing nodes) `[ev: issue #1353]`. `[ev: corpus B1172]` `[ev: retro ws-placement]`
- **A per-room link-in boolean alarm (e.g. door-open) is a `SUMMARY` slot — an INPUT, not OPERATOR config:** one `boolean` on the facade (SUMMARY link-in), one entry in the reader's boolean loop, one generic frontend read; the zone polygon force-reds via a CSS class. Keep it on every room so the frontend stays generic. [ev: retro dashboardpan-detail-render-doors · U4]
- **A process/defrost timer shown on the dashboard is a facade+reader path — the facade gains the anchor as a `SUMMARY` link-in slot (never `READONLY`, see the link-in rule above) AND the reader gains a `BAbsTime` type-reader (without the reader entry the slot is invisible):** the control component stores the event instant as `TRANSIENT|SUMMARY|READONLY` `BAbsTime` (it sets it itself); the reader emits DERIVED keys (elapsed/remaining ms from a single `Clock.millis()`) so the SPA ticks between polls. [ev: retro process-timers-and-defrost-audit + L16]
- **Off-station consumers (oBIX batch, 3D viewer) must recompute servlet-derived keys from the anchor slots:** `*ElapsedMs`/`*RemainingMs` are computed by `DashboardReader` at read-time and do NOT exist in the oBIX facade — a facade poller will never find them. Read the ANCHOR slots (`coolingSince`, `defrostStart`, `defrostDuration`, `nextDefrostTime`) and recompute `now − anchor`. Read the reader source to tell a real oBIX slot from a derived value. [ev: external retro niagara-research/retros/2026-09-04-dashboardpan-2d-to-3d-port-multi-session-coordination-retro Δ2]
- **Separate OPERATING STATE from POINT HEALTH — model each explicitly:** a facade's `BStatusNumeric` PROPERTY carries the linked sensor's `BStatus` (fault/override/stale/down) for FREE via the link — this is POINT HEALTH. OPERATING STATE (normal / paro / reserva / alarma — semantic phases driven by control logic) is a DIFFERENT datum from a DIFFERENT source: add a dedicated `BStatusEnum`/ordinal `unitState` rt slot to the facade, linked from the control module's state point. A sensor's `BStatus` can NEVER yield normal/paro/reserva/alarma; conflating the two leaves the HMI with only a coarse "online/offline/fault" view and hides the plant's actual operating mode from the operator. `[ev: corpus B1017]`
- **Site data is one table that the facade, reader and SPA read, never literals repeated in each layer:** room or zone
  counts, entity names, ORDs and per-site defaults come from one named table (facade config slots, a constants class,
  or a JSON/CSV resource under `rc/`); the reader's group arrays and the SPA's entity list iterate it instead of
  repeating `Room1..Room5`-style literals, so a second site changes the table only. Rule: `METHODOLOGY.md` § Domain
  correctness. `[ev: retro modular-line-efficient-quality Δ2]`
- **Derive a label from the station, not from a static catalog:** an entity's label is, in order, the component's
  `displayName`, then the name of the device that owns it in the station, then the catalog entry as the default. A
  catalog file (`equipment.json`-style) drifts from the station: in one dashboard four entity labels were off by one
  against the device their own power link pointed at. The reader emits the station-derived label; the catalog only fills
  a label the station cannot give. `[ev: issue #922]` (retro R11 ΔB8)

## ux — servlet + SPA `[ev: corpus B813]`
- **The SPA side (structure, naming, data/state, transfer, memory, `rc/` component layout, technology choices, vendored libraries and the vetted vendor catalog) follows [`frontend-standard.md`](frontend-standard.md)** — this section keeps the servlet, reader, RBAC and serving rules; do not restate the frontend rules here. `[ev: retro dashboard-frontend-standard Δ1]`
- **Declare `ui_profile` for every `-ux` dashboard** (its BUILD-STATE row and the module docs) before writing a rule or a line of CSS. The values (`hmi | lan | both | unknown`), the `both` single-build/two-entry rule and the per-rule tags are defined once in [`frontend-standard.md`](frontend-standard.md) § Profiles; the HMI-specific rules below apply to `hmi` and a single-build `both`. `[ev: retro dashboard-deployment-profiles Δ1]`
- **Pick the right serving recipe first (three exist; a fourth, the web-module recipe, follows):** a bespoke dashboard with a custom JSON API → **servlet-SPA** (a `BWebServlet` that self-registers by `getServletName()`); a view bound to a component TYPE → **bajaux `@AgentOn` + `BIJavaScript`** (`getJsInfo` → `module://…/rc/X.js`); engineer-authored equipment graphics → **PX** (XML bound to slot ords, no Java). PX is also a zero-Java **complement** to an existing servlet-SPA: an integrator can add a `.px` bound to the facade slot ords for equipment schematics without touching the servlet — the facade's `OPERATOR` slots are already the write surface, no servlet change needed. **Our ModuleB is servlet-SPA — the correct choice for a bespoke HMI; do not migrate it to bajaux.** [ev: retro corpus-index-rt-authoring-and-organization-blocks · B752, corpus B752 §752.1, B753 §753.2]
- **Before a JSON servlet for off-station consumers, check whether a jsonToolkit component does it:** `types/json-toolkit.md` § 1.
- **Web-module recipe — a standard `HttpServlet`/`Filter` declared in `WEB-INF/web.xml`; choose it when the endpoint
  needs `web.xml` filters (`CsrfProtectedFilter`, `UserActivityFilter`):** the class extends
  `javax.servlet.http.HttpServlet` (no `WebOp`; the user is `req.getUserPrincipal()` cast to `BUser`, the locale
  `req.getLocale()`); `src/WEB-INF/web.xml` maps it to a URL pattern (servlet annotations are not supported) and the
  part's gradle adds `jar { from('src') { include 'WEB-INF/*.xml' } }`. The station installs it at start under the
  context path = module name (`/<moduleName>/<pattern>`); only a `WEB-INF/jetty-web.xml` `contextPath` changes that.
  Route on the path info, never `getRequestURI()`. [CERT-doc] `devguide-clean/servlets/webModules.txt:10,34-36,48,85-98`.
  **CSRF scope:** map `CsrfProtectedFilter` (`security.md` § 3.1) on every servlet that accepts POST or PUT, not on
  every `<servlet-class>`: of the 14 shipped 4.15.6.20 modules with a `web.xml`, 6 map it, always with `httpMethod`
  POST, POST,PUT or GET,POST (plus GET alone on web-rt's `/logout`), and none lists DELETE [CERT] (unzip sweep of `modules/*.jar!WEB-INF/web.xml`,
  2026-10-23) `[ev: corpus B1318 §1318.2 row 6]` `[ev: retro devguide415-r2-web-ui-hmi Δ1]`. Owed lint: G75 `web-xml-csrf-scope`
  (`ledger.d/2026-10-23-r8-u7-web-ui.md`). `[ev: retro devguide415-horizons-authoring-security Δ2]`
- **Px rules when PX is the recipe or the complement** (bindings: `wb-widgets.md` § PX authoring): choose the target
  media deliberately — Ux media (4.10+) loads faster on controllers, Hx is the browser media, Mobile Px is obsolete,
  and changing a view's media later does not rewrite the file; a wall panel needs a responsive container
  (`ResponsiveCanvasPane`, `FlowPane`, `ResponsivePane`), absolute `x,y` belongs to `CanvasPane`; bind with relative
  ORDs (`slot:..`), `$(var)` ORD variables set by a parent `PxInclude`, or tag-based bindings, so one page serves the
  JACE and the Supervisor; icons only from modules (`module://icons/...`); in Hx the `visible` property refreshes
  every 5 s; WebService › Warmup Config speeds the first HxPx page after a restart. [CERT-doc] guides (GD =
  niagara-help 4.15.6.20 `guides-clean/`) `GD/Graphics/AboutTypesOfPxTargetMediaGraphicsN4-504311E0.txt:11,16-27,37,49` "Note: Media values affect the initial contents of",
  `GD/Graphics/docGraphics_DevelopingForPortability-FAA1EFED.txt:7,27` "Develop Px Views that you can easily use",
  `GD/Graphics/pBasicProcedureForUsingThePxIncludeW-13B8E5FB.txt:12` "If you are using any bound variables, consider", `GD/Graphics/aPxView.txt:18` "Icon graphics must be linked into your view",
  `GD/Graphics/bajaui-CanvasPane.txt:13` "Note: It provides support for absolute positioning for", `GD/Graphics/AboutTag-basedBindingsGraphics-C42EE774.txt:7` "Niagara has added support for tag-based bindings. Tag-based",
  `GD/Graphics/UsingTheVisibilePropertyInHxProfile-16D68DD7.txt:25` "The visible property updates every 5 seconds.", `GD/User/web-WebWarmupConfig.txt:7` "These properties configure what happens when a controller". Owed lint:
  G77 `px-portability`. `[ev: retro devguide415-r2-web-ui-hmi Δ4]`
- **"How to feed live data" decision matrix — match the serving recipe to the channel:**
  (a) **Servlet-SPA** → REST-poll (a self-scheduled `setTimeout` loop per § Poll loop reliability + 1 s local tick for
  JACE-computed fields). That is the **chosen** default, not a platform limit: a page the station serves can use
  BajaScript when the BoxService is installed, because `/requirejs/config.js` is mapped to `RequireJsConfigServlet`
  (`[CERT]` `web/web-rt/vineflower/WEB-INF/web.xml:305-313`); that a servlet page can load `baja!` is `[INFER]`
  until run (§ Reading the station directly with BajaScript). A few tabs may subscribe; many or unattended screens
  use the REST poll or an off-station oBIX Watch, because each BOX WebSocket tab pins a thread and a broker and the
  pool has no cap (`types/data-access.md` §§ 2, 6; the "few" is `[INFER]`);
  (b) **bajaux `@AgentOn` view** → `subscriberMixIn` Fox/BOX subscription (push on value change; B752-G2 still open —
  treat as P2);
  (c) **PX page** → `*Binding` handles live data implicitly (no author code);
  (d) **Query** (alarms, history) → BQL via `BOrd.make(bql).get(Sys.getStation(), cx)` with the caller's Context and a
  bound (`TOP`, a window), run on the servlet thread → `BITable` (pull, not push; `types/queries.md` § 2).
  Rule [INFER]: one channel per value on a page: do not poll and subscribe to the same value, and a PX binding needs
  no polling. `[ev: corpus B752 §752.4, B553 §553.1–553.3]`
- `BWebServlet` subclass; `getServletName()` = the mount prefix → `/<prefix>/`. Registered as a `<type>` in module-include.xml + a palette instance under a Servlets folder.
- **`BWebServlet` override contract (4.14 verified):** the overridable dispatch set is `service/doGet/doPost/doPut/doDelete(WebOp)` — NOT `doService(WebOp)`, which is `private(HttpServletRequest, HttpServletResponse)` (confirmed via `javap javax/baja/web/BWebServlet.class`). An `@Override doService(WebOp)` fails to compile (no such superclass method); without `@Override` the method compiles and NEVER fires; only the private internal form is called by the framework (4.14 docSource `BWebServlet.java:147,163,209-239`). Derive `getServletName()` from the module name (e.g. `getType().getModule().getModuleName().toLowerCase()`) rather than a hardcoded literal — a hardcoded string breaks multi-site deployments and causes mount conflicts. `[ev: retro apillm-headless-servlet-rt-4.14-deltas Δ1]`
- **Servlet-in-rt: `compileOnly("javax.servlet:javax.servlet-api:3.1.0")` required in `-rt` gradle:** a `BWebServlet` declared in the `-rt` profile does NOT receive the servlet API transitively. The `-ux` profile gets it from `web-rt`; the `-rt` profile does not. Without this `compileOnly` line, `javax.servlet.http.*` is unresolved at compile time and `compileJava` fails. Add it to the `-rt` profile's `.gradle.kts`, not to `module.xml`. `[ev: retro apillm-headless-servlet-rt-4.14-deltas Δ2]`
- `doGet/doPost` delegate to a **pure router** (WSL-unit-testable, no Niagara deps). Guards in order: path-traversal→404; **XHR guard** on `/api/*` (missing `X-Requested-With: XMLHttpRequest` → 302); unknown `/api/*`→404; static fallback (`/`→index.html).
- **DUX1 — `-ux` servlet testable seam (route() → RouteAction):** extract routing into a package-private `final` class taking `Function` header/param lookups and returning a sealed `RouteAction`; the servlet becomes a thin `instanceof` adapter. Router and servlet share the ux `route/` package (`com.<vendor>.<MOD>.ux.route`, the scaffold's layout), so the router stays package-private and still sits in a role folder (`types/structure.md` § What the scaffold emits today). Test the router with plain JUnit + `HashMap` — no station required. `DashboardDispatch` (14 `@Test`, 0 Baja imports) is the proven pattern. [ev: corpus B762] **The servlet stays a router:** each route group's handling lives in its own `ux/route/<Route>Handler` class (one per group: status, write, alarms, ...), which the servlet's `instanceof` adapter calls; a servlet method over 80 lines (its name to its closing brace) is `lint-servlet` `handler-size`, WARN in a module with no map or a `modularity: legacy` map (FAIL under `--strict`) and FAIL in a `modularity: strict` one. `[ev: retro modularity-gaps Δ6]` The dashboard scaffold demonstrates the split: `ux/route/StatusHandler` answers `GET /api/status` and the servlet's `instanceof` branch only sets the content type and writes `StatusHandler.respond()`.
- **DUX-CONTRACT1 — the ux↔rt API contract is a file with a test on each side:** `<M>-ux/src/rc/js/contract.json` names each route's response fields and their JSON type (`{"routes": {"GET /api/status": {"fields": {"status": "string"}}}}`). The servlet side is a pure JUnit test beside the route's handler (`StatusHandlerTest`: every contract field is in the handler's body, a `string` one quoted), run from the -ux part directory by `run-pure-test.sh` or `module-map.sh tests api-routing`; the consumer side is `srcTest/rc/spec/<M>ContractSpec.js`, a node script (no browser, not in the Karma aggregator) asserting that every field `services/api.js` declares in its `reads` map is in the contract. A response-shape change edits the contract, the handler and the consumer in the same change, and both tests fail offline when one side drifts. The dashboard scaffold emits all three; the map's `api-routing` row lists them. `[ev: retro modularity-structure Δ3]`
- **Splitting `rc/` into separate `.css`/`.js` files needs NO Java change in a DashboardDispatch-style router — verify both facts per module first:** (a) the static fallback already serves `.css` → `text/css` and `.js` → `application/javascript`; (b) the XHR guard covers `/api/*` only, so a `<script src>`/`<link href>` GET (no `X-Requested-With`) is not redirected. Then the split ships as a `-ux` static-asset deploy. A router whose XHR guard covers ALL GETs would 302 every `<script src>` — fix the guard scope before splitting. `[ev: retro dashboard-rc-file-split Δ3]`
- **DUX2 — purity gradient:** keep data-shapers pure by injecting the Baja touch as a `Function`/`Predicate`; `DashboardReader.buildEquipmentResponse(BComponent)` (takes a live component) is the anti-pattern — `JsonUtil` (0 Baja imports) is the target shape. [ev: corpus B762]
- **DJS1 — testable SPA JS:** split inline JS into files + add a dual-export shim (`if(typeof module!=='undefined')module.exports=…`) + a Node harness for logic tests; `node --check` proves syntax only. ModuleB's 2300-line inline `index.html` is the anti-pattern. [ev: corpus B762] **For NEW servlet-SPAs DJS1 extends to the whole `rc/` tree (CSS too, not only JS):** `index.html` = markup only, `css/` split by layer, `js/` split by responsibility, no inline `<style>`/`<script>` beyond a boot tag — the canonical tree is `frontend-standard.md` § Component layout. A deployed single-file SPA is not restructured unless the user explicitly requests the split. `[ev: retro dashboard-rc-file-split Δ1]`
- **Run the node tests by file, never by directory:** `node --test <Module>-ux/srcTest/rc/*.test.js` (`.cjs` files:
  `*.test.cjs`); `node --test <dir>` fails on Node 22 (it loads the directory as a module). The scaffold's own offline specs
  are `node --test <Module>-ux/srcTest/rc/spec/<Module>{Contract,Devices,Session}Spec.js`
  (`<Module>Spec.js` is a Jasmine placeholder). `report-module.sh` runs
  the file form for the `-ux` part (row `js-tests`, `frontend-standard.md` § 11), so a broken JS suite is a FAIL in
  the punch-list. The dashboard scaffold's `srcTest/rc/spec/*Spec.js` files (Jasmine specs, the contract script)
  are not matched: name a new node test `*.test.js` to have the row run it. `[ev: issue #1124]`
- **Splitting an existing SPA is its own behavior-neutral work unit:** the same commit retargets every source-structural test that reads `rc/index.html` as text to the new files; neutrality is proved with `toolbelt/hmi-sweep.js` (same views, same verdicts before and after) plus `node --check` on every new file; no feature change rides in that commit. `[ev: retro dashboard-rc-file-split Δ5]`
- **DUX-TEST1 — browser tests:** use a browser runner for assertions on `ux` code. `dashboard-preview`
  shows the layout but runs no assertions. This recipe follows `typeExtensionDemo-ux` (B957 §957.5).
  For the async helper `promiseUtils` (`srcTest` only), see `types/horizons.md` § 2.
  - **Specs:** `srcTest/rc/spec/DemoSizeSpec.js` — Jasmine `describe/it` blocks; `require` the type under
    test via `baja!` so the type-extension registration fires, then assert codec + type resolution.
  - **Aggregator:** `srcTest/rc/spec/allSpecs.js` — a plain AMD module listing every spec as a dep; add
    new specs here.
  - **Karma entry:** `srcTest/rc/browserMain.js` — calls `setupAndRunSpecs({user,pass,specs:[…]})`;
    critically, it **stubs the built bundle** (`define('…moduleName.built.min', {})`) so Karma loads
    unminified sources instead of the minified artifact — without this stub Karma cannot resolve the AMD
    module and the specs fail before any assertion.
  - **Test station:** `srcTest/rc/stations/<name>/config.bog` — a minimal bog deployed by `grunt-niagara`
    so `baja!` can authenticate and resolve types against a real NRE.
  - **Gruntfile.js:** wire `niagara.station { stationName: '<name>', sourceStationFolder: './srcTest/rc/stations/…' }`.
  - **`package.json` devDeps:** `grunt-niagara`, `babel`, `babel-plugin-istanbul`. `[ev: corpus B957 §957.5–957.6]`
  - `grunt-niagara` configures Jasmine automatically. Other frameworks need manual setup. Karma runs the tests.
    [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/js/buildingJS.txt:177-183`
- **Kit policy:** `lint-jasmine-ux.sh` WARNs when `src/rc` exists but it finds no `.js` file under
  `srcTest/rc/spec/`. A matching file clears the warning even if it contains no assertions. Run the suite separately.
- **Reader**: walk the facade → flat JSON keyed by slot-path, each value `{"v":num|bool|null,"st":"<status>"}`, fault-aware, `Locale.ROOT` doubles, escaped strings.
- **The reader emits an unlinked numeric slot as `{"v":null}`, never `0.0` with `"st":"ok"`:** a link-in numeric slot
  nobody linked holds its type default, and a reader that copies it reports a healthy zero; an average or a "valid
  readings" count then takes it in ("8 of 8 valid readings" with two units unlinked). The reader tests the slot's
  status (a never-linked slot is null/stale), emits `null`, and every consumer of the list (averages, counts, charts)
  skips a `null`. The SPA half is in § Poll loop reliability (fail-visible read path). `[ev: issue #880]` (retro R3
  ΔU20)
- **Export-servlet dedup — dedup by resolved handle/ord before emitting:** overlapping export sources (a folder-recursive walk + an explicit reference to a nested point, or the same folder twice) double-emit the same point. Deduplicate the resolved set by handle or canonical ORD before serialising to JSON. Observed LIVE: 22 rows for 11 unique points from two overlapping export configs until one was removed. `[ev: retro apillm-headless-servlet-rt-4.14-deltas Δ9]`
- **JSON serialization — absent facet as `null`, never the string `"null"`:** `getFacets().gets(UNITS, null)` returns `null` when the facet is absent; feeding that through `String.valueOf()` or string concatenation produces the literal `"null"`. Serialize as JSON `null` (omit the key or write `null` token). Observed LIVE: `"unit":"null"` in exported JSON because a null value traversed `Json.q`. `[ev: retro apillm-headless-servlet-rt-4.14-deltas Δ10]`
- **Apply the `precision` facet to numeric values in display JSON:** raw `double` values (`47.91333333333334`) are correct for machine consumers but noisy for operator views. Apply `getFacets().geti("precision", 2)` (`BFacets.java:889`; there is no `getInt`) to round numeric values before serialization (e.g. `BigDecimal.setScale(precision, HALF_UP)`). Document this as a deliberate choice in the module: the raw double is always available for machine consumers; the precision-rounded value is for display. `[ev: retro apillm-headless-servlet-rt-4.14-deltas Δ11]`
- **RBAC**: before every write, `target.getPermissions(cx).hasOperatorWrite()` on the component being written (DWS1b), fail-closed, `SlotPath.unescape` the username. Audit each mutation. **Enforce this server-side even though the vendors don't** — the Honeywell React SPAs ship `permissions="unrestricted"` RPCs with NO server check; do NOT copy that, the browser is never the security boundary. [ev: retro corpus-index-rt-authoring-and-organization-blocks · B752]
- **`@NiagaraRpc` RBAC is the same rule:** `toolbelt/lint-niagara-rpc.sh` FAILs `permissions = "unrestricted"`
  and an RPC that writes with no `OPERATOR_WRITE` check before the write (`types/security.md` §2.7).
  [ev: corpus B752 §752.2]
- **BPermissions 6-bit reference** (4.15.6.20 source `BPermissions.java:307-317`; 4.14 decompiled `:26-31`): `OPERATOR_READ=1`, `OPERATOR_WRITE=2` ← `checkCanWrite` gate above, `OPERATOR_INVOKE=4` ← action-proxy gate, bit 8 unused; `ADMIN_READ=16`, `ADMIN_WRITE=32`, `ADMIN_INVOKE=64`, bit 128 unused. A servlet proxying action invocations (not writes) gates on `OPERATOR_INVOKE=4`; a config-read endpoint gates on `ADMIN_READ=16`. All six active bits are named constants in `BPermissions.java:307-317`; the two gap bits (8, 128) are unused. [ev: corpus B755 §755.3]
- **DWS1 — Write-surface: five gates (HIGH — apply to every mutating endpoint):** (1) the caller's `OPERATOR_WRITE` ON THE TARGET (DWS1b; the user's global bit alone does not pass), fail-closed (deny on no-user / no-service / `catch(Exception)`); (2) hand-rolled `X-Requested-With` guard IN the pure `route()` (framework CSRF filter covers `/rpc/*` only) — a CRITICAL-write endpoint should ALSO verify the real x-niagara-csrfToken token (CsrfUtil double-submit), not rely on X-Requested-With alone. [ev: corpus B803]; (3) pin the write ORD under a `SERVICE_ORD` facade + traversal reject OR an explicit slot allowlist; (4) mutate under a per-Ord lock → HTTP **423** on contention; (5) audit every mutation (who/what/when/old→new), fire-and-forget, audit-failure never fails the write. [ev: corpus B763]
- **DWS1b — the write template: CSRF token + permission on the TARGET:** `types/servlet-write.md` is the copy-ready `doPost` (CsrfUtil token, target resolved with the caller's Context, `target.getPermissions(cx).hasOperatorWrite()`, `Flags.OPERATOR`); `toolbelt/lint-servlet-write-guards.sh` flags `getPermissionsFor(this)`/on the user, a write with no target check and a writing servlet with no CSRF token. `[ev: retro mcpn4-history-batch-tools Δ6]`
- **The station's facets min/max check runs only for a user Context; pick the Context and own the bound:** since
  4.10u8 a `set`/`override` checks the point's facets min/max only when the action is invoked with a user Context
  (`niagara.serverMinMaxChecks.disabled` turns it off; `BNumericWritable.java:958-977`). A servlet that invokes
  `set` with a null Context skips that check and the write is not attributed to the user. Pass the caller's
  Context (DWS1b), which gives the station bound and the attribution, and still validate min/max in the module:
  the SPA descriptor and the servlet are the bound the operator sees. `[ev: issue #986]`
  `[ev: retro client-e-dashboard-live-check Δ7]`
- **A refused request names its reason; a bare 400 does not:** a missing or malformed parameter (a history
  endpoint called without its `range`) answers the status plus a JSON body `{ok: false, reason: "missing parameter:
  range"}` (the `reason` field of the write confirmation contract below). The SPA shows that text, so a
  commissioner reads "range is required", not "HTTP 400". Test each rejected input for its status AND its named
  parameter. `[ev: issue #986]` `[ev: retro client-e-dashboard-live-check Δ10]`
- **DWS2 — Pure RBAC test seam `canWrite(boolean)` (HIGH):** extract the auth DECISION as a Baja-free `canWrite(boolean)` / `getRole` / `buildForbiddenJson` seam so write-auth is unit-testable off-station. `DashboardRbacHelper`'s collapsed Baja-only form (no pure `canWrite`) is the anti-pattern; my-module's `ChiRbacHelper` ADR D1 is the proven seam. [ev: corpus B763]
- **A write handler is a station-free plan plus a thin executor, so its order and its rollback are JUnit-testable:** a
  handler that flips a link, releases an `in16` override and rolls back on a refusal in one method has its order
  tested only on a station, and a reviewer found no test for the link flip → `in16` release → rollback order. Build a
  pure `ApplyPlan` (zero-Baja: an ordered list of steps, each with its undo, built from the request and the current
  values) and let the handler only execute it step by step, running the undos in reverse order when a step refuses.
  Test the plan with `toolbelt/run-pure-test.sh` (one case for the order, one for the rollback after each step that
  can refuse, one for an empty plan). The executor stays a loop over the plan, so it holds no decision of its own.
  `[ev: issue #924]` (retro R11 ΔB10)
- **A generic per-ORD write endpoint MUST gate on more than the global RBAC bit — whitelist writable slots AND/OR check the target's `Flags.OPERATOR` before `set()`:** `POST /api/setpoint` doing `parent.set(prop, coerce(...))` on ANY settable property under the service ORD, guarded only by the single global `OPERATOR_WRITE` bit + the XHR header + anti-traversal, lets anyone with that bit write display/state slots the HMI treats as read-only — the write-surface is wider than the read-surface. Before `set()`, whitelist the writable slots or check `(parent.getFlags(prop) & Flags.OPERATOR) != 0` on the target (`BComplex.getFlags(Slot)` returns an `int`, `BComplex.java:913`), and declare the single-global-bit RBAC as an explicit decision. [ev: retro dashboard-servlet-write-surface-and-reader-authority · U5]
- **The reader's group arrays are the AUTHORITY for what a dashboard shows/controls — not the property sheet or the facade class:** a slot is on the HMI only if it appears in `DashboardReader`'s arrays (`TEMP_SLOTS`, `NUM/RELTIME/BOOL_CONFIG_SLOTS`, `DOOR_SLOTS`, `STATE_SLOTS`, `HOA_MODE_SLOTS`). Read those to document/verify a dashboard's surface; flag 1→N facade slots (e.g. `startDelay` fanning to N evaporators) for the wirer. [ev: retro dashboard-servlet-write-surface-and-reader-authority · U6]
- **A dashboard-written value's slot type is load-bearing:** a `double`/`BRelTime`/`boolean` is oBIX-writable directly; a `BStatusNumeric` needs the wrapped `<obj><real name="value">` body (never attr-only → silent 0.0) or the servlet/action path — see `types/logic-authoring.md` §"Slot types for externally written values". `[ev: corpus B823]`
- **One audit sink for every write surface.** A dashboard with two write surfaces (an external write-server and the in-station servlet) keeps ONE canonical table (`public.change_log`): write-server rows carry `surface='write-server'` and an opaque `config_session` id; servlet writes are audited by the framework (`AuditEvent` fires only when the `Context` carries a user, `ComplexSlotMap.set`) and MIRRORED into the same table with `surface='servlet'`, `config_session` NULL (the framework record has no session field), deduplicated on the full `(ts, user, target, old, new)` tuple, behind a flag that is OFF by default. Audit-append never fails the write (spool + replay); enabling the mirror live is a station gate (the B829-live gate), not a PR gate. `[ev: corpus B829]` `[ev: openspec/changes/archive/2026-09-06-build-n4-module-campaign9/design.md:361,373 (campaign 9 design D7/D7a)]`
- **The audit trail of the in-station servlet is a history, not a string slot:** a `BString` ring on the facade (the
  last N changes as text) is rewritten on every write and saved with `config.bog`; the string ring of an older
  dashboard grew `config.bog` on every save. Write each operator change as a record of a `BStringTrendRecord`
  history that the audit store creates on the first write (`AuditStore`); a history is bounded by its own capacity and
  lives outside `config.bog`. The record timestamps are strictly increasing: a write whose time is not after the last
  record's takes a later time (`AuditPolicy`, a pure class with a test for each case). The read side asks the history
  first and reads the old ring as the fallback for the changes made before the upgrade; nothing writes to the ring
  again. Like every audit append, it never fails the write. `[ev: issue #912]` (retro R9 ΔB4)
- **A bounded audit store rolls: the module states its capacity and its export route.** A history created with no
  capacity set keeps 500 records and the full policy `roll`
  (`organized/docSource/docSource-doc/extracted/history-rt/javax/baja/history/BHistoryConfig.java:386`, `:415`), and
  `roll` overwrites the oldest record in place, so once the store is full the oldest changes are gone unless they
  were exported `[ev: corpus B410 §410.1]`. The module's manual and its design shard state (1) the capacity in
  records and the time those records cover at the expected change rate, and (2) the export route: who exports,
  how often, and where to. `[INFER]` `[ev: corpus B1471 §1471.3.3, §1471.8 row L9]`
### Write path — a station save after every write `[ev: retro lint-dashboard-write-save Δ1] [ev: retro lint-dashboard-write-save Δ2]`

A dashboard write (a command, a setpoint, a schedule range, a special event) changes the running station only:
it reaches `config.bog` when the station is SAVED. A dashboard that wrote without saving lost every change on the
next restart, and the Modbus driver then re-sent the stale saved fallback (`writeOnStart`/`writeOnUp`) and switched
an HVAC unit ON with nobody in the building. Rule: **every successful write from the servlet is followed by a
station save request**, unless another module owns that save (§ Facade contract & commissioning links: a facade
slot linked into a control slot is saved by the control module's `ConfigSaveScheduler`), which the module then
declares in its module map, `<module-root>/MODULE-MAP.md` (`types/structure.md` § Module map):

```
persistence: <who saves, e.g. the control module's ConfigSaveScheduler; or "none: momentary commands only">
```

A schedule write has its own page: which of the stock save and a per-slot write a module should call, what each
validates, audits and persists, and what 4.15 changes: `types/schedule-editing.md`.

Enforced: `toolbelt/lint-dashboard-write-save.sh <module-root>` (Go rule `go/internal/lint/rules/dashboardsave`, a
report-module member, so `build.sh` runs it) FAILs every write line of a `-ux` part (`.set(`, `.add(`, `.remove(`, `.invoke(` whose last argument is the
request `Context`/`WebOp`, and `addSpecialEvent(`) when nothing in the module requests a station save
(`BStation.save`, `Sys.getStation().save()`, `Station.save*(`) and the map holds no non-empty `persistence:` line.
Two WARNs (exit 0, same waiver) check the save per path and at stop `[ev: issue #1118]`:

| Check code | Fires when |
|---|---|
| `write-path-no-save` | a `-ux` method writes with the request `Context`; no path from it reaches `requestSave()` |
| `stop-drops-save` | `stopped()` cancels the save ticket and neither calls `<x>.save*(` nor a helper that does |

A path is a direct call or a chain of methods of the module; a write helper that a saving method of the same file
calls is covered by that caller. A file where no method reaches a save is left to the module-wide FAIL.

**Switching a driver off by disabling a link does not release its target.** A write path that stops a schedule or
another driver by disabling the link into the target slot must also write the target slot null, after the disable:
the disable re-activates the link, which writes the source value once more, and a disabled link then leaves the
target at that value; re-enabling the link propagates the source value at once (`BLink.java:208-209`,
`SlotKnobs.java:41`, `ComplexSlotMap.java:815-818`; `types/logic-authoring.md` § Link lifecycle callbacks).
`[ev: issue #920]` (retro R11 ΔB5)

Exemplar — a debounced save owned by the servlet component (anonymized from the 2.2.2 fix):

```java-pseudo
public final class BDashServlet extends BWebServlet {
  private final Object saveLock = new Object();          // never lock the component itself
  private Clock.Ticket saveTicket = Clock.expiredTicket;  // the pending save; expired = none
  private long lastSaveAt = SaveDelayPolicy.NEVER;

  /** Called by a handler after a write SUCCEEDED; never throws (the write is already done). */
  void requestSave() {
    synchronized (saveLock) {
      try {
        if (!saveTicket.isExpired()) return;              // a pending save absorbs this request
        BStation station = Sys.getStation();
        if (station == null) return;
        long now = Clock.millis();
        long delay = SaveDelayPolicy.delayMillis(now, lastSaveAt);
        saveTicket = Clock.schedule(station, BRelTime.make(Math.max(delay, 1L)), BStation.save, null);
        lastSaveAt = now + delay;
      } catch (Exception e) {
        LOG.warning("station save not scheduled (the write itself succeeded): " + e);
      }
    }
  }

  /** Flush a pending save once: a write 5-60 s before a restart or servlet stop must not be dropped. */
  @Override public void stopped() throws Exception {
    boolean pending;
    synchronized (saveLock) {                              // the ticket lives on this component, not a static helper
      pending = !saveTicket.isExpired();                   // read BEFORE cancel(): cancel() makes it expired
      saveTicket.cancel();
    }
    if (pending) {
      try {
        BStation station = Sys.getStation();
        if (station != null) station.save();               // BStation.doSave -> Station.saveAsync: does not block
      } catch (Exception e) {                              // never throw from stopped(): super.stopped() must run
        LOG.warning("station save at stop failed (the write is in memory only): " + e);
      }
    }
    super.stopped();
  }
}

/** Pure, unit-tested: 5 s settle, at most one save per minute, a clock moved back never waits longer. */
final class SaveDelayPolicy {
  static final long NEVER = Long.MIN_VALUE, SETTLE_MS = 5_000L, MIN_GAP_MS = 60_000L;
  static long delayMillis(long now, long lastSaveAt) {
    if (lastSaveAt == NEVER) return SETTLE_MS;
    return Math.min(MIN_GAP_MS, Math.max(SETTLE_MS, lastSaveAt + MIN_GAP_MS - now));
  }
}
```

- **The ticket is a field of the servlet component, cancelled in `stopped()`:** a static helper that owned it had
  no `stopped()`, which `lint-timers` reports (`timer-ticket`, a WARN: the engine drops a ticket whose component is
  not running, so only a quick stop and start leaves two) `[ev: code NClockTicket.java:87-88]`.
- **`Math.max(delay, 1L)` at the call:** a floor hidden in a named constant or a policy class is invisible to
  `lint-delays`, which only WARNs on it; a literal floor in either argument of `Math.max` is read.
- **A one-shot ticket expires right before it invokes the action** (`NClockTicket.process`: cancel, then invoke),
  so a request during the wait joins the pending save and a request after it schedules the next one.
- **Never fail the write if the save cannot be scheduled:** log it; the next save (Workbench, the station's own)
  persists the change. One save per operator change per station still holds (BUILD-LOOP §6.b item 10): a
  dashboard that forwards into a control module that saves declares `persistence:` instead of saving twice.
- **A write made of several parts rehearses on `newCopy()` before it touches the live components:** a schedule write
  (power, default value, holidays, a setpoint) applies every part to a copy first; only when the whole copy passed
  does it write the live components, so a refusal in a later part leaves nothing half-written. Validate on the copy,
  write once, then request the station save. `[ev: issue #901]` (retro R7 ΔK11)
- **Rapid operator steps (a setpoint ±0.5) send ONE command after the last click, and only the final value is
  confirmed:** the SPA keeps the value the operator is stepping to, restarts a debounce timer on each click and sends
  one write when it runs out; the intermediate values are never sent. The receipt is a small state machine
  (`idle → pending → confirmed | rejected | timeout`) that compares the device read-back with the FINAL value only: a
  read-back of an earlier step is not a confirmation, and a new click while pending restarts the cycle. Keep both as
  pure modules with tests (`debounce.js`, `receipt.js` in the exemplar). The receipt timeout, how long the dashboard
  waits for the device before it calls the value unconfirmed, is a behavior question asked in BUILD-LOOP §1
  (`METHODOLOGY.md` § Domain correctness). `[ev: issue #898]` (retro R7 ΔK8)
- **Measure a timing claim (a pulse release) through an independent observer, never through a tool whose session may
  be cold:** read the release from the dashboard's own points snapshot with a timestamp per request, the same view
  the operator has. In one live check a first reading taken through a probe tool was withdrawn, and 15 presses read
  through the snapshot released a 5 s pulse in 4.6-5.3 s. The snapshot also shows an unlinked slot as
  `{v:null, st:"unlinked"}`, so the same observer shows a missing link. Observation of that check, no corpus block.
  `[ev: retro client-e-dashboard-live-check Δ4]` `[ev: retro client-e-dashboard-live-check Δ12]`
- **Schedule ranges: write the ON ranges AND the OFF ranges, and keep the schedule's default output null:** never
  infer OFF from "outside the ON ranges". A dashboard that saved only its ON ranges dropped the OFF ranges another
  tool had written, and the next save lost them. A Boolean schedule's `defaultOutput` is `false` until set
  (`BBooleanSchedule.java`, `defaultOutput` default `new BStatusBoolean(false)`), so null is a setting made at
  commissioning. Observation from the retro, no corpus block. `[ev: issue #989]` (retro R10 P5)
- **A timed override never becomes permanent by accident when its schedule is empty:** an override on a writable whose
  own schedule has no ranges has no "next event" to end at, so it holds forever. Decide it per module and ask when
  unknown: until when does a manual value hold when its schedule has no events? Default: fall back to the next event of
  a sibling schedule of the same entity; with none, ask the operator for an end time or refuse the timed override. A
  silent permanent override is never the default. It is a question in the behavior catalog (`METHODOLOGY.md` § Domain
  correctness), asked in BUILD-LOOP §1 before the write path is built.
  `[ev: issue #910]` (retro R9 ΔB2)

- **Override durations are the Workbench set, inside `maxOverrideDuration`:** operators compare the dashboard with
  the Workbench Override dialog (Permanent, 1 min, 15 min, 30 min, 1 h, 2 h, 3 h, Custom in h m s). A list of only
  «until removed / 1 h / 4 h / 8 h» read as a missing feature, and with a 4 h cap only «1 h» and «4 h» showed.
  Offer: until removed, 1 min, 15 min, 30 min, 1 h, 2 h, 3 h and a custom hours/minutes entry. The point's
  `maxOverrideDuration` facet (`types/logic-authoring.md` § BFacets key reference card) limits the list: hide the
  longer choices, offer the cap itself as the last choice, refuse «until removed» under a cap (the station caps it
  anyway) and bound the custom entry to the cap. `[ev: issue #1358]` (related: `[ev: issue #902]`)
- **The server accepts a duration, not a list entry:** any duration from 1 s up to the cap (or a documented ceiling
  when the point has no cap), not a fixed list; any other gets a plain message that names the cap. A fixed list on
  the server refuses the choices the dialog adds. Pin the bounds with tests: 0 s refused, 1 s accepted, the cap
  accepted, cap + 1 s refused, no cap: the ceiling accepted and ceiling + 1 s refused, and «until removed» refused
  under a cap. `[ev: issue #1358]`

- **An override slot is masked only by an active level 1..7:** the native Override action writes level 8, so a
  schedule or logic on `in16` (or any level 9..16) never masks it. A view that called every override field «masked»
  whenever any level below the write level held a value showed a warning on fields that worked. A Set write (the
  fallback or level-16 style) keeps its own blocking rule: any active level 1..15 masks it. One pure helper decides
  it, used by every write target, never a copy per form: `[ev: issue #1359]`

  ```js
  // activeLevel: the lowest-numbered level (1..16) holding a value, or null when none does
  function masksCommand(isOverride, activeLevel) {
    if (activeLevel == null) return false;
    return isOverride ? activeLevel <= 7 : activeLevel < 16;
  }
  ```

  Test it on levels 1, 7, 8, 9 and 16 for both kinds: an override is masked at 1 and 7 and free at 8, 9 and 16; a Set
  is masked at 1, 7, 8 and 9 and free at 16. The operator never sees a priority number or the word «masked»: the
  message says in plain words which command is in control («a manual command from the panel holds this value»).
  `[ev: issue #1359]`

- **A confirmed write moves the form's baseline to the confirmed value:** the form sends with every write the value
  the operator saw (`expected`), and the server refuses the write as stale (409) when the point's current value
  differs; that guard is for two people changing one point. A form that kept the pre-write value as its baseline sent
  the old value with the next write, so with one single user the writes alternated: one applied, the next refused,
  the retry (which took the value from the 409) applied. After a write is applied and the read-back confirms it, set
  the baseline (`expected`) of that slot to the confirmed value. A periodic refresh that brings a new value does the
  same, but only while the field is not being edited (focused, dirty or pending). `[ev: issue #1364]`
- **The stale refusal does not blame another user it cannot name:** a refusal text that says «another user changed
  it» is wrong when the only change was the same operator's previous write. Name a user only when the audit record
  shows a different one; otherwise use neutral wording that gives the current value: «The value changed since you
  opened the view: it is now X. Check it and save again.» `[ev: issue #1364]`
- **Two tests pin the baseline:** two consecutive writes to the same slot from the same form both pass, with no
  stale refusal between them; and a real external change between the view load and the save is still refused as
  stale, with the current value in the answer. `[ev: issue #1364]`

### Reference exemplar (our own module) — ModuleB-ux `[ev: corpus B796]` [ev: retro campaign7-dashboard-exemplar]

Tridium ships no vendor exemplar for the SPA/servlet split — ModuleB-ux is the reference (B796 scope; B791's THIN verdict is about the corpus residue, the Tridium web-tier mechanism itself is covered — § Web-tier exemplars). [ev: corpus B796]

**Routing seam (DUX1):** `DashboardDispatch` is `package-private final` (`DashboardDispatch.java:30`); `route()` returns a sealed `RouteAction` hierarchy (`:41-43`); servlet (`BDashboardServlet.java:91-102,132-153`) is a thin `instanceof` adapter. `DashboardDispatchTest`: 14 `@Test`, 0 Baja imports, 0 station needed. [ev: corpus B796]

**DUX2 anti-pattern (same module):** `DashboardReader.java:66` is `public final` but impure — 15+ `javax.baja.*` imports (`:6-20`); `buildEquipmentResponse(BComponent)` takes a live component (`:143`). The exemplar exposes both seams side by side. [ev: corpus B796]

**Five DWS1 gates scored on real code** (line numbers at the B796 snapshot, `<client-path>/site-b` 4f5f1c7; the current client source has moved, e.g. gate 5 is `:301-319` at a109249):

| # | Gate | Status | File:line |
|---|---|---|---|
| 1 | `checkCanWrite` first — `OPERATOR_WRITE` fail-closed (no-user / exception → deny) | ✅ met | `BDashboardServlet.java:198`; `DashboardRbacHelper.java:33,40-46,55-61,98,100-104` |
| 2 | `X-Requested-With` guard inside pure `route()` | ✅ met | `DashboardDispatch.java:123-126` (POST), `:144-147` (/api GET) |
| 3 | ORD pinned under `SERVICE_ORD` + traversal reject | ✅ met | `BDashboardServlet.java:222-223,241,247-248` |
| 4 | per-Ord lock → HTTP **423** on contention | ❌ REQUIRED-but-absent → issue #49 | no 423/lock in `BDashboardServlet.java` (grep 0 hits) [ev: corpus B763] |
| 5 | audit fire-and-forget; failure never fails the write | ✅ met | `BDashboardServlet.java:286-301` |

- Static assets in `src/rc/`; gradle copies `src/rc→rc/`; served via `getClassLoader().getResourceAsStream("rc/"+path)`.
- **Third-party browser JS library embedding recipe (three.js, Chart.js, D3, etc.):** a pre-built single-file bundle (`index.html` or `library.min.js`) runs entirely in the BROWSER — no Compact3 profile, no JVM signing constraint — which is why it "just works" without a Java compile step. (Contrast with a Java library added to the Niagara JVM, which carries Compact3/signing constraints; that path is the separate third-party-library-integration retro.) Embedding: (1) place the bundle under `src/rc/` as-is — no compile step; (2) gradle's default `src/rc → rc/` copy includes it in the jar; (3) the servlet serves it via `getClassLoader().getResourceAsStream("rc/"+relativePath)` with a traversal guard. Large bundles compress well: a 2.73MB three.js SPA → 1.63MB ux jar (ratio ≈ 0.60). Reference any asset from the SPA using the absolute `/<prefix>/...` path at runtime. `[ev: corpus B1015 §1015.2, §1015.4]` **Refinement for a library the SPA consumes (not a whole pre-built app):** vendor it as separate pinned files in `rc/vendor/<lib>-<version>.min.js` + LICENSE, loaded with `?v=` — never pasted inline into `index.html`, never fetched from a CDN at runtime; record deprecated builds with a migration note. Rule + vetted picks: `frontend-standard.md` § Vendored libraries / § Vendor catalog. `[ev: retro dashboard-frontend-standard Δ14]`
- **A cosmetic WARN on a large pre-built library file does NOT fail the gate:** the ux jar carrying a 2.73MB SPA `index.html` was "rc-scan clean but 1 cosmetic WARN" and `verify-module.sh` still reported ALL PASS (17 passed, 0 failed, 3 warned); the block does not name the check, and `rc-scan.sh` has no file-size check [INFER: an inline `<script>` over 300 lines raises its `inline-block-size` WARN]. The WARN is informational, identical in kind to the existing `phantom-dep` and `ord-literal` benign WARNs. Only a FAIL changes the exit code and blocks the gate. `[ev: corpus B1015 §1015.4]`
- **After a three.js major bump, compare a before/after render and recalibrate `envScale`:** the lighting constants
  are calibrated against one release; r187 rendered 4-8% brighter than r185 with `envScale` tuned for r185 (a single
  data point; no tool is added for it). Render the same view of the old and the new build, compare them by eye or by a
  mean-luminance figure, and re-tune `envScale` before the bump ships. `[ev: issue #945]` (retro R17 ΔD8)
- **When the ux module serves a pre-built static bundle from `src/rc/`, remove `com.tridium.niagara-grunt` and `gruntBuild` from `<mod>-ux.gradle.kts` entirely:** minimal deps are `web-rt` + `project(":…-rt")` + `compileOnly servlet-api`. A leftover `niagara-grunt` dep on a static-serving module adds a phantom node dependency (requires `nodeHome`) and a no-op build step on every compile [INFER]. Grunt is only needed when the module AUTHORS its own AMD/requirejs JS for a bajaux type-extension (see JS build strategy below). `[ev: corpus B1015 §1015.2]`

- **MinimalDash dependency example**: both `-rt` and `-ux` declare `nre(":nre")` and `api(":baja")`.
  The servlet in `-ux` also uses `api(":web-rt")`, `api(project(":MinimalDash-rt"))` for the facade and
  `compileOnly("javax.servlet:javax.servlet-api:3.1.0")`. Check versions against the target distribution;
  these are [fixture Gradle files](../fixtures/MinimalDash/MinimalDash/), not universal pins.

### JS build strategy — grunt vs. no grunt `[ev: corpus B957 §957.3, §957.6, B1015 §1015.2]`

| Scenario | Gradle plugin | What ships in `rc/` |
|----------|---------------|---------------------|
| **bajaux `@AgentOn` view with custom AMD modules** (B957) | keep `com.tridium.niagara-grunt` + `GruntBuildTask { tasks("babel:dist","copy:dist","requirejs") }` + `BJsBuild` singleton | `*.built.min.js` (minified AMD bundle) |
| **servlet-SPA with a pre-built single-file bundle** (three.js, Chart.js, etc.) | remove `niagara-grunt` entirely; static `src/rc/` copy only | `index.html` or `library.min.js` as-is |
| **module with BOTH a bajaux type-extension AND a servlet-SPA** | keep grunt for the bajaux profile; the servlet-SPA profile stays grunt-free | both |

The decision pivots on whether the module **authors its own AMD modules** (grunt needed) or simply **embeds a pre-built bundle** (grunt must be removed).

Developing a grunt-built module without rebuilding the jar for every JS edit (moduledev mode), and serving its
unminified sources to the browser debugger (webdev mode, keyed by the `BJsBuild` webdev ID): `types/wb-widgets.md`
§ Edit-and-reload without rebuilding the jar. Laboratory station only. A raw-`rc/` servlet-SPA previews with
`dashboard-preview` instead (`SOURCES.md` § Tools).

Whether a NEW SPA should use a framework build at all (plain classic scripts vs. Vite + TypeScript built outside gradle with `build.target` = the panel engine; no Spring Boot on a JACE; framework stacks belong to off-station viewers) is decided in `frontend-standard.md` § Technology choices. `[ev: retro dashboard-frontend-standard Δ12]`

### Static serving — a pre-compressed twin for a large bundle `[ev: retro kit-gzip-bundle-writer-briefs Δ2]`
A bundled SPA served plain is slow through a site tunnel: an 832 KB `dist/app.js` delayed the whole page, and
its gzip twin is 241 KB. The servlet does not compress on the fly, so the bundle step writes the twin and the
static handler picks it.
- **The bundle step writes `dist/app.js.gz` and `dist/app.css.gz` next to the plain files, deterministically:**
  Node's `zlib.gzipSync(buf, { level: constants.Z_BEST_COMPRESSION })` writes no timestamp, so the same input
  gives the same bytes and a bundle manifest of hashes stays stable (the shell form is `gzip -n -9`). Keep the
  plain file too: a client that does not accept gzip gets it.
- **The static handler serves the twin only when the request accepts it:** a pure helper (the exemplar's
  `GzipVariant.of(path, acceptEncoding)`) returns the `.gz` path for the listed bundle files when
  `Accept-Encoding` names `gzip` with no `q` or `q > 0` (RFC 9110 §12.5.3), else null. With the twin, set
  `Content-Encoding: gzip` (a twin missing from the jar falls back to the plain file) and keep the Content-Type of the PLAIN file (`application/javascript`, never
  `application/gzip`). Set `Vary: Accept-Encoding` on every response of a file that has a twin, the plain one
  included, so a cache never hands the gzip bytes to a client that did not ask. Unit-test the helper (gzip,
  `gzip;q=0`, absent header, a path with no twin).
- **Header logic is unit-tested without the servlet API, through two small interfaces:** keep the Cache-Control,
  Content-Encoding and Vary logic in a pure helper that takes `n4kit.http.HttpRequestView` and
  `n4kit.http.HttpResponseSink` (the method names are the servlet's: `getHeader`, `setStatus`, `setHeader`,
  `addHeader`, `setContentType`); the `StaticHandler` servlet only adapts its request and response to them, one line
  per method. The kit ships `n4kit.http.HttpRecorder`, one object that is both, with no `javax.servlet` import:
  `HttpRecorder r = HttpRecorder.get("/rc/dist/app.js").withHeader("Accept-Encoding", "gzip"); apply(r, r, path);`
  then `r.status()`, `r.header("Vary")`, `r.headers(name)`, `r.contentType()`. `run-pure-test.sh` puts it on the
  javac source path, so no copy goes into the module. Code that takes `HttpServletResponse` directly cannot use it:
  that is the pattern to adopt, not a stub of the servlet. `[ev: issue #944]` (retro R17 ΔD7)
- **Enforced:** `report-module` row `bundle-gzip` WARNs a `-ux` part whose `src/rc/dist/` holds a `*.js` over
  300 KB with no `<name>.gz` next to it (a `.js.map` is not checked), one PASS row otherwise; a part with no
  `src/rc/dist/` gets no row. The row is advisory and never fails the report.
- Exemplar (a client dashboard, `-ux`): `GzipVariant.java` + `StaticHandler.java` (twin lookup, then
  `Content-Encoding` and `Vary`), and `webtest/tools/bundle.mjs` (gzip after the esbuild step, both twins listed
  in the manifest outputs).

- Frontend: ES5 + `fetch`, REST poll. **Every fetch (reads too) sends `X-Requested-With`** or the guard 302s it → page loads but data shows "--". Use ABSOLUTE `/<prefix>/...` URLs (relative break without a trailing slash). Write via `POST /api/setpoint {ord,value}`.
  > **BOX/WebSocket push-burst rate-limit (context for live-data choice):** a browser `subscriberMixIn` / `ProxyBroker.subscribeOp` subscription goes through a `BrokerPoller` with a 2000 ms server-side rate-limit — push bursts are batched, not per-change. High-frequency slots (1 Hz control tick) are throttled to one push burst per 2 s over BOX/WebSocket. A REST-poll at 5 s is therefore equivalent in effective latency for a slow-moving dashboard; the extra BOX complexity (session management, `ssession` lifecycle) is worth it only when sub-2 s latency actually matters and a bajaux `@AgentOn` context is already in use. `[ev: corpus B512 §512.4]`

- **Dashboard live view = REST-poll on a ~5s interval (not WebSocket/Fox):** the deliberate ModuleB pattern is an HTTP re-fetch at ~5 s (self-scheduled with `setTimeout` after each poll settles, not `setInterval` — see § Poll loop reliability); no BOX/Fox subscription is required (a page that wants one boots BajaScript — § Reading the station directly with BajaScript). Use WebSocket only when sub-second latency or high point-count actually requires it and a bajaux `@AgentOn` context already exists. `[ev: retro apillm-headless-servlet-rt-4.14-deltas Δ12]` `[ev: corpus B1064 ModuleB REST-poll 5s]`
- **Live-view dual-path servlet recipe (root → HTML viewer, /out → JSON API):** a single `BWebServlet` can serve both — `doGet(WebOp)` checks `pathInfo`: null or `/` → build and write a self-contained HTML page that polls its own `/out` JSON endpoint via ES5 `XMLHttpRequest` (`withCredentials=true`, same-origin) on a ~5 s interval and re-renders a table (no CDN, no `-ux` module required); `/out` → write the JSON API response. This is the concrete "browser live view from a servlet" pattern for a headless `-rt` module without a `-ux` profile. `[ev: retro apillm-headless-servlet-rt-4.14-deltas Δ14]`

### Poll loop reliability (every network call, every poll, every recovery)
- **Every network call has a timeout — one helper, used everywhere:** a single `fetchT(url, opts, ms)` (an `AbortController` + `setTimeout`, e.g. 8 s for reads) is the only caller of `fetch` (it is the `apiFetch` of `frontend-standard.md` § 5); reads, writes and watchdog probes all go through it, and a timeout counts as a failure. A `fetch` without a timeout never fails on a hung connection, so no failure-driven logic ever runs. Enforced: `rc-scan.sh` check `fetch-no-signal` WARNs a `fetch(` whose arguments (or the 3 lines before it — the helper idiom) carry no `signal`. `[ev: retro dashboard-frontend-reliability-rules Δ1]`
- **No overlapping polls — self-schedule, never `setInterval(asyncFn)`:** schedule the next poll with `setTimeout` only after the current one settles (success, failure or timeout), plus an `inFlight` guard; with the `fetchT` timeout this bounds each poll cycle. A fixed `setInterval` over an async poll piles new requests behind a hung one [INFER: hung requests also hold the browser's per-host HTTP/1.1 connection slots, starving later polls and the watchdog probe]. Enforced: `rc-scan.sh` check `setinterval-async` WARNs `setInterval(async …` and `setInterval(<name>` where `<name>` is an `async function` / `= async` const, or a function that starts a `.then` or `fetch(`, in the same file. `[ev: retro dashboard-frontend-reliability-rules Δ2]`
- **One timing config object:** `pollMs`, `fetchTimeoutMs` and the watchdog windows live in one object (`config.js`); every threshold is expressed in TIME and derived from it (`Math.ceil(30000 / pollMs)`), never a bare constant whose comment assumes another constant's value ("6 ≈ 30 s at 5 s/poll"). `[ev: retro dashboard-frontend-reliability-rules Δ8]`
- **Checklist — a kiosk/HMI dashboard must survive a station restart without human action; the watchdog keys on time since the last SUCCESS, not on a count of failures:** a poll loop that only marks data stale on error (`data.forEach(d => d.st = "stale"); paint("error");`) never recovers once the underlying web session dies — a station restart kills the session, and a fixed HMI panel (no browser chrome, no manual refresh) shows dead values until someone power-cycles it (ModuleB-ux's own gap, 2.4.2 → 2.4.3). `[ev: retro panccadia-defrost-sequencing-hmi-reload-deltas Δ1]` The recovery is a watchdog on `lastOkAt` (set only by a successful, validated poll): once `now − lastOkAt` exceeds the recovery window, probe the same origin through `fetchT` and call `location.reload()` (a fresh session, not the stale one) only when the probe returns the APP marker (the data API answers parseable JSON), never on any 200 (a login or error page is also a 200); after a hard ceiling without success (e.g. 10 min) reload unconditionally. A consecutive-failure counter is NOT sufficient: a hung request neither fails nor succeeds, so the counter never advances — one deployed counter-based watchdog recovered ten restarts and froze on the eleventh. `[ev: retro dashboard-frontend-reliability-rules Δ3]` Kit coverage: `toolbelt/lint-spa-poll-no-recovery.sh` WARNs on a poll loop with a catch and no `location.reload(`/`location.href` recovery anywhere in the file, AND on one whose recovery is not keyed on a `lastOk*` timestamp set from a clock and compared (the failure-count or reload-on-error shape). It FAILs a poll whose catch path swallows the failure and falls through to an unconditional `lastOk*` stamp (the failed poll is stamped as a success, so this watchdog never sees it) `[ev: issue #895]`. Stamp `lastOk*` only on the validated success path (inside the try or the then-handler), or rethrow/return from the catch. The catch exits only when its own handler throws, returns or (a concise arrow) hands back `Promise.reject(..)`; a throw or return inside a callback the handler passes on (`list.forEach(i => { return; })`) does not exit it, and a stamp behind `if`/`?:`/`&&`/`||` or at another brace depth is not the shape `[ev: issue #966]`.
- **Fail-visible read path — gate on status AND type; an unlinked or absent point renders "unknown", never a default meaning:** a boolean point is trusted only when `p.st === "ok" && typeof p.v === "boolean"` (numbers likewise); a missing `st` is NOT "ok" (`st = p.st || "ok"` is the anti-pattern). Otherwise render an explicit unknown/degraded state (e.g. a "no data" chip, "Phase --"), additive to — never replacing — a real alarm from a sibling flag. On the rt side, a new link-in indicator slot must itself be fail-visible when unlinked: default its status to null/stale so the reader's existing "no data" path renders, or add an explicit "linked?" probe the dashboard shows; a facade default must equal the SAFE/fallback state, not an arbitrary type default (an ok/`false` default makes a missing commissioning link look like a healthy "no", and an unlinked phase flag look like "phase 2 active"). This is the read-path half of the fail-closed doctrine (RBAC + kiosk recovery are the write/session halves); an unlinked indicator target is a commissioning FAIL row, not a WARN. `[ev: retro comppan-fase2-amps-alarms Δ5]` `[ev: retro comppan-auto-lock-indicator Δ3]`
- **A device placeholder for "no reading" is shown as "Sin sensor", never as a measurement:** some devices send `0.0`
  (or another fixed value) when nothing is wired. Declare the exact placeholder pair per device type (e.g. `0.0` for
  both temperature channels), compare against that exact pair only, and render "Sin sensor" instead of the number. A
  chart of such a series becomes a one-line note, not a flat line. One value is not a placeholder: a lone `0.0` is a
  real reading. `[ev: issue #897]` (retro R7 ΔK7)
- **A write must not leave its sibling fields broken — check "form after pulse" in the browser:** a write or pulse
  that takes the per-equipment lock makes the next poll of that equipment wait or fail, and a page that marks every
  field of the form with the transport error leaves the operator a form that looks broken until the next good poll.
  After each write or pulse in a browser check, assert that the other fields of the same form show their values
  again within one poll (`pollMs`) and that no field kept the transport-error state. `[ev: issue #986]`
  `[ev: retro client-e-dashboard-live-check Δ8]`

- **A lost session is an ended session, not a parse error; the shared fetch helper tells them apart:** a station
  whose session is no longer valid answers the login HTML page instead of data, so every JSON fetch fails at once with
  `SyntaxError: Unexpected token '<', "<!DOCTYPE ..."` while the pollers keep retrying and the console fills up until
  the app jumps to login. A network outage reads `Failed to fetch`, never HTML. In `fetchT` (the only caller of
  `fetch`), a response that was `redirected` to a `/login` URL, or has a `text/html` content type where JSON was
  expected, throws `SessionEnded`, never a parse error. The first one runs `endSession()` once (a latch): stop every
  poller and timer (the poll loops, the watchdog of the checklist above, the open-view refresher), no retry, show one
  plain message in the module's language («the session ended; sign in again») and go to login once. `[ev: issue #1362]`
- **A lazy-loaded chunk that fails with an HTML MIME type is the same state:** `Expected a JavaScript-or-Wasm module
  script but the server responded with a MIME type of "text/html"` means the station answered the login page for the
  chunk, so the 3D view shows the session message through `endSession()`, never «could not show the 3D model». Match
  `text/html` in the import error; any other import failure keeps the broken-3D-model message. The wording of the
  error differs between browsers `[INFER]`. `[ev: issue #1362]`
- **Two stations on one host name share one session cookie, so a tunnel can end a session:** Niagara's cookie is
  `JSESSIONID; Path=/` with no `Domain` (a 4.15 station's `Set-Cookie`, `[CERT-live]`), and a browser scopes cookies
  by host, not by port. `https://localhost:<portA>` and `https://localhost:<portB>` (SSH tunnels, a local test
  station) then share one cookie: a sign-in to one replaces the other's session, and the other answers the login page
  on its next request. `[INFER]`: it matches the pattern, not yet reproduced. For tunnels and local tests never open
  two stations under the same host name with different ports in one browser profile: use `localhost` for one and
  `127.0.0.1` for the other, or separate browser profiles. `[ev: issue #1362]`
- **Test the session loss with a mocked fetch:** a mocked fetch that answers the login HTML stops every poller after
  one failure and leaves a single message; a second failing call after that adds no message and no request.
  `toolbelt/lint-spa-poll-no-recovery.sh` WARNs a file that calls `fetch(` and `.json(` and tests neither
  `redirected` nor a content type nor `text/html`. `[ev: issue #1362]`
  The scaffold's dashboard carries the pattern: `services/api.js` throws an error with `sessionEnded` set,
  `store.js` runs `endSession()` once (clears the poll timer, publishes one message, goes to `cfg.loginUrl`), and
  `srcTest/rc/spec/<Module>SessionSpec.js` (node, mocked fetch) pins it, with a network failure and an HTTP error
  staying ordinary errors. `api.isSessionImportError(e)` is the `text/html` match for a lazy chunk's import error;
  its catch calls `store.endSession()`. `[ev: issue #1362]`
- **Measured, not only linted:** `toolbelt/frontend-budget.sh <ux-rc-dir>` runs the page against a fake clock
  and station, and fails over budget on requests a minute (visible, hidden), overlapping reads, `setInterval` polls
  and leaked subscriptions; the MinimalDash fixture passes it on the kit defaults. A module that polls faster on
  purpose records its numbers in `src/rc/frontend-budget.json`. `[ev: issue #1578]`

### Open detail view — what refreshes while it is open `[ev: issue #1356]`
- **A chart queried once on open goes stale in minutes:** live tiles follow each snapshot, but a history chart fetched
  only when the view opened hid the new 1-minute records behind a fixed 24 h window. The open view re-queries its
  history charts on a timer, **30 s** by default, under three rules: it runs only while that view is open and
  `document.hidden` is false, never two requests in flight (`inFlight` guard, next run scheduled after the last one
  settles, as in § Poll loop reliability), and no query on another view. Leaving the view or hiding the tab cancels
  the timer; coming back runs one query at once, then the timer resumes. `[ev: issue #1356]`
- **Offer a range choice, 1 h / 6 h / 24 h, and validate it on the server:** the servlet holds the allow-list of
  ranges and answers any other value with a plain 400 message; the SPA never builds a start or end time that the
  server then trusts. The scaffold's `ux/route/HistoryRange.java` is that allow-list (an exact match on `1h`, `6h`,
  `24h`, no trimming; `millis(key)` is the length or `REJECTED`, `badRequestText()` the 400 text) and
  `HistoryRangeTest` pins it; a route that reads a history copies its use. `[ev: issue #1356]`
- **Alarm `msgText` is formatted before it reaches the browser:** run it through `BFormat` against the
  `BAlarmRecord`, as the alarm console does, so a list never shows a raw `%alarmData.sourceName%` pattern. Send the
  raw text only if formatting fails (a bad pattern must not drop the alarm). `[ev: issue #1356]`
- **A field the equipment type never has is hidden, not shown as «unlinked»:** a key that is null by design differs
  from an unlinked slot. The type's field list (server side) says which keys exist for it; a key outside it draws
  nothing, a key inside it with no link draws the unlinked state (§ Poll loop reliability, fail-visible read path).
  `[ev: issue #1356]`
- **The linked/writable structure refreshes too, not only the values:** the view loads once, when it opens, which
  fields are linked to a source point and which are writable, with their limits. A link made in Workbench while the
  view stayed open then kept saying «not linked» until the operator closed and reopened it. Refresh the structure on
  the same 30 s refresher as the charts, under the same three rules, and re-render only the fields whose
  linked/writable state or limits changed (a repaint of the whole form breaks a field being edited). Also refresh it
  once after any write answered `not-linked` or `not-writable-source`. Test: a field that goes from unlinked to
  linked between two refreshes renders as linked without reopening the view. `[ev: issue #1363]`
- `toolbelt/rc-scan.sh` WARNs `history-no-refresh`: a history query (a `fetch(` of a history URL, or a call of a
  function named `*History*`) in a file with no `setInterval`, `setTimeout`, `visibilitychange` or `hidden`; a timer in
  another file hides it. `[ev: issue #1356]`

## Critical-write step-up auth `[ev: corpus B803]`
- Niagara ships NO core credential step-up — `Flags.CONFIRM_REQUIRED` is a UX-only confirm; the `electronicSignature` module is the only true sign-before-invoke. Step-up is MODULE-level code. `[ev: corpus B803]`
- **What step-up does not give: it is not an electronic signature.** It re-verifies the user and records nothing else.
  The pattern above has no reason or meaning field, no full name of the signer in the record and no second signer.
  The `electronicSignature` add-on adds a mandatory reason
  (`niagara-help/docs-text/docEsignature.txt:649`, `:774`), a single or dual signature with remote approval of the
  second (`:150-162`, `:684-690`) and a secured history whose record names the signers `[CERT-doc]`. A site that
  needs those uses the add-on or a module feature designed for them. This card lists what is and is not recorded; it
  says nothing on compliance with any norm. `[INFER]` `[ev: corpus B1471 §1471.5, §1471.2, §1471.8 row L8]`
- A mutating `-ux` endpoint whose target is a CRITICAL control adds, ON TOP of the B763 five gates: (1) a SERVER-SIDE criticality allowlist of target ORDs/actions that REQUIRE step-up (never client-decided); (2) re-verify the session user through their auth scheme SERVER-SIDE; (3) issue a fresh short-TTL step-up TOKEN (2–5 min) bound to `(sessionId + user + target ORD + purpose)`, checked server-side on the write — NEVER client-only. `[ev: corpus B803]`
- SAML/SSO caveat: a SAML user cannot be re-verified server-side mid-session (the browser→IdP redirect hierarchy is [CERT]; the "no in-request re-verify" runtime block is [INFER], B803-G1 pending a live-station confirm) — either reject with "re-login required" or trust the session + a short TTL. `[ev: corpus B803]`
- CSRF: verify the REAL token `x-niagara-csrfToken` (double-submit against the session token), not
  `X-Requested-With` alone. `[ev: corpus B803]` The documented call is `CsrfUtil.verifyCsrfToken(req)`: it reads the
  header first, else the `csrfToken` parameter (which consumes a form body), and throws `CsrfException` on a missing
  or wrong token. Use it as the alternative to a module-made token; the copy-ready `doPost` is
  `types/servlet-write.md`. `[CERT-doc]` `devguide security/csrfProtection.txt:102-110`; `[CERT]` web-rt
  `CsrfUtil.java:31,95-96`. `[ev: retro client-e-dashboard-live-check Δ21]`
- **`WebService.sameSite` is the baseline layer under `X-Requested-With` + `Origin` + the token:** it defaults to Lax
  (`BWebService.java:242-244`, `BSameSiteEnum.lax`). Add "`WebService.sameSite` stays Lax or Strict" to the
  commissioning check. `[ev: retro client-e-dashboard-live-check Δ20]`
- **Write confirmation contract — the server echoes what it stored, the client shows it, and authorized users can see recent changes:** every write endpoint answers `{ok, value, reason}` with the value ACTUALLY stored (after coercion/clamping), never a bare 200; the client checks `ok`, shows a per-field result (pending → confirmed / rejected), applies the echoed value and marks it confirmed; a rejected value is shown as rejected with its reason, never silently reverted by the next poll (a write without a confirmed read-back is a guess shown to the operator as a fact). The same written values feed a "recent changes" view (last N writes, filterable by entity/user) visible to authorized users; that view reads the server-side audit store, never the browser's local state. The audit record itself (user, ord, old, new, source, time; bounded store) is [`security.md` § 1.3 Servlet write audit](security.md). `[ev: retro dashboard-frontend-standard Δ7]` `[ev: retro servlet-write-audit Δ3]`
- **Never `disabled` the control that opens an auth/write gate:** a disabled button dispatches no click, so a capture-phase login gate never runs and the operator sees a dead button (a disabled "save" kept the login modal from ever opening). Mark it instead (a class plus `aria-disabled="true"`) and route its click to the gate. Enforced: `rc-scan.sh` check `disabled-gate` WARNs `.disabled = <not false>`, `setAttribute("disabled"` or a `disabled` attribute on a button/input/select/textarea in a file that mentions a login/auth/step-up gate. `[ev: retro dashboard-frontend-reliability-rules Δ7]` `[ev: retro panccadia-persistent-config-hoa Δ4]`
- The per-Ord write lock / HTTP 423 for a critical write is tracked as the client gate-4 gap (issue #49, § Reference exemplar, DWS1 gate 4). `[ev: corpus B763]`
- OPEN (requires-execution): **B803-G1** (confirm the live SAML mid-session re-auth block on a station) and **B803-G2** (whether gauth's `BPasswordCache.validate` accepts a TOTP token mid-session). `[ev: corpus B803]`

## The module ships its own login `[ev: issue #847]`
A dashboard is the first page its users see, so it carries the sign-in page too. The `-rt` part holds a
`BLoginTemplate` subclass (`B<Mod>LoginTemplate`, `com.<vendor>.<Mod>.login`), not a separate login module: the
station selects it through `Services/WebService.loginTemplate`. Proven live on a 4.14 lab station (2026-11-23): the
template was selected on a station with no custom login, kept on one that had its own, and a sign-in landed on the
dashboard. `scaffold-module.sh --type dashboard` emits it all (below); nothing else in this section is hand work.
`lint-structure.sh` L18 FAILs a `BLoginTemplate` subclass outside a dashboard `-rt` (the `-rt` that holds a
`BWebServlet` or whose `<module>-ux` does): a separate `<X>Login` module is the retired design, and one copied from an
older sibling built and shipped unseen `[ev: issue #1120]`. A dashboard on Niagara's stock login (a servlet, no
template) is not flagged. Porting from a sibling: take `templates/dashboard-login`
(`scaffold-module.sh --type dashboard`), not its old login module.
- **The rules are shared, not copied (`kitCommon`, issue #1572).** The scaffold emits `<group>/kitCommon` beside the
  module's root (a library module, `templates/kit-common`) and the `-rt` gradle file has `api(project(":kitCommon-rt"))`.
  The login's decisions live there as Baja-free cores: `LoginScreen` (which first screen), `SafePaths` (the redirect
  target and the asset path check). `SchemeChoice`, `LoginRedirect` and `LoginAssets` are thin adapters that call them.
  A fix is then a change of the shared part and its version (`KitCommon.VERSION`, its changelog and upgrade note), not an
  edit of every module's copy. A module built from an older template carries its own copy of these rules:
  `toolbelt/template-drift.sh <module-root>` names the kit fixes it lacks (BUILD-LOOP.md, the sibling-copy rule).
- **What the template does.** Niagara calls `write(req, resp)` for `/prelogin` and `/login` (content type already set)
  and `resourceToOrd(path)` for every `/login/<path>` file.
  - **Origin URI:** every rendering points the post-login redirect at the dashboard (`LoginRedirect`: a page of
    the dashboard is kept, anything else becomes its home), and `NiagaraAuthenticator` redirects there after the
    password checks out. With a web session the target is its `originURI`; without one it is the
    `niagara_origin_uri` cookie, which `LoginSupport.getOriginUri` reads when the session has none, so an anonymous
    hit on the login page creates no session. Only a station-relative path is ever stored, so the redirect cannot
    leave the station. The path is the `-ux` servlet's mount (`getServletName()`, the lower-cased module name):
    change both together.
  - **Assets from the jar:** CSS, JS, images and fonts sit in `-rt` `src/rc/<mod>-login/` (the `-rt` gradle file
    copies only that directory into `rc/`, so it never collides with the `-ux` part's own `rc/`) and are served
    through `resourceToOrd` as `module://<Mod>/rc/<mod>-login/...`; any other path maps to Niagara's own login
    files. Asset paths are normalised before lookup: a path with `..`, a backslash, a `%` or a leading `//` maps to
    a file that does not exist (`LoginAssets.REJECTED`) on either branch. No remote URL or font: a JACE may have no
    internet. `LoginFileServlet` serves only css/js/png/svg/gif/jpg/jpeg/txt/ico, and only `module://` ORDs.
  - **Fallback:** a screen the page cannot draw is left to Niagara's own template
    (`BDefaultLoginTemplate.INSTANCE.write(req, resp)`): a station with the two-factor scheme or any scheme that is
    not digest (the stock login handles those accounts), and a network (LDAP/AD) user's expiry notice, which is
    OK-only. A missing user name draws the first screen.
  - **The screen does not depend on the user name.** `SchemeChoice` decides from the station's configured schemes
    (`BAuthenticationService.getSupportedSchemes()`), never from a lookup of the requested user: when every scheme is
    digest, every user name gets the custom password page; when another scheme is configured (LDAP, single sign-on,
    two-factor) or the list cannot be read, every user name gets Niagara's own page. An unknown name and a known
    one therefore see the same screen. The custom page runs SCRAM and then goes to `/j_security_check/` without
    posting the password (`login.js`, `wireLogin`), which only a digest scheme answers, so it is never shown on a
    station where an account may use another scheme. To have the custom page on such a station, keep every account on
    digest and remove the other schemes, or set `applyLogin` false and clear `Services/WebService.loginTemplate`
    (Rollback below). The same note is in `templates/dashboard-login/README.md`.
  - **A forced password change needs https.** On a request that is not secure (`req.isSecure()`) the forced-change
    screen is a notice, "Changing a password needs a secure connection (https)", with no form and no password field,
    and `login.js` refuses to submit the form on a page that was not loaded over `https:`. Where TLS ends at a proxy
    and the station sees plain http, the change is refused too. Niagara's own
    `requireHttpsForPasswords` setting is checked by the authenticator as before.
  - **No login token on the forms.** Niagara's login forms (`preLoginFormN4.vm`, `digestLoginFormN4.vm`,
    `passwordResetFormN4.vm`, `passwordExpirationFormN4.vm`), `/login`, `/prelogin` and `/j_security_check` carry and
    check no request token: the stock token (`CsrfProtectedFilter`, the session's `csrfToken`) belongs to an
    authenticated session and is mapped only to `/logout`, `/file/*` and `/rpc/*`. The template keeps the stock form
    contract and adds none; do not add a hidden token field that no server code reads.
  - **SCRAM stays:** the password never posts in clear. The page loads `/login/core/auth.min.js`, runs
    `ScramShaClient`, then goes to `/j_security_check/` whatever the outcome (the server decides). The forced
    password change posts only the base64 of the new password as `resetToken` (the new-password fields have no
    `name`), and the expiry screen posts `yes-reset` / `no-reset`. The field names, ids and form targets are
    Niagara's contract (`preLoginFormN4.vm`, `digestLoginFormN4.vm`, `passwordResetFormN4.vm`,
    `passwordExpirationFormN4.vm`): restyle the markup and CSS, never those.
- **Activation rule (the service's `stationStarted`).** `B<Mod>Service` calls `LoginActivator.apply(getApplyLogin())`
  once all components started, so `WebService` exists. The pure `LoginActivation.decide` answers, on the slot's
  `module:Type` text:
  - `applyLogin` false: `OFF`, nothing is touched whatever the slot holds;
  - the slot already names our template: `ALREADY`, no write and no save at every start;
  - the slot is empty (`null`), the stock `web:DefaultLoginTemplate`, or a retired type of this module (listed in
    `LoginActivation.RETIRED`: add a template's spec there in the change that renames or removes it): `SET`;
  - any other type: `KEEP_CUSTOM`, never overwritten and logged as a WARNING that names it.
  The boolean slot `applyLogin` (default `true`) is the switch. After a `SET` the service saves the station (the
  station's own `save` action, scheduled a few seconds after the start sequence, as the dashboard's writes do), so
  the template survives a restart. A service dropped into a running station does nothing until the next start. The
  activator never throws: a failure is logged and the station keeps starting. That includes an `Error`: the first
  use of the template type runs its class initializer, and a type that fails to load (`INSTANCE` after `TYPE`, a
  `web-rt` class that is missing) throws `ExceptionInInitializerError` or `NoClassDefFoundError`, which `catch
  (Exception)` does not see. `LoginActivation.guarded` (pure, pinned by `LoginActivationTest`) catches `Throwable` in
  the activator and in the service's save scheduling, logs it as a WARNING and leaves the login as it was; only a
  `VirtualMachineError` is rethrown. Nothing in request handling (`write`, `LoginRequest`) catches more than before.
- **Rollback:** set `applyLogin` to false AND clear `Services/WebService.loginTemplate` (the slot stays set
  otherwise, and a false switch leaves it alone); the station then shows Niagara's own page. **Remove the module only
  after the slot no longer names its type:** with the slot still set, `/login` answers HTTP 500 for everyone (Niagara
  cannot load the type), and the way back is to clear the slot from Workbench. `LoginActivation`
  treats a retired type of the same module as replaceable for the same reason, so a rename heals itself at the next
  start.
- **What the scaffold emits** (`-rt`, dashboard only; the module map's `login` row lists every file): the template
  with `static INSTANCE` declared BEFORE `TYPE`; `LoginActivator`, `LoginRequest`, `B<Mod>Service` and the pure
  `login/model/` classes (`LoginActivation`, `LoginView`, `SchemeChoice`, `LoginRedirect`, `LoginAssets`, `LoginPage`,
  `Html`) each
  with its pure test, plus `TypeInitOrderTest`; a neutral card in `src/rc/<mod>-login/login.{css,js}` (no brand, no
  photo: restyle it); the `module-include.xml`, palette, lexicon and `web-rt` gradle lines. Drop the service under the
  station's `Services` from the palette. The login imports `com.tridium.web.*` classes (the session, `LoginSupport`,
  `BDefaultLoginTemplate`): there is no `javax.baja` equal, so `lint-private-api-import` WARNs those lines; record them
  in the module README and pin the `web-rt` `vendorVersion` floor to the release you tested on.
- **INSTANCE before TYPE:** `Sys.loadType` reads a type's static `INSTANCE`. A `@NiagaraType` class that declares it
  after `TYPE` (the line Slot-o-Matic writes) fails to load on a station, `INSTANCE field is null; insure getType()
  comes last`, while the pure tests, the build and `verify-module` all pass. The scaffold's source has no region
  before the first `:slotomatic` run (a hand-written empty one breaks it, `METHODOLOGY.md` K15): after that first run
  check that the generated region sits BELOW the `INSTANCE` line (move the line up if not). `TypeInitOrderTest` reads
  `src/` (zero-Baja, so it runs under `run-pure-test.sh` from the `-rt` directory, not by reflection, which would need
  the Baja classpath) and fails when any class declares `INSTANCE` after `TYPE`.

## Concurrent sessions for one user — when a shared kiosk login is safe `[ev: corpus B1334]`
`BUser.allowConcurrentSessions` decides what a second login of the same user does to the first. The default is true
(`BUser.java:240`). `[ev: code BUser.java:240]`
- **true (default): sessions coexist.** Two browsers logged in as the kiosk user each have a session, with the same
  permissions and the same user in the audit. A shared kiosk login is not evicted by another login, and nothing tells the
  screens apart in the audit or in the session list.
- **false: the newest login wins.** When a session of that user authenticates, `SessionManager.checkConcurrentSession`
  invalidates the user's earlier session with the cause `CONCURRENT_SESSION` and keeps the new one
  (`SessionManager.java:223-237`, called from `setAuthenticated`, `:239-246`). Any later login of that name ends the
  kiosk: an operator who borrows the credentials, a second tab, a second display that reuses the user.
  `[ev: code com/tridium/session/SessionManager.java:223-246]`
- **Turning it off is itself a logout.** Setting the property to false invalidates the user's other sessions at once,
  except the session of whoever set it (`BUser.java:1057-1064`). `[ev: code BUser.java:1057-1064]`
- **When a shared kiosk login is safe:** one dedicated user per display, never a person's name and never shared by two
  displays; with `false` that guarantees one live session per display and makes a stray login visible as a logout,
  with `true` it lets a second display of the same user run beside the first. Give writes to a separate named user,
  so the audit names a person (recipe below, route 1). Whether a client that sends HTTP Basic on every request
  (a service user) creates a session each time, and so evicts the kiosk when the flag is false, has not been run
  `[INFER]` (B1278 lists it as an open check, `[ev: corpus B1278 §1278.5b]`).
- The Tridium panel-user recipe sets the flag to false for the display user `[ev: corpus B1334]`; the code reading
  above is why a second login by that user logs the display out.

## Session lifetime — the auto-logoff activity monitor `[ev: retro t9c-reference-gaps Δ1]`
Full derivation: corpus B1344 (idle timer from source), B1334 (panel-user recipe), B1315 (the gap). Official
pages: devguide `autoLogoff`, `autoLogoffWeb`, `autoLogoffWb`.
- **The server decides, not the page.** The idle timer is `NiagaraSuperSession.lastActivity`: remaining =
  period − (now − lastActivity); period −1 never expires; while any keep-alive token is held the full period
  is returned. [CERT] `organized/baja/baja/vineflower/com/tridium/session/NiagaraSuperSession.java:184-198`
- **The period is per user:** −1 when any session of the group has auto logoff disabled, there is no user,
  or `BUser.autoLogoffSettings.autoLogoffEnabled` is false; else `BUserService.defaultAutoLogoffPeriod` when
  `useDefaultAutoLogoffPeriod` is set, else the user's own `autoLogoffPeriod`. [CERT] same file `:217-244`.
  Defaults (enabled, use-default, 15 min): `[ev: corpus B1344 §1344.1]`.
- **Only user input counts as activity.** `activityMonitor.js` listens to `keypress`, `mousedown`,
  `touchstart`, `DOMMouseScroll`, `mousewheel` and POSTs `/timeout` (CSRF token required), which calls
  `resetSessionTimeout(offset)`. [CERT] `organized/web/web-rt/vineflower/rc/util/activityMonitor.js:125,128`;
  `organized/web/web-rt/vineflower/com/tridium/web/servlets/SessionTimeoutServlet.java:25-38`
- **A REST poll from a servlet-SPA does NOT keep the session alive** [INFER from CERT, B1315-G1 runtime half
  open]: no `BWebServlet`/box/oBIX path calls `resetSessionTimeout`; `UserActivityFilter` (which does) is mapped
  only on web-rt's `file` servlet. [CERT] `organized/web/web-rt/vineflower/javax/baja/web/filters/UserActivityFilter.java:20-22`
- **Recipe for an always-on dashboard** — pick one, in this order:
  1. Kiosk/HMI panel: a dedicated panel user with Auto Logoff Enabled = false and Allow Concurrent Sessions =
     false. `BUser.allowConcurrentSessions` defaults true, so a second login by the same user can evict the
     kiosk when it is false — use a separate user for the second-login (write) session. `[ev: corpus B1334]`
  2. A view that must stay live while open: load `/module/web/rc/util/activityMonitor.js` and pause it with
     `keepAlive()` → token → `release(token)` (bajaux: `activityMonitor.mixinKeepAlive(this)`). [CERT-doc]
     `niagara-help/versions/4.15.6.20/devguide-clean/autoLogoffWeb.txt:14-46,52-98`
  3. Every request to a module web app is activity: map `javax.baja.web.filters.UserActivityFilter` on the
     servlet in `WEB-INF/web.xml` — the doc calls this a fallback. [CERT-doc] `autoLogoffWeb.txt:128-142`
  **A poll is not activity, and the module must not make it one.** A raw `POST /timeout` (offset 0) from the poll
  loop would keep the session (it is the call `activityMonitor.js` makes), but it is an internal of the monitor and
  it defeats the site's logoff policy; the published keep-alive API is route 2. Contract question, so the doc wins:
  corpus B1344 §1344.4 lists the raw POST as a route `[INFER]`, while devguide `autoLogoffWeb.txt:35,112-125`
  publishes only `keepAlive()`/`release(token)`. `[ev: retro devguide415-r3-web-session-headers Δ1]`
- Route 3 is not "map the filter on the poll servlet" (the horizons-authoring-security retro's Δ1 proposal, rejected as a primary route): the only
  shipped mapping is web-rt's `file` servlet, by `<servlet-name>` (web-rt 4.14.0.162 `organized/web/web-rt/extracted/WEB-INF/web.xml:84-91`),
  and the doc says to use the filter only when the activity monitor cannot be used (`autoLogoffWeb.txt:130`). Keep
  it for a war-style module whose every request is user-driven. `[ev: retro devguide415-r2-web-ui-hmi Δ1]`
  `[ev: retro devguide415-horizons-authoring-security Δ1]`
- **4.15 adds an absolute logoff** counted from login that activity cannot reset (`UserService.absoluteLogoffEnabled`,
  default period 7 days, per-user `absoluteLogoffEnabled`); a 24/7 kiosk user needs both flags off or a planned
  weekly re-login. `[ev: corpus B1344 §1344.3]` [CERT-doc] `niagara-help/versions/4.15.6.20/guides-clean/StationSecurity/StationAutoLogoff-4CBC23A4.txt:15-23` "As of Niagara 4.15, the Absolute Logoff option"
  4.14 has no absolute logoff (not in the 4.14.0.162 decompile, corpus B1344 §1344.3); 4.13 not verified.
  `[ev: retro devguide415-r3-web-session-headers Δ2]` `[ev: retro devguide415-r2-security-tags-analytics Δ3]`
- **The SPA must survive a session that ends anyway** (absolute logoff, an admin's session invalidation, a
  station restart): on a 401 or a login-page redirect, stop the poll loop and show a re-login state, never a
  silent retry loop (same rule as § LAN browser access). `fetch`/XHR follow the redirect themselves and hand
  the poll a 200 HTML login page, so test `response.redirected` or a non-JSON `Content-Type`, not only the
  status code; otherwise every tick fails JSON parsing in exactly the silent loop this rule forbids. `[ev: retro devguide415-r2-security-tags-analytics Δ3]`
- **Kiosk panel user — commissioning checklist** (per display, 4.15.6.20 Touch guide): dedicated user; Auto
  Logoff Enabled = false (`Touch/SettingUpADisplayUser-EntsecInstall-4CB4BEC4.txt:24` "Under Auto Logoff Settings, remove the check mark"); Allow Concurrent
  Sessions = false (`Touch/UpdatingTheIntrusionDisplayUserEnts-5053926B.txt:23` "For Allow Concurrent Sessions, select false"); on 4.15 also Absolute Logoff
  off or a planned weekly re-login; a role with read (R) and invoke (I) on the app's categories only
  (`Touch/CreatingARoleToAssignToTheDisplay-CF979AC4.txt:25` "Click the cell to assign read (R) and"); a `.nav` file under Files as the landing page, one
  per display (`Touch/SettingUpANavigationFileForTheOnscr-504FCDC3.txt:7,12` "The onscreen Px view serves as the home"); the panel's configuration password
  turned on (default OFF, `Touch/GeneralSettingsTouch-F06218DF.txt:20` "Enables (ON) and disables (OFF) the requirement to"). For re-login after a panel reboot,
  prefer client-certificate SSO (`types/security.md` § 3.4). `[ev: retro devguide415-r2-web-ui-hmi Δ6]`
- **Workbench views** not hosted on a station component report activity through `BFoxProxySession.userActivity()`;
  `NotifyListener.onNotify()` fires with ≤30 s left. [CERT-doc] `niagara-help/devguide-clean/autoLogoffWb.txt:6-46`
- Release note 7154 ("After AutoLogoff, refresh logs user back in") is an AX 3.0.91 fix, not an N4 fact.
  [CERT-doc] `niagara-help/devguide-clean/releaseNotes.txt:6365`

## Extending an existing dashboard
- **Before hand-editing a dashboard SPA, decide DATA vs CODE:** a data-driven render (`CUARTOS.forEach`, `SENSORS.map`) is entity-count-agnostic, so scaling 3→5 rooms is swapping the DATA arrays (`CUARTOS`/`SENSORS`/`FANS`, the plano src, `viewBox`/`IMG_W`/`IMG_H`) with zero change to the render functions. Verify with `node --check` on the extracted `<script>` blocks after. [ev: retro dashboardpan-5rooms #1]
- **The module is the SKELETON; the operator's standalone HTML is only the DATA:** splice the operator's calibrated data blocks into the module's `index.html` (which already carries kiosk CSS, `/api/*` wiring, status classes, alarms, setpoint save) and remap sim ords to the module's Niagara ords — never rebuild the module from the standalone, which loses the integration layer. See `METHODOLOGY.md` §editing technique for navigating the giant single-file source. [ev: retro dashboardpan-5rooms #2]
- **When a standalone design prototype (simulated data) BECOMES a new module, decompose it — do not append a live block:** live data enters as the `services/` + `store.js` layer of `frontend-standard.md` § Component layout, never as an appended block that reassigns the prototype's global functions; the simulation survives only as a mock service selected by `config.js`. (The injection recipe below is for wiring a third-party SPA you do not own.) `[ev: retro dashboard-frontend-standard Δ13]`

- **Wiring a pre-built third-party SPA to live data — use INJECTION, not a rebuild:** append a thin block at the end of the SPA's main `<script>` rather than rebuilding it. Pattern: (a) gate every override on `sourceMode==='live'`; (b) shadow the SPA's own data-provider functions (`reading(u)`, `currentState(u)`) to return records from a `__LIVE` map when in live mode; (c) `__pollLive()` fetches the absolute servlet URL with `X-Requested-With: XMLHttpRequest`, maps the SPA's entity keys to the facade's slot-path keys (e.g. `UP-0N → "Unit${N}/slotName"`), updates `__LIVE`, then calls the SPA's own refresh. Always verify the injected block with `node --check` on the extracted script. Injection keeps the original SPA upgradeable as-is; the integration layer stays small and surgically reversible. `[ev: corpus B1015 §1015.3]`
- **`sourceMode` opt-in commissioning-safety rule — demo MUST stay the default until the station is confirmed live:** the live-wiring block adds an opt-in live selector (e.g. "Estación (en vivo)"); demo/sample mode stays the DEFAULT. Making live the default risks a blank or broken HMI during the commissioning window when point links are not yet established. Only flip the default to live AFTER `verify-module.sh` AND a live smoke on the real station both pass [INFER]. `[ev: corpus B1015 §1015.3]`
- **In the SPA live path, carry `st` per point alongside `v` — render a per-value HEALTH badge:** the reader emits `{v, st}` for every facade slot; the SPA renders a status dot colored by `BStatus` (fault=amber, override=teal, down/stale=grey, alarm=red — B229/B755/B218 palette); include a tooltip on hover/touch; elevate the unit's displayed status to "alarma" when ANY facade slot carries fault, down, stale, or overridden. Dropping `st` from the live path leaves the operator blind to faulted sensors and manual overrides that the HMI would otherwise highlight. `[ev: corpus B1017]`

- **The reusable add-a-tab + wire-data recipe for extending the SPA (no servlet change):** a top-level tab = one `nav-item` + one `<section>` toggled by id (order pages by id, NOT DOM order); render read-only values from the last `/api/equipment` JSON, keyed by ord (`{v,st,nm}`); add a control row via the shared HOA-row helper and append a non-entity segment to the control selector. [ev: retro editing-base64-heavy-spa-and-the-preview-screenshot-pdf-pipeline · U10]
- **An HMI change to an operator flow lists every surface that renders it, and opens the parity item before the
  build:** the same flow (a control-mode mark, a blocked-start text, an acknowledge action) can be drawn by the JACE HMI
  and by the web viewer; a change made on one only reaches the other after an operator asks. The feature doc names each
  surface (JACE HMI, web viewer, any other client of the same reader) and a parity item per surface, opened before the
  first write; § RT↔UX↔WB triangle lists the surfaces of a module. `[ev: issue #871]` (retro R1 ΔB9)

## Config panel UX on a fixed touch panel
> These build on the `## HMI kiosk` budget below (≥44px targets, no page scroll at 1280×800).
- **When a room's fields overflow two columns at ≥44px targets, partition into named sub-tab GROUPS — not scroll, not more columns:** on a fixed capacitive panel scroll is non-ergonomic and a 3rd column shrinks touch targets (both operator-rejected). Data-drive it: give the room `groups:[{name,fields}]`, render a `.cfg-tabs` bar, keep ONE shared `items[]` + one "Guardar cambios" so edits across tabs save once. [ev: retro dashboardpan-hmi-touch-ux Δ1]
- **Write the per-field row-builder as a standalone `buildField(room,f,items)` from the start:** it registers the input, pushes to `items`, and returns the row — so grouping, reordering, and conditional fields all stay cheap. [ev: retro dashboardpan-hmi-touch-ux Δ2]
- **Give a config value both a typed input AND +/− steppers, validating and reverting invalid text:** the operator can type or step; min/max validation reverts a bad entry. [ev: bitácora 5cuartos §4]
- **A dense secondary feature gets its own full-width page with an entity selector, not a cramped corner of the per-room panel:** e.g. HOA control moved to a full-width page with a room selector — the same partition principle as sub-tabs, at page scale. [ev: bitácora 5cuartos §4]
- **Writable ranges (min/max/step/decimals) live in the SPA field-descriptor array, not Java — but check the facade and control facets too:** a "-40 floor" was a frontend `SP_COMMON min:-40`, not a servlet clamp; confirm the facade/control facets impose no MIN before concluding the link won't re-clamp. [ev: retro dashboardpan-hmi-touch-ux Δ4]
- **Sync config across viewers: run prefill on EVERY poll but SKIP dirty (unsaved-editing) fields, and rebuild an open sub-panel each poll:** otherwise telemetry syncs on the 5s poll but config/HOA load once, so a change by one operator is invisible to the others until reload. [ev: bitácora 5cuartos §10]
- **Interaction safety — background work never fights the operator:** poll prefill, re-render and automatic reloads never overwrite a FOCUSED input (not only a dirty one) and never interrupt an open write session; patch an open panel in place instead of rebuilding it. An automatic reload (watchdog, version change) DEFERS while `document.activeElement` is an input or a write session is active, with a hard ceiling so a forgotten open session cannot block recovery forever. `[ev: retro dashboard-frontend-reliability-rules Δ6]`

- **The 2-column no-scroll rule applies to the Control/HOA panel too — build indivisible group units, not CSS columns over sibling rows:** wrap each group (subheader + rows) in a `.hoa-group` (`break-inside:avoid`) via an `addGroup(fillSub, fillRows)` helper laid out in `grid-template-columns:1fr 1fr`; CSS columns over sibling rows split a header from its rows. [ev: retro hmi-1280x800-control-panel-2col-no-scroll · U2]
- **A reusable output row must allow custom buttons + a special-cased prefill — don't assume 0/1/2 from a `*Mode` name:** an AUTO/OFF exchanger (AUTO=1/OFF=0) needs `hoaRow(..., {buttons, valueMap})`; a key ending in `Mode` otherwise falls into the generic `["auto","on","off"][ordinal]` prefill and shows the wrong state — special-case its prefill before the generic branch. [ev: retro hmi-1280x800-control-panel-2col-no-scroll · U3]
- **A lock indicator on a control row never disables its HOA buttons when HOA is a release path:** an automatic
  protective action (a latch, a lockout) shows its mark on the row (and the reason text), and the operator's HOA
  buttons stay enabled, because HOA is how the operator clears it. A mark that disables them traps the operator behind
  the very lock they own. Add a structural test that the mark's code path never sets `disabled` on a HOA button. The
  design-shard item is `ORCHESTRATION.md` § 3.b item 6. `[ev: issue #870]` (retro R1 ΔB8)

## Technician-first equipment view `[ev: issue #1361]`
A detail view that put every live value, override, mode, commissioning field and chart on one screen, in technical
words (BACnet object codes, priority numbers, «masked», «override», «facets»), confused maintenance technicians.
Several design rounds with them converged on the layout below, built for a VAV box. Use it for a view whose reader
fixes equipment, not one who commissions it. `[ev: issue #1361]`
- **Status in one sentence at the top, from real data only:** working fine, has an alarm (its text, its time and an
  acknowledge button), or not communicating. A sentence the data cannot back is not shown: an unlinked or stale
  point reads «not communicating», never «working fine» (§ Poll loop reliability, fail-visible read path).
- **The task first, a thermostat-style card:** the room temperature large; what the unit is doing in plain words; the
  requested temperature with − / + in steps clamped to the point limits; the allowed range written next to it; one
  Save that uses the normal write flow (§ Write path) and says in plain words when the equipment has the value.
- **Keep the 3D or graphic of the equipment visible** when the module has one (§ 3D device models).
- **The history chart and the last changes sit beside the card** (§ Charts on an HMI, § Open detail view).
- **Everything else is folded under «more equipment data», unchanged in behavior:** overrides, modes, commissioning
  fields and the rest keep their logic and their write path; technical labels (object codes, levels, facets) appear
  only there.
- **No emoji, no gradients, colour only for state, and the module's existing palette tokens**
  (the CSS variables the module already defines), never a new colour for this view.

## Charts on an HMI
- **Before hand-rolling a chart, use the stock webChart where it fits:** a Px/Hx page or a `lan` view embeds the
  `ChartWidget` (an HTML5 WebWidget); a custom SPA may read `GET /webChart/query/data/<ord>` (the servlet checks the
  target's `canRead()`; `/webChart/file/*` saves are CSRF-protected); a series-transform graph rolls up or scales
  server-side (its data needs a timestamp and a non-String value; no live mode, no Delta); a points folder plots only
  its first 10 histories; `file:^charts/defaultOptions.chart` holds shared axis, sampling and time-range defaults.
  Keep the hand-rolled SVG below on the `hmi` panel. [CERT] `webChart-rt.jar!WEB-INF/web.xml` (`/query/*`,
  `/file/*`), vineflower `WebChartQueryServlet.java:47,95`; [CERT-doc] `GD/WebCharts/AddingDataToAChart-959F4DCC.txt:22,25` "NOTE: When adding a points folder to a",
  `GD/WebCharts/webChart-ChartWidget.txt:73` "Provides ord for the defaultOption widget. You can", `GD/WebCharts/CreatingADefaultOptionsChartFileWeb-32F441A8.txt:17` "NOTE: The defaultOptions file is used only to"
  (GD as in § ux Px rules). The series-transform servlet path (`/seriesTransformQuery/*` in its jar) is not called
  live yet [INFER] (B1339-G1). `[ev: retro devguide415-r2-web-ui-hmi Δ8]`
- **A chart endpoint answering "nohistory" after commissioning usually means Enabled was never set:** a history
  extension defaults to `enabled=false` (interval 15 min, capacity 500 records; `BHistoryExt.java:94-97`), so one
  created or pasted by hand records nothing until someone sets it. Check `enabled` and the history name before
  looking at the query or the servlet; the shipped-ext side is in `types/logic-authoring.md` § Logging a point to
  history. `[ev: issue #986]` `[ev: retro client-e-dashboard-live-check Δ17]`
- **A view that reads N days of a history checks the history's capacity first:** capacity × interval must cover N
  days (`capacity` defaults to 500 records: 42 h at 5 min, 5.2 days at 15 min, `types/logic-authoring.md` § Logging a
  point to history). A 7-day run-hours view over a history that holds 42 h shows 42 h without saying so. Compare
  the two at design time, and say in the reply when the history cannot cover the window. The commissioning checklist
  reads capacity × interval for every history a view uses. `[ev: issue #911]` (retro R9 ΔB3)
- **Size the SVG chart's `viewBox` to the MEASURED box in real px each render — do not carry a fixed art-board viewBox with `preserveAspectRatio="none"`:** measure `getBoundingClientRect()` (guard width>60) and set `viewBox="0 0 <w> <h>"` so 1 unit = 1px and strokes/axis text stop distorting. [ev: retro dashboardpan-hmi-touch-ux Δ5]
- **On a capacitive HMI the chart read-out is a TOUCH crosshair (pointer events + `touch-action:none`), never hover:** `pointerdown/move` map touch X back to a time (each series read there with `valueAt`, below), drawing a vertical line + per-series dots + a tooltip with the time and each visible series' friendly name (`equipo`) and value; double-tap clears. Label points by the operator's name, never the raw tag. [ev: retro dashboardpan-hmi-touch-ux Δ7]
- **Assign each series a distinct color explicitly and mark the shown series bold — never inherited `currentColor` or hover-only emphasis:** a `SERIE_COL` palette per series (and its legend chip); visible series get `.on` (opacity 1, wider stroke) applied on filter, not only on hover. [ev: retro dashboardpan-hmi-touch-ux Δ6]
- **A history chart holds a value until the next record, and the last value holds to the chart end:** a COV history
  records a change, not a sample, so the value of a series at time `t` is the record in force at `t`. Read every series
  at the cursor time with `valueAt(series, t)`, never by index: the touch crosshair above maps X to a time, not to an
  array index, because series of different histories have different record times. Draw the last segment to the right
  edge of the chart. A record with a fault status is a point of the series with no value (`null`), not a zero and not
  a dropped point. The question comes before the drawing: what kind of history is it (COV or interval) and what does
  a gap marker mean? A chart that drops a point is a data-model fault first. `[ev: issue #822]` (K1)

  ```js
  // series: [{ t, v }] sorted by t; v === null is a fault or a gap marker; t in one unit (ms)
  function held(series, t) {                 // the record in force at t, or null before the first record
    let lo = 0, hi = series.length - 1, hit = null;
    while (lo <= hi) {
      const mid = (lo + hi) >> 1;
      if (series[mid].t <= t) { hit = series[mid]; lo = mid + 1; } else { hi = mid - 1; }
    }
    return hit;
  }
  function valueAt(series, t) { const r = held(series, t); return r === null ? null : r.v; }
  ```

  Test it with a fault record followed by an ok record: before the fault `valueAt` is `null`, between the two
  records it is `null` (the fault holds), at and after the ok record it is the ok value, and past the last record
  (the chart end) it is still the last value.

- **The bucket width follows the record cadence, never a fixed bucket count:** a server-side bucketer that always cuts
  the window into 300 buckets makes a 1 h window 12 s wide; over records taken every 60 s each record then sits alone
  between empty buckets, a client that breaks the line at every empty bucket draws one-point lines, and a one-point
  line draws nothing: the 1 h chart looked empty while 6 h and 24 h drew. The bucket width is at least 1.5 x the median
  spacing of the records in the window, computed on the server from the records it read, and only then cap the bucket
  count. A window with fewer than two records has no spacing: use the window over the cap. `[ev: issue #1357]`

  ```js
  // times: record times in ms, sorted; returns the bucket width in ms
  function bucketWidthMs(times, windowMs, maxBuckets) {
    const floor = Math.ceil(windowMs / maxBuckets);
    if (times.length < 2) return floor;
    const gaps = times.slice(1).map((t, i) => t - times[i]).sort((a, b) => a - b);
    const median = gaps[gaps.length >> 1];
    return Math.max(floor, Math.ceil(1.5 * median));
  }
  ```

- **A lone sample draws as a dot:** a run of one point is a filled circle (radius 2-3 px in the series colour), so a
  sparse series can never render as nothing. `[ev: issue #1357]`
- **Every line chart has a hover tooltip on the `lan` view:** a vertical guide at the pointer and, for the nearest
  point of each series, `dd/mm/yyyy HH:MM · <series> <value> <unit>`; a series with no value near that moment (further
  than one bucket) shows `—`; the guide and the tooltip hide on mouse leave. The `hmi` panel keeps the touch
  crosshair above. Write in the module's tooltip contract whether the time is the bucket start or the record time
  (the record time never shows a moment with no record). `[ev: issue #1357]`
- **Tests of the chart data are pure:** a 1 h window over 60 s records yields non-empty, connected buckets (the
  series is one line, not a run of lone dots), `bucketWidthMs` and the nearest-point lookup run on arrays, and the
  label format is a function of a time and a value. `[ev: issue #1357]`

### History queries
- **Bound every history read:** `history:/<device>/<history>?period=<id>` or `?start=<time>;end=<time>`, then
  `|bql:select timestamp, value from …` as the projection. Never an unbounded scan of a history the page does not
  need whole. The grammar is `period=`, `start=`, `end=` and `delta=` (`HistoryQuery.java:24-53`); Java recipes,
  paging and the row cap are `types/queries.md` § 4-§ 5.
- **A cursor returns the SAME record object each pass:** keep a record with `newCopy()`, never the reference.
  `[CERT-doc]` `devguide history.txt:34,155`. `[ev: retro client-e-dashboard-live-check Δ23]`

## 3D device models `[ev: retro wymx-planta3-module Δ10]`
- **Each third-party device drawn in the viewer records where its shape came from, in a comment at its builder:** the
  source (manual or datasheet title, revision, the figure numbers the shape was read from) and the exact model
  variant drawn, spelled as the source prints it. A builder with no such comment is a review finding.
- **A model whose real dimensions the source does not give is marked `approximate` in that comment,** with what was
  assumed (a proportion read off a figure, a typical size); a measured dimension names the table or figure it came
  from. The reader of a screenshot then knows which proportions to trust.
- **Check the variant name against the installed unit before drawing:** take the variant from the installed unit's
  nameplate, the site's bill of materials or the manual the site uses, not from the family name. A generic unit drawn
  and named `R3p` where the installed variant was `R03p` shipped, and the user caught it against the manual figure.
  When the variant cannot be confirmed, write `variant: unconfirmed` in the comment and in the reply, and draw no
  detail that differs between variants.
- **The commissioning checklist and the review carry the same two questions:** where does each model's shape come
  from, and is it the variant that is installed.
- **A model edit is checked alone, with no station and no ad-hoc HTTP server:** the dashboard scaffold emits
  `-ux/src/rc/model.html`, which reads `?device=<id>` (the first id without one), builds that one device from
  `js/devices/index.js` and draws it on a neutral background in two views side by side, front and three-quarter.
  The contract of a device is `{ id, kind, root, apply(state), update(dt, t) }`: `root` is a `THREE.Group` in metres,
  its origin the centre of the back face (the mounting surface) and its front local +Z; `ids()` lists the ids the
  page accepts and `create(THREE, id)` builds one from the namespace it is given, never a global. A canvas texture
  (`js/devices/textures.js`) returns `null` without a DOM, so a model builds in node with a stub
  (`srcTest/rc/spec/<Module>DevicesSpec.js`, `node` exit 0). The page loads the vendored three.js global
  (`rc/vendor/three.min.js`, `frontend-standard.md` § Vendored libraries: the scaffold does not ship it) and says so
  on the page when it is missing. Shoot a model with the kit's headless preview, which serves the page from the
  `-ux` `src/rc` directory:
  `toolbelt/preview-shot.sh --serve <module>-ux/src/rc <file>.png --path '/model.html?device=<id>'`.
  Run on 2026-12-11 with the scaffold's sample device and a three.js global build, it answered and drew both
  views. The page is a static `rc/` file, so it also ships in the `-ux` jar (delete it before a release that must
  not serve it). `[ev: retro wymx-planta3-module Δ9]`

## Plano overlay
- **The frame must carry EXACTLY ONE `aspect-ratio` declaration, equal to `IMG_W/IMG_H` — and the fix for a stale one is to DELETE it, never to shadow it:** the zone overlay aligns only when four values agree with the plano image (the `#plano` image, `IMG_W/IMG_H`, the zones `viewBox`, and the frame `aspect-ratio`); a leftover `.frame{aspect-ratio:1247/771}` masked by a higher-specificity `#frame` rule silently returns the offset if the id is renamed. Treat the four as one atomic unit; check `grep -c 'aspect-ratio'` for the plano frame == 1. [ev: retro dashboardpan-hmi-touch-ux Δ9] `[ev: corpus B797 §797.1, §797.2]`
- **Fix a label/polygon-centroid collision with an optional per-room `lbl:[x,y]` (in %) override, not by re-drawing geometry:** adjacent or concave rooms get near-identical centroids; `cu.lbl ? cu.lbl : centroid` is minimal and reversible. [ev: retro dashboardpan-5rooms #5]
- **Read the REAL `#plano` src before trusting an on-disk file — it may be an inline base64 image, and `rc/img/plano.png` may be orphaned:** the current build's plano is an embedded base64 (1248×891), not the stray on-disk `plano.png` (1247×771). [ev: retro dashboardpan-hmi-touch-ux Δ10]

- **When a real SPA has several `<svg viewBox>` elements (charts, room maps, etc.), target the plano overlay by id (`id="zonas"` or the semantic id), then fall through to `viewBox` attribute match, never grep file-wide:** a file-wide search finds the first `viewBox` (often a chart) instead of the plano overlay, producing a wrong aspect ratio; the id anchor is both stable and unambiguous. [ev: retro campaign7-plano]
- **Overlay a raster and its vectors in a SINGLE `<svg viewBox>` (`<image xlink:href>` + shapes, `preserveAspectRatio="xMidYMid meet"`), never a raster `<img>` + a separately JS-fitted SVG:** the panel WebView (i.MX8M) ignores CSS `aspect-ratio`/`object-fit`, so a JS-fitted overlay is right in the desktop `/hmi` sim but wrong on the panel. Use `xlink:href` (SVG2 `href` renders blank on old WebKit); size HTML label overlays to the SVG `<image>` rect, not the frame; reproduce the panel path in the sim with `#frame{aspect-ratio:auto}`. Give the frame a DEFINITE height (`height:100%` from the stage, **not `height:auto`**) so the SVG `meet` letterboxes inside it — a near-square image at `height:auto` overflows a shorter frame and the frame's `overflow:hidden` then clips the bottom zone label; a definite height keeps the whole image and every label visible (verified across wide and square rooms). [ev: retro dashboardpan-detail-render-doors · U1]

## Triage — a UI element is "missing"
- **Before debugging a "missing" control, rule out a stale deployed `-ux` in this order: (a) confirm it renders in the CURRENT `src/rc` on `/hmi`, (b) `unzip -p` the deployable jar and grep for it, (c) THEN suspect the deployed build — do not touch code until the live-vs-source gap is ruled out.** [ev: retro dashboardpan-hmi-touch-ux Δ3]

## Deploy on a JACE
- **Never set a raw servlet path as a User's Home Page on a JACE:** `/moduleb/` is not a valid ORD → `SyntaxException "Missing scheme name"` → `BUser.getHomePage` throws → `AuthenticationException: Login Failed`. Land the operator with a browser bookmark or a redirect ORD/PX instead. [CERT-live 2026-09-01 · bitácora 5cuartos §9]
- **Dashboard write access on a JACE is DEPLOY-side config, not code:** `checkCanWrite` is fail-closed and needs `OPERATOR_WRITE` GLOBAL + a non-null Web Profile + a category granting operatorRead on the service; the log line `[<mod>] checkCanWrite:` states the reason (401/403/user-not-found). [ev: bitácora 5cuartos §7-§8]
- **Code that adds the servlet (a first-run setup) finds existing ones by walking the component tree, not with
  `Sys.getServices(type)`:** a `BWebServlet` is a `BAbstractService`, and one a user placed inside the module's
  service rather than under `Services` is not returned by `getServices`, so a count by it adds a second servlet.
  Two servlets take the same mount path, and the survivor only mounts at the next station start. Walk the tree (or
  BQL) for the servlet type before adding (`types/service.md` § 3). `[ev: retro wymx-planta3-module Δ7]`
- **The servlet COMPONENT needs its own enabled flag and read category, not only the service:** `BWebServlet` answers
  410 itself when the servlet component is disabled, and 403 when the user lacks `operatorRead` on the servlet
  component, both before our `doGet`/`doPost` run, so none of our log lines appears. Commissioning puts the servlet
  component in a category the dashboard user can read, besides the service. `[CERT]` web-rt
  `BWebServlet.java:176,181-183` (4.15.6.20; the retro read `:163-178`).
  `[ev: retro client-e-dashboard-live-check Δ19]`
- **Commissioning checklist and the module manual say where the servlet goes and when its path mounts:** one
  servlet instance, in `Services` next to the module's service (drag it from the palette; a servlet inside the
  module's service is not the convention and is not counted by `Sys.getServices`, see the servlet-finding rule
  above), and a servlet added, moved or deleted in a RUNNING station (re)mounts its path only at the next station
  start, so the first check after placing it is a restart and then the page, not the page at once. A module whose
  setup code adds the servlet itself still tells the integrator this, for the case where the setup is off or a
  servlet is already there. The scaffold ships no commissioning file of its own: the line goes in the module's
  commissioning checklist and its integration manual. `[ev: retro wymx-planta3-module Δ8]`
- **The scaffolded service commissions itself, through its `autoSetup` slot (boolean, default true):**
  `scaffold-module.sh --type dashboard` emits `BModuleAService` with the slot; `stationStarted()` only schedules a
  hidden `runAutoSetup` action (`Clock.schedule`, 3 s), which runs `setup.AutoSetupActivator.apply(this)`
  (`templates/dashboard-login`) through the same `LoginActivation.guarded` as the login, so setup never blocks the
  station start and a step that throws never stops it. `[ev: issue #1548]` Its three steps are each guarded apart and
  never change or remove what exists: (1) a `WsGrid` wire-sheet position, in slot order, for every component below
  the service that has no `wsAnnotation`; (2) the alarm classes `<Module>_Warning` and `<Module>_Alarm`
  (`AutoSetup.CLASSES`; rename them to the names the module's points use) under the `AlarmService` when no class of
  that name exists anywhere below it, routed alarm→routeAlarm to the `ConsoleRecipient` found by type; (3) the ux
  servlet beside the service, only when a walk of the component tree (never `Sys.getServices`) finds none, the type
  resolves by name (the rt part cannot import ux: `BTypeSpec.make("<Module>:<Module>Servlet")`, then
  `getResolvedType()`) and the slot name is free. The login's and the setup's results are OR-ed into one station
  save. Without it a first install answers 404 and sends its alarms to `defaultAlarmClass`. The rules are the pure
  `setup/model/AutoSetup` (test `AutoSetupTest`; the grid is kit-common's `WsGrid`); the activator uses Baja
  types and only the module's build compiles it. A servlet added this way still mounts at the next station start,
  see the checklist rule above.
  `[ev: retro wymx-planta3-module Δ6]`
- **A write made with the user's Context also needs `operatorInvoke` on every written POINT:** the gate above checks
  `OPERATOR_WRITE` on the service, but `BUser.checkInvoke` asks `operatorInvoke` on the target of an operator-flag
  action (`BUser.java:2050-2058` in 4.15.6.20; the retro read `:1680-1686`). Without it every write answers 403
  point-forbidden while `canWrite=true`. The commissioning checklist grants both. The 403 is the retro's verifier
  advisory, not reproduced live. `[ev: retro client-e-dashboard-live-check Δ33]`
- **Cache-bust every static asset with the module version:** every `<link href>`/`<script src>`/image reference in `index.html` carries `?v=<module version>` equal to `defaultModuleVersion` in the group `build.gradle.kts`, bumped on every `-ux` deploy, so a kiosk panel does not keep stale JS/CSS after a `-ux`-only deploy (no station restart; the browser keeps its cache). [INFER: browser caching of servlet static responses not measured on the panel; relates to the `lint-servlet.sh` cache check.] `[ev: retro dashboard-rc-file-split Δ2]` `[ev: retro dashboard-frontend-standard Δ3]`
  Exceptions the lint knows (`lint-ux-version.sh`): a content-hashed name (`dist/main-18a30d6b12.js`) needs no `?v=`;
  a separately built app (a 3D view in an `<iframe>`) with its own version is declared once with
  `<!-- ux-version: app3d/ = 1.1 -->`, and its iframe and preloads must then all carry `?v=1.1`. A `?v=` built in
  JavaScript is checked when its version is a constant of the same file, else WARNed (`dynamic-version`).
  `[ev: retro client-e-dashboard-live-check Δ22]`
- **A file the station serves (`/module/*`, `/file/*`) is cached 30 days with no ETag:** `FileServlet` answers
  `max-age=2592000` for any module file and any station file ending `png,jpg,gif,svg` (default), and revalidates by
  `Last-Modified` only. Do not overwrite a station image in place: give each revision a new name. A servlet of ours
  sets its own headers. `[CERT]` `types/data-access.md` § 4.
- **`/api/*` responses mirror Tridium's JSON servlet headers, and static files say their cache policy:** every
  `/api/*` answer carries `Cache-Control: no-store`, `Pragma: no-cache` and `Expires: -1`
  (`NiagaraRpcServlet.java:34-37`), so no proxy or panel browser keeps a reading. A static asset gets an
  explicit `Cache-Control` and the `?v=` of the rule above; `index.html` is `no-cache`, so a new `?v=` reaches
  the panel (`FileServlet.java:57-67`). This is read from Tridium's own servlets; a panel browser's behaviour is
  not measured. `[ev: issue #986]`
- **Publish the deployed version:** the module exposes its version as a read-only service slot AND as `GET /api/version` (`{module, version, buildMillis}`, same XHR guard as every `/api/*`), and the SPA shows it in an About/footer, so "which build is on this station" is observable from the HMI and from an off-station collector without opening Workbench. The rt side (slot, build millis, drift against the latest packaged release) is `structure.md` § Deployed version publication. `[ev: retro dashboard-deployment-profiles Δ6]`
- **Web profile of the dashboard user:** HTML5 Hx (Basic, Default, Handheld) and Wb Web profiles exist; Kiosk
  profiles and the KioskService are not supported in Niagara 4, and Mobile profiles are deprecated
  (`frontend-standard.md` § Profiles); `Enable Nav Tree Side Bar` and `Enable View Selection` (default true) hide the
  side bar and the view selector for a panel user; the Hx theme is chosen per profile on the user or prototype
  (`selectedHxTheme`, default Zebra — `theme.md` § 2). [CERT-doc] `GD/Graphics/AboutKioskProfiles-E920D19F.txt:9` "Note: Currently, the KioskService and the Kiosk Profiles",
  `GD/User/baja-User.txt:54-66,89` "drop-down list (defaults to Zebra)"; [CERT] vineflower `hx-wb BHxProfile.java:86`. `[ev: retro devguide415-r2-web-ui-hmi Δ3]`
- **Coexisting with the Tridium DashboardService (`dashboard-rt`/`-ux`/`-wb`):** a different product from this
  servlet dashboard. It keeps per-user state as `db*.json` under the protected station home
  `file:~stations/<station>/dashboards/<user>`; a `DashboardPane` holds exactly one HTML5 WebWidget (WebChart,
  CircularGauge) and its `Id` (`%ord%;%viewId%;%widgetOrd%;%jsOrd%`) keys each user's saved data — leave it at the
  default. [CERT-doc] `GD/EngNotes/dashboard-DashboardService.txt:7` "The DashboardService must be added to a station's", `GD/EngNotes/CreatingADashboard-34B5B646.txt:38` "NOTE: A Dashboard Pane may contain only one",
  `GD/EngNotes/dashboard-DashboardPane.txt:7,22`. Both may sit in one Services container, so do not name our facade
  service slot `DashboardService` on such a station [INFER]. `[ev: retro devguide415-r2-web-ui-hmi Δ10]`

## Dashboard as an external API (port spec)
- **A dashboard's reusable CONTRACT is a first-class deliverable when consumed off-station (e.g. a 3D viewer over oBIX):** document the port spec once — the flat `CuartoN/slot → {v,st}` map (identical between `/api/equipment` and oBIX), which slots are OPERATOR-writable vs display, and per-type encoding (°C / HOA 0-1-2 / bool / RelTime in ms). Hand off a big single-file SPA as a line-range map, not a paste, and warn about the embedded base64. [ev: retro dashboard-contract-port-spec · U7]
- **Slot-key contract — one key table, diffed against the reader:** the SPA reads every slot key from ONE generated `js/slots.js` (or one constant table), never from `"Room" + n + "/slot"` concatenation spread through render code; a JUnit test diffs that table against the reader's slot arrays (`TEMP_SLOTS`, `*_CONFIG_SLOTS`, …) so a renamed or added reader slot fails the build instead of rendering "--". `[ev: retro dashboard-frontend-standard Δ6]`

## LAN browser access (`ui_profile: lan` or `both`)
- **A dashboard opened from site users' own browsers is a different audience from the panel:** responsive layout, pause polling while `document.hidden`, 401 → re-login prompt (no silent loop), per-user write audit with the real Niagara user, a per-site load budget (open sessions × payload / poll period), HTTPS with the station certificate. The rule list lives in `frontend-standard.md` § LAN profile; the sections below (HMI kiosk, Config panel UX, Charts) are `hmi`-profile rules. `[ev: retro dashboard-deployment-profiles Δ3]`

## HMI kiosk (e.g. WEB-HMI10/CF, 1280×800 capacitive Chromium — see corpus B724)
- **No page scroll** at the panel resolution. Chrome (header+nav+footer) ≈180px → page content ≤ ~620px. If an entity has many fields, use a **per-entity selector** (one at a time) + a 2-column grid, not all side-by-side.
- **Touch:** targets ≥44px (52px for primary); edit via **+/− steppers**, not type-a-number (no keyboard); toggle switch for booleans; one "Guardar cambios" per entity. Neutralize hover-only states.
- Kiosk meta: `user-scalable=no`, `touch-action:manipulation`, `overscroll-behavior:none`.
- Verify every page fits at exactly 1280×800 (headless Chrome or the dashboard-preview binary `/hmi`; the headless shot of the preview, WebGL included, is `toolbelt/preview-shot.sh`, `BUILD-LOOP.md` §3). **Mechanized:** `node toolbelt/hmi-sweep.js --url <preview-url> --target <alarm-banner selector> [--subtab <sel>] [--scenario name=query --api-match /api/]` clicks every `.nav-item` view (and each declared sub-tab) at 1280×800 and reports per view: document scroll (FAIL), an inner scroller not named by `--allow-scroller` (WARN), the target covered or invisible (FAIL); same enumeration every run, so results compare across sessions. It is the no-scroll check of the verify step (`build-verify.md` § Frontend verify step). `[ev: retro comppan-fase2-amps-alarms Δ3]` `[ev: retro panccadia-persistent-config-hoa Δ4]`
- **Browser feature floor = the PANEL engine (Chromium 83 class), not the desktop browser or a version table:** no CSS `inset:`, flex `gap` (grid `gap` is fine), `aspect-ratio`, `min()`/`max()`/`clamp()`, `backdrop-filter`; no JS `??=` `||=` `&&=`, `.replaceAll(`, `.at(`, `structuredClone`, top-level `await`. Real failures: an `inset:0` login background collapsed to a 0×0 box on an embedded-Chromium panel, flex `gap` and `inset` broke a login modal, and `min()`/`max()` failed on a real panel although the desktop version table claims support. Verify the layout on the panel (or its simulator) before deploy. Enforced: `rc-scan.sh` check `browser-floor` — WARN by default, FAIL under `--strict` or `--profile hmi|both` (the caller passes the module's `ui_profile`). `[ev: retro dashboard-frontend-reliability-rules Δ5]` `[ev: retro panccadia-commissioning-lessons Δ6]` `[ev: retro panccadia-persistent-config-hoa Δ4]`
- **Script format for the panel browser (Chromium 83): classic scripts + the DJS1 dual-export shim, not ES `type="module"`,** so the same files load in the panel AND in the Node logic harness without a bundler; the load order is explicit in `index.html`. `[ev: retro dashboard-rc-file-split Δ4]`
- **Adapt a prototype to the ES2020 floor before it enters `rc/`:** the kit's ESLint (`toolbelt/eslint.config.mjs`) and
  `lint-vendor-floor.sh` parse ES2020 as a classic script, so a prototype written for a current desktop browser fails
  with parse errors (a worker's first pass on a client prototype hit two). The floor is the panel's, so the lint is
  not raised to ES2022; rewrite instead: top-level `await x` into an `async function boot() { await x; ... }` called
  once; `a ||= v` into `a || (a = v)` (a plain `a = a || v` also writes when `a` is set), `a ??= v` into
  `a ?? (a = v)`, `a &&= v` into `a && (a = v)`; class fields (`x = 1;`) into constructor assignments; `#private`
  members into a leading underscore or a closure; `.at(-1)` into `[length - 1]`; `.replaceAll(s, t)` into
  `.split(s).join(t)`; `structuredClone(o)` into a JSON round trip. `?.` and `??` are ES2020 and stay.
  `[ev: retro wymx-planta3-module Δ4]`
- **Layout shell:** header (identity, global status, active alarms, active write session) → nav → content; a TOP nav bar on the 1280×800 kiosk (a side nav only for desktop dashboards with many sections); tabs named by the site's systems; no orphan pages (every page section has a nav entry and vice versa — enforced by `rc-scan.sh` check `orphan-page`, WARN). Shared-shell rule: `frontend-standard.md` § 1. `[ev: retro dashboard-frontend-standard Δ9]`
- **Stale-data visibility (new modules):** after a time window without a successful read (N× `pollMs`, from the timing config), the UI marks values as stale and shows the last-good timestamp, so a frozen page never passes for live data. A project may opt out only by an explicit user decision recorded in the module docs (an existing process-stale dimming may then stay). `[ev: retro dashboard-frontend-reliability-rules Δ9]`
- **Document a kiosk recovery ladder per HMI module, each layer with its blind spot:** (1) in-page — `fetchT` timeout + the success-time watchdog (§ Poll loop reliability); (2) an operator "Refresh" button; (3) station-side liveness — a page heartbeat feeding an `hmiStatus` (Healthy / Stale / Down) on the station plus a Workbench "reload HMI" action; (4) physical — panel cable/power. Layers (1)-(2) die with the page: neither can recover a page REPLACED by a non-app page (login/error), and only (3)-(4) observe or cover that case. `[ev: retro dashboard-frontend-reliability-rules Δ4]`

- **`dashboard-preview` (`~/.local/lib/niagara-go/bin/dashboard-preview`) has `--editor` (a preview-only overlay label editor — drag + live rx/ry readout, the sanctioned way to reposition overlays without touching the module) and `--mock <json>` (seeds `/api/*` with realistic `{v,st,nm}`); for an off-site operator, deliver a screenshot/PDF via a Playwright script (`page.click('[data-page=X]')` for a non-default tab) + `chrome --headless --print-to-pdf` with a `@page A4` block.** [ev: retro editing-base64-heavy-spa-and-the-preview-screenshot-pdf-pipeline · U9] [ev: retro dashboardpan-ux-direct-build #5]
- **Try the operator write flow in the preview, not only the read view:** `dashboard-preview --mock <json>` applies a
  POST `{ord, value}` to the mock, so later reads show it, and runs the side effects the mock declares under
  `__effects` (`{"__effects": {"hoaMode": {"autoLock": false}}}`: an HOA write releases the auto lock; an
  acknowledge can clear the lock and the latch the same way). Add `--config-login` to make writes need the mock
  session, as on the station. Declare the effects your module's Java really has; the preview only replays them.
  `[ev: issue #869]`
- **A scenario-driven preview mock must see the page's scenario selector:** a fixed `jsonUrl` (`/<prefix>/api/equipment`) never carries the page's `?worst=1`/`?degraded=1` query, so `page.goto(url + '?worst=1')` silently exercises the DEFAULT mock. Either the SPA (or the preview server) builds `jsonUrl` from its OWN `window.location.search`, or the sweep/test harness intercepts the API request and appends the scenario query explicitly — never assume a page-URL scenario reaches the mock. `[ev: retro comppan-fase2-amps-alarms Δ4]`

## Real alarms (Phase B — see corpus B6/B8, my-module B166)
- A `BAlarmSourceExt` can only host on a **control point** (`BNumericPoint`), not a plain `BComponent` → add child points fed from the display slots; attach `BAlarmSourceExt`(`offnormalAlgorithm=BOutOfRangeAlgorithm`, a fault algorithm). Limits configured from the dashboard = writable config slots (per-role-per-room) linked/fed into the algorithm.
- Read via `GET /api/alarms` = `alarm:|bql:select * from openAlarms` (index-backed, so it reads only the open set),
  run on the servlet thread with the caller's Context. Keep the rows whose `sourceState` is offnormal or fault in Java,
  sort them by timestamp there, THEN cap the reply (for example 200 rows) and return a `truncated` flag the page shows.
  Never cap before the filter: unacked return-to-normal records count in `openAlarms`, so a `top 200` before the
  filter can drop a live offnormal alarm with no signal. Not `where sourceState='offnormal' or sourceState='fault'
  order by timestamp desc`: `sourceState` has no index, so it scans the whole alarm database and the `order by` loads
  all of it. `[CERT]` `types/queries.md` §§ 3, 6 (`AlarmDbConnection.java:59-66`). `openAlarms` is every record not
  both acked and normal, so it holds every offnormal or fault row `[INFER]`. Station needs a `BAlarmService` and a
  `BAlarmClass`.
- **Count alarm occurrences by record, not by UUID change:** a return-to-normal updates the existing record and keeps its UUID; a new off-normal always creates a new record with a new UUID. The number of occurrences of a source is its number of records. `[ev: corpus B1420 §1420.8]` `[ev: corpus B1419 §1419.2 a]` `[ev: retro course-coverage Δ6]`
- Open alarms by the documented `alarm:|bql:select * from openAlarms` (or `getOpenAlarms()`); alarm history by a
  bounded `timeQuery` (`types/queries.md` § 6). A browser ACK goes through BajaScript `AlarmSpace.ackAlarms`.
  `[CERT-doc]` `devguide alarm.txt:207-216,308-333`; `[CERT]` `bajaScript-ux AlarmSpace.js:271`.
  `[ev: retro client-e-dashboard-live-check Δ24]`
- **Acknowledging needs operatorWrite on the record's alarm class, nothing more:** measured live on 4.14.0.162
  with an operator-only user, operatorWrite on the class is enough (no admin write on the class, no write on the
  AlarmService), and a class the user may only read is refused. The help page's "admin write on the Alarm Class"
  is stricter than the station. Give the dashboard's operator role operatorWrite on exactly the classes its page
  acknowledges. `[ev: mcp-n4-kit/README.md § Writing safely]` `[ev: issue #1383]`
- ACK from a plain servlet is the hard part (my-module only got it via BajaScript) — spike `svc.getAlarmDb().getDbConnection(cx).getRecord(BUuid)` → `svc.ackAlarm(live)` (`BAlarmDatabase.java:100`, `AlarmDbConnection.java:176`) before committing.

## Module packaging (palette + lexicon)

- **`module.palette` convention:** bare-Type-minus-`B` instance names, plural category folders, `m="alias=module"` declared once, nested `<p>` to pre-seed ext/config child slots. `[ev: corpus B780]`
- **Dashboard modules MUST include at least the primary rt service type and the facade slot container as draggable palette entries — an empty palette is an MBP3 violation:** for a `BWebServlet`-style dashboard, the minimum is `BDashboardService` (or the module's root service type) and `BRoomPanel` (or its entity container equivalent). An empty `module.palette` forces the integrator to use Config > New Component on every new deployment, compounding with every new site. `ModuleB-wb`'s palette is an empty scaffold (`<p t="b:Folder">` only, no draggable entries; the `-rt` palette already lists `DashboardService` and `RoomPanel`) — corpus B1065 §1065.4; cross-reference [corpus B788]. `[ev: retro our-dashboard-audit-deltas Δ3]`
- **`module.lexicon` slot keys are bare, never `Type.slot`-prefixed** (the one prefixed key is a type's own `<Type>.displayName` `[ev: corpus B1236 §1236.3]`)**:** the lexicon is flat + MODULE-GLOBAL and Workbench reads a slot's display name from the BARE slot key in the declaring type's module, so a `Type.slot` key is never read and a missing key renders raw camelCase via `toFriendly`. Two types with a same-named slot that needs different labels use a `displayNames` `BNameMap` or override `getDisplayName(Slot, Context)`, not a prefix. Key forms: `types/structure.md` § Lexicon key catalogue. `[ev: retro devguide415-lexicons-ux-i18n Δ1]` `[ev: corpus B1305 §1305.2 C1]`
- **A facade/panel type with no lexicon entry is a ship-blocker, not a coverage warning:** its slots render raw camelCase in Workbench next to the translated control-side names and the operator cannot find them during commissioning. `toolbelt/slot-coverage.sh` FAILs (exit 1, no `--strict` needed) for every missing type named `*Panel`/`*Facade`; pass `--facade` to treat every declared type of an operator-facing module that way. `[ev: retro panccadia-commissioning-lessons Δ9]`
- **`module.lexicon` must be ASCII-only — Niagara reads it as Latin-1 on-station:** UTF-8 multibyte accented characters render as mojibake in the Workbench property sheet (`Presión` → `PresiÃ³n`). Use plain ASCII spellings (`Presion`, `Seccion`) or `\uXXXX` unicode escapes for any non-ASCII glyph. `toolbelt/lint-lexicon-ascii.sh` implements this check (FAILs on any non-ASCII byte in a `.lexicon` file). `[ev: corpus B1305 §1305.1 row 2]` `[ev: retro dashboard-status-state-modeling Δ3]`
- **A translation is per whole key:** one key has one value in every place it shows, so a word that needs two
  translations needs two keys. `[ev: corpus B1418 §1418.1]` `[ev: retro course-recordings Δ6]`
- **Operator manual screenshots come from a headless pipeline, not by hand:** headless Chromium does not submit the
  form login, so open the session with HTTP basic auth (or a session cookie taken from one login) and pass it to the
  browser; open each equipment view by its station path, crop with Chromium screenshot clips, and print the manual
  to PDF with an outline (headings become bookmarks). `toolbelt/manual-shots.sh <spec>` takes every
  manual screenshot from one spec file kept beside the module (`rc <dir>` or `base <url>`, then one
  `shot <name> <path>` line per page or state, `size=`/`budget=` per shot) through `toolbelt/preview-shot.sh`;
  `--only <name>` retakes one shot. A page behind a login is shot through `--rc` (the dashboard preview); crop
  and PDF steps stay in the module's own script. `[ev: issue #986]` `[ev: issue #1374]`
- **Every UI label a manual quotes exists in the UI:** `lint-manual-labels.sh` WARNs on a miss.
- **A translated lexicon ships as its own jar:** the Lexicon Module Builder makes an extra module installed beside
  the base module (the base jar is unchanged). `[ev: corpus B1418 §1418.1]`
- **Verify a translation in both clients:** Workbench uses one global locale (Tools › Options, then restart); a
  browser follows the user's `language` property, which must equal the lexicon folder name (`<lang>`).
  `[ev: corpus B1418 §1418.1]`
- **Lexicon text written into HTML goes through `getHtmlSafeText`**, never raw `getText` (`types/security.md` §4.3).
- **Resolution, lexicon-only modules, runtime text and the SPA's `lex!`:** `types/lexicon.md`. Two traps for a
  dashboard: the SPA's `lex.get` substitutes `{n}` only and returns an empty string for a missing key, and every
  module's lexicon is readable through the `unrestricted` `web:LexiconRpc`, so `module.lexicon` holds display text
  only. `[ev: retro devguide415-lexicons-ux-i18n Δ5]`

## Reading the station directly with BajaScript `[ev: retro t9c-reference-gaps Δ5]`
A page the station serves to a logged-in user can read the station with BajaScript instead of a custom JSON
servlet. Derivations: corpus B1306 (Subscriber, leases), B1307 (nav), B1308 (BQL/ORD from code), B1311 (tags,
relations), B1177 (BOX and the space permission), B46 (oBIX vs BajaScript vs RPC). Paths below:
`BS=organized/bajaScript/bajaScript-ux/extracted/rc` and `EX=niagara-help/devguide-examples/examples/bajaScript`, under niagara-research.
- **Resolve + subscribe:** `const sub = new baja.Subscriber(); sub.attach('changed', fn);
  baja.Ord.make('station:|slot:/...').get({subscriber: sub})`; clean up with `sub.unsubscribeAll(); sub.detach()`.
  `get()` takes `lease`, `subscriber`, `cursor` and returns a Promise. [CERT-doc] `EX/subscription.js:18-59`;
  [CERT] `BS/baja/ord/Ord.js:282-295,506-508`
- **Subscription lifetime:** `subscribe()`/`unsubscribe()` return Promises (the `ok`/`fail` callbacks are deprecated);
  a subscription lasts until the page is refreshed or `unsubscribe()` is called, so a view leaving the DOM calls
  `unsubscribeAll()`; a rejected `subscribe()` over several component spaces may still have subscribed some
  components, so check `isSubscribed()` and unsubscribe anyway; `detach()` only removes event handlers.
  [CERT] `BS/baja/comp/Subscriber.js:186-192,268-290,600-604`. For a one-shot read lease instead:
  `baja.Component.lease()` holds the subscription 10 000 ms by default (`time` overrides). [CERT]
  `BS/baja/comp/Component.js:1760-1761,1791-1800`. `toolbelt/lint-subscribe-js.sh` WARNs a `new baja.Subscriber()`
  whose file never calls `unsubscribeAll()` (G76; waiver `// lint-subscribe-js: <reason>`).
  `[ev: retro devguide415-nav-subscriptions-tags-ords Δ4]`
- **BQL with a cursor:** `baja.Ord.make("station:|slot:/|bql:select ... from ...").get({cursor: {each, limit, offset}})`.
  [CERT-doc] `EX/querying.js:21-38`. **Pitfall: `limit` defaults to 10** — a dashboard that omits it silently
  shows 10 rows. [CERT] `BS/baja/coll/tableMixIn.js:201-203,253-254`
- **BQL case rules:** `LIKE` is case-sensitive and so are slot/property names in the projection; only keywords are
  not [CERT] (B1418 §1418.3: `Pattern.java:122`, `BqlTokenizer.java:188-192`). For a case-insensitive match chain
  NEQL first: its `like` is `java.util.regex.Pattern.matches`, a whole-string regex, so a leading `(?i)` works and the
  pattern must match the full value [CERT] (`NeqlEntityEvaluator.java:276-277`); the chained
  `station:|neql:…|bql:select …` form worked live in the course [CERT-a], but its exact literal is [INFER] until
  run (open gap B1418-G1).
  A query run from the browser moves every row over the network: filter and `limit` in the query, not in the page.
  The search service, quick search and the sidebar take bare NEQL (no `neql:` prefix), return ORD links and cannot
  pipe into `|bql`; the chained ORD is the only route to a BQL projection. `[ev: corpus B1419 §1419.2 c]` `[ev: retro course-coverage Δ15]`
  `[ev: corpus B1418 §1418.3]` `[ev: corpus B1419 §1419.2 b]` `[ev: retro course-recordings Δ6]`
- **Nav tree:** `baja.nav` (a NavRoot) and `getNavChildren()` on Component / NavContainer / ComponentSpace.
  [CERT] `BS/nav.js:28-55`; `BS/baja/nav/NavContainer.js:153`
- **Tags and relations:** there is no `baja.tag` call namespace; use the Promise methods
  `component.tags()` and `component.relations()` (read-only `get(id)` / `getAll()`; a network call on a proxy
  space). [CERT] `BS/baja/comp/Component.js:2923,2972`
- **Session:** it rides the user's web login; opening a component space needs `operatorRead` on it
  `[ev: corpus B1177]`, and the station enforces the user's permissions on every call `[ev: corpus B46]`.
  BajaScript sends the CSRF token itself; your own `fetch` calls must send it (§ Critical-write step-up auth) `[ev: corpus B36]`.
- **Loading:** AMD/RequireJS only (`baja!`, `nmodule/<mod>/rc/...`, `lex!`, `css!`); the AX `<script src=bs.min.js>`
  style is gone. [CERT-doc] `niagara-help/devguide-clean/requirejs.txt:6-57`. A classic-script SPA (the
  `frontend-standard.md` format) must boot RequireJS first — the exact bootstrap from a servlet page is not
  verified [INFER].

**Decision** [INFER, from B46 and B752]:
| Need | Choose |
|---|---|
| Read/subscribe a few slots from a page or bajaux view the station serves; live push; the user's own permissions | BajaScript direct |
| Cross-origin or off-station client, server-side aggregation, validated writes with audit, a classic-script SPA | servlet JSON (this guide's servlet-SPA) |
| Off-station read-only consumer | oBIX Watch (`types/data-access.md` § 6) or OPC UA — `driver-authoring.md` § 10 |

`scaffold-module.sh --type bajascript-data` emits this form: a bajaux widget that makes one server-side call, one batch resolve
and holds one `Subscriber` it releases on destroy (`templates/bajascript-data/README.md`). `[ev: issue #1547]`

## Web-tier exemplars — where the Tridium pattern lives (DUX-WEB1)

This section documents the web tier from OUR modules; the Tridium exemplar for each aspect is in the corpus — reach for it, do not re-derive: servlet routing (`BWebServlet`/`BServletView`) → B29; hx views (`BHxView`/`BHxProfile`/`HxOp`) → B433; module `rc/` web resources + `module://<mod>/rc/…` ORDs → B5/B752; `@AgentOn` web agents (`BIJavaScript`+`JsInfo`) → B752/B421; Tridium-servlet CSRF (`CsrfGuard`/`CsrfProtectedFilter`) → B58 (vs our hand-rolled `X-Requested-With` guard, B763); JSON/REST response shaping → B16/B66, B361–B364, B604, B509. `[ev: corpus B791]`

**B957 — `BBajaScriptTypeExt` type-extension recipe (custom `BSimple` values):**

A dashboard does NOT need this unless it has custom typed values (e.g. a `BSimple` with a non-trivial
codec that must round-trip between Java and the browser). When it does, the wiring is:

- **Java bridge:** a `@NiagaraSingleton` class `extends BBajaScriptTypeExt implements BIOffline`, annotated
  with `@AgentOn(types="moduleName:TypeName")`. Override `getTypeExtJs(Context)` to return
  `JsInfo.make(BOrd.make("module://…/rc/baja/Type.js"), BMyModuleJsBuild.TYPE)`. `BIOffline` makes the type
  usable in the browser even with no live station behind it.
- **Build singleton:** a companion `@NiagaraSingleton` class `extends BJsBuild`, passing
  `super("moduleName", BOrd.make("module://…/rc/moduleName.built.min.js"))` — names the minified bundle.
- **JS side** (`rc/baja/Type.js`): `define(['baja!'], function(baja) { class MyType extends baja.Simple
  { … } })`. Registration is **implicit** — driven by `@AgentOn` in Java; never call `baja.registerType()`
  by hand.
- **Build deps:** `api("Tridium:bajaScript-ux")`, `api("Tridium:js-ux")`, `api("Tridium:web-rt")` (the last
  provides `BIOffline`/`JsInfo`/`BJsBuild`).
- **Gradle→Grunt bridge:**
  `tasks.named<GruntBuildTask>("gruntBuild") { tasks("babel:dist","copy:dist","requirejs") }`.

`[ev: corpus B957 §957.1–957.4, §957.6]`

## ModuleB divergences from the Tridium web pattern (DUX-WEB2)

- **CSRF via a hand-rolled `X-Requested-With` check inside the pure `route()`** (B763) rather than the framework `CsrfProtectedFilter`/`CsrfGuard` (B58) — a DELIBERATE, STRONGER-than-vendor divergence (vendor bajaux treats `requiredPermissions` as visibility-only and skips server RBAC, B752); keep it, note it as intentional. `[ev: corpus B791/B763]`
- **PUNCH-LIST: the RBAC decision is COLLAPSED into a Baja-bound helper** (ModuleB) where my-module-ux keeps a pure-vs-Baja seam — re-split so the write-auth decision is Niagara-free/unit-testable. `[ev: corpus B763]`

See also: `docs/module-best-practices.md` §2 (the X-Requested-With rule + the CSRF-guard↔header pairing).

## RT↔UX↔WB triangle — same rt data, three surfaces (B1061 §1061.5) `[ev: retro wb-vendor-ux-rt-wb-pattern-deltas Δ12]`

When a module ships a `-ux` profile, document the **RT↔UX↔WB triangle** explicitly: all three surfaces (rt slots, ux dashboard, wb manager/view) read/write the SAME rt data, but each surface has a different audience, protocol, and update path.

| Surface | Audience | Protocol | Update path |
|---------|----------|----------|-------------|
| **RT (`-rt`)** | Control logic, station | Baja slot writes / `BLink` | In-process, synchronous |
| **UX (`-ux`)** | Browser operator | REST-poll → JSON → SPA render | Servlet → `BComponent.get()` |
| **WB (`-wb`)** | Engineering / commissioning | Baja property-sheet / manager view | `doLoadValue()` / `doSaveValue()` |

**Rule:** the module README (or the facade Javadoc) MUST list which rt slots are exposed on EACH surface and why, so an integrator does not duplicate writes or miss a surface. A slot that is OPERATOR-writable on the UX dashboard but read-only in Workbench (or vice versa) is a deliberate policy choice that must be documented. `[ev: corpus B1061 §1061.5]`
