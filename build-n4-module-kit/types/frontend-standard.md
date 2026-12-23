# Type: frontend standard (servlet-SPA `-ux` dashboards) — SEED

The single frontend standard for the browser side of a dashboard module (`-ux` `src/rc/`). The
servlet, reader, facade, RBAC and deploy rules stay in [`dashboard.md`](dashboard.md); this file
covers structure, naming, data, memory, transfer and library choice for the SPA itself.
`[ev: retro dashboard-frontend-standard Δ1]`

Context the generic web rules are adapted to: no framework and no bundler by default, a fixed kiosk
WebView (Chromium 83 at 1280×800 on the HMI panel), 24/7 unattended runtime, ~5 s REST polling, a
Niagara `BWebServlet` as the only backend. Rules that only constrain one audience carry a profile tag.

## Profiles — tag every rule `[ev: retro dashboard-deployment-profiles Δ1]` `[ev: retro dashboard-deployment-profiles Δ2]`

One servlet dashboard can serve two audiences. Declare the module's `ui_profile` (BUILD-STATE row +
module docs, see `BUILD-STATE.src.md` § How to read this file; `toolbelt/kit-state.sh build-state` prints the ledger) before writing a rule or a line of CSS.
This section is the single definition of `ui_profile`; `BUILD-STATE.md` and `dashboard.md` reference it.
`[ev: retro dashboard-deployment-profiles Δ1]`

| `ui_profile` | Audience | Browser floor |
|---|---|---|
| `hmi` | the HMI panel: one kiosk WebView, touch, 1280×800, 24/7, nobody reloads it | Chromium 83 |
| `lan` | anyone on the site LAN with their own browser (desktop/laptop/tablet/phone), several concurrent users, each with their own Niagara login, intermittent use | current evergreen Chrome/Edge/Firefox/Safari |
| `both` | both of the above | see below |
| `unknown` | a module that predates the field (honest, not a default); record the real value the first time its `-ux` is touched | not declared: the tools enforce no profile (`rc-scan.sh` browser-floor stays WARN) |

- `both` with ONE build ⇒ the HMI floor governs everything (Chromium 83, the panel CSS rules in
  `dashboard.md` § HMI kiosk). Alternative: two entry points, `hmi.html` (panel) and `index.html`
  (LAN), sharing `js/` with a per-entry `config.js`, each linted against its own floor.
- Tags used below: **[both]** applies to every profile; **[HMI]** applies to `hmi` and to a
  single-build `both`; **[LAN]** applies to `lan` (and to the LAN entry point of a two-entry `both`).
- No Mobile Web Profile, Mobile Px or AX Mobile app in a new module: deprecated since Niagara 4.6 ("you should not
  use it for any new projects"); a phone-usable module is a responsive view under `lan`. The BOX server cache
  (default Medium; higher costs memory) is station tuning, not a module setting. [CERT-doc] niagara-help 4.15.6.20
  `guides-clean/Mobile/Preface-22B940F3.txt:9` "NOTE: With the release of Niagara 4.6, Mobile", `guides-clean/Graphics/AboutTypesOfPxTargetMediaGraphicsN4-504311E0.txt:23-27,64` "Mobile PxMedia (obsolete)",
  `guides-clean/Mobile/IncreasingBOXCacheToImprovePerforma-C3698B81.txt:15,27` "NOTE: Increasing the server cache consumes more memory.". Owed lint: G78 `mobile-deprecated`.
  `[ev: retro devguide415-r2-web-ui-hmi Δ9]`
- A rule without a profile tag is not folded into this file. `[ev: retro dashboard-deployment-profiles Δ2]`

## Rule set `[ev: retro dashboard-frontend-standard Δ1]`

### 1. Layout and visual consistency
- [both] Fixed shell: header (logo, site/area name, global status, active alarms, active write
  session) → nav → content. On the HMI the nav is a top bar; a LAN dashboard may add a side nav and
  responsive breakpoints.
- [both] One design-token set in `css/base.css` (`--ok`, `--warn`, `--alarm`, `--offline`,
  `--manual`, spacing, radii, fonts); no hard-coded colors outside it.
- [both] Station theme: a servlet SPA gets no theme CSS from the station. To follow the station's theme, link
  `/module/web/rc/theme/theme.css` and `/module/theme<Name>/ux/theme.css` before `css/base.css`; otherwise
  `base.css` alone defines the look (`types/theme.md` § 7). `[ev: corpus B1349 §1349.2]`
- [both] One component per visual pattern (button, chip, card, table row, modal, HOA selector,
  toast), styled once and reused everywhere.
- [HMI] Target the panel resolution exactly (1280×800); no page scroll (budget in `dashboard.md`
  § HMI kiosk).
- [both] No decorative animation; motion only as feedback for a state change.

### 2. Structure and organization
- [both] File layout per § Component layout below: `index.html` is markup only; no inline
  `<style>`/`<script>` beyond a boot tag. `[ev: retro dashboard-rc-file-split Δ1]`
- [both] Layers: services (transport) → store (normalize/validate) → components/pages (DOM) →
  `main.js` (wiring). Render never fetches; services never touch the DOM.
- [both] No free globals: each file exposes one namespace object; live state lives in one store.
- [both] Functions stay under ~60 lines with one responsibility each; no dead code, no commented-out
  code, no temporary `console.log`. Gated by the kit ESLint config (§ Enforcement).
  `[ev: retro dashboard-frontend-standard Δ4]`

### 3. Naming
- [both] Identifiers in English (camelCase functions/variables, PascalCase constructors,
  UPPER_SNAKE constants); user-visible text in the site's operator language, kept in one
  `strings.js` table. Files are kebab-case (`room-detail.js`).
- [both] No magic numbers or ordinals: name every enum map (`HOA = {AUTO:0, ON:1, OFF:2}`) and
  every sentinel ("0 = disabled") once, matching the rt contract.
- [both] Slot keys come from one `slots.js` table, never built by string concatenation spread
  through render code.

### 4. Data and state
- [both] No hard-coded site data (rooms, equipment, limits, names) that the station can provide;
  static layout config (positions, images) lives in one frozen config file.
- [both] Poll cycle: fetch → validate (plain object, expected keys/types) → build one immutable
  model → commit once → render. Report parse/contract errors separately from transport errors.
- [both] Accessors are fail-closed: a missing value or a missing status is "no data", never "ok".
- [both] Never persist server-owned state in `localStorage`; browser storage only for per-viewer
  conveniences (last tab).
- [both] Time series store `(t, v)` pairs (or explicit nulls) so a sensor gap never misaligns
  timestamps.
- [both] A history chart holds each value until the next record and the last value to the chart end, and reads every
  series at the cursor time (`valueAt`), never by array index; `held()` / `valueAt()` and their test are in
  `dashboard.md` § Charts on an HMI. `[ev: issue #822]` (K1)

### 5. Network and transfer
- [both] One `apiFetch` helper (base URL, `X-Requested-With`, timeout, error mapping); no `fetch`
  anywhere else. Timeout and scheduling rules: `dashboard.md` § Poll loop reliability.
- [both] No overlapping polls; poll scope follows the visible page; secondary data (alarms) at its
  own slower cadence.
  The scaffold's `store.js` is the shape: a `setTimeout` scheduled after each read settles, one `inFlight` flag, and a
  `visibilitychange` pause that clears the timer while the page is hidden and reads at once when it is shown again.
  rc-scan `setinterval-async` flags `setInterval(<name>)` when `<name>` is `async` or starts a `.then` chain or a
  `fetch(`. `[ev: issue #1563]`
- [both] `apiFetch` tells an ended session (a redirect to `/login`, or HTML where JSON was expected) from a failure:
  it stops every poller, shows one message and goes to login once (`dashboard.md` § Poll loop reliability).
  `[ev: issue #1362]`
- [both] A poll repaint that rebuilds a scrolling page restores its scroll position: after the render, after an
  async render, and on later frames while the content grows back; operator input (wheel, touch, key) cancels the
  restore. A repaint that clears a scroll container with no restore is a defect. Enforced as an advisory:
  `toolbelt/lint-poll-scroll-restore.sh` WARNs a `*.html`/`*.js` file whose poll callback (or a function it calls)
  clears a container (`innerHTML = ""`, `replaceChildren()`, `.empty()`), that shows a scroller
  (`overflow: auto|scroll`) and that reads or sets no scroll position at all. It is one lexical file at a time, so
  a scroller styled in a separate stylesheet or any scroll call elsewhere in the file silences it; a webtest that
  scrolls, repaints and asserts the position remains the full check. `[ev: issue #909]` (retro R9 ΔB1)
- [both] Images ship as separate cacheable files under `rc/img/`, referenced with `?v=`; measure
  page weight before reasoning about performance (base64 data URIs made ~95% of one audited page).
  Budgets are stricter on the HMI.
- [both] A bundled `dist/*.js` over 300 KB ships a deterministic `.gz` twin that the servlet serves with
  `Content-Encoding: gzip` and `Vary: Accept-Encoding` (`dashboard.md` § Static serving).
  `[ev: retro kit-gzip-bundle-writer-briefs Δ2]`
- [both] **When to bundle scripts:** the default is no bundler: classic scripts in `rc/js/` loaded one by one (the
  fixture's six), because it needs no build step and the logic stays testable with Node. Bundle (one concatenated or
  Vite output under `rc/dist/`) when ANY of these holds: more than 10 first-party script files load on first paint;
  the first-party scripts of first paint add up to more than 300 KB; or a build step exists anyway (TypeScript, a
  framework, § Technology choices). Thresholds confirmed by the kit maintainer (2026-12-14). `[INFER: each file is
  one more request on a JACE web server, and a kiosk reloads the shell on every recovery, so the count and the bytes
  of first paint are what to cap]` A bundle takes the same
  `?v=<defaultModuleVersion>` as any asset (or a content hash in its name), gets the `.gz` twin above, never contains
  `rc/vendor/` code (the vendor-floor lint reads that directory on its own), and its source stays in the repository.
  `[ev: issue #1563]`
- [both] The generated `dist/` bundle goes in its own commit (or out of the review candidate): a whole-feature
  review that includes it stops with `lens_context_budget_exceeded` (`BUILD-LOOP.md` §0.c).
  `[ev: issue #919]` (retro R11 ΔB4)
- [both] No secrets in JS; config (base path, poll period, timeouts) in one `config.js`.

### 6. Writes and commands
- [both] Validate client-side before sending (type, range from the slot facets, required); the
  server re-validates (DWS1 in `dashboard.md`).
- [both] Confirmation dialog for critical commands (equipment ON/OFF, alarm reset, setpoint outside
  the normal band, delete).
- [both] A write is pending until the server confirms it; a rejected value is shown as rejected,
  never silently reverted by the next poll. Optimistic UI only with a pending flag and a rollback.
- [both] Hiding a button is UX, not security: authorization is server-side (`dashboard.md`
  § Critical-write step-up auth).

**BajaScript call forms.** `Complex.set` takes ONE object literal, `{slot, value}`, and the value must be a baja value:
`comp.set({ slot: 'outsideAirTemp', value: baja.Double.make(23.5) })`. A call such as `p.set(23.5)` cannot work on any
version: the argument is not an object literal, so `slot` and `value` are undefined, and on a production station (where
argument validation is off) the error is "Cannot read properties of undefined (reading 'getName')"; with validation on
it is "Invalid argument (undefined), expected Slot". A bare JavaScript number is rejected even in the literal form ("Can
only set BValue Types as Component Properties"). A module that meets that message must not conclude that "set is broken
on this platform version", mark the call broken for the page and fall back to its own REST route for good: the cause is
the call form, and a permission denial is not a transport error either. `ok:` and `fail:` callbacks are "(Deprecated:
use Promise)", `baja.lex(` is deprecated for the lex module and `getValueOf()` for `encodeToString()` or a typed getter.
`toolbelt/lint-bajascript-calls.sh <src-root>` WARNs a one-argument `.set(` that is not an object literal, a
slot-and-literal value, an `ok:`/`fail:` callback, `baja.lex(` and `.getValueOf(` in a module `.js` file that names
`baja` (`// bajascript-ok: <reason>` on the line above silences one row). [CERT-doc]
`niagara-help/devguide-clean/jsdoc/bajaScript-ux/baja.Complex.txt:1071-1104` (`set(obj)`: "Type must extend
baja:Value"); `baja.txt:1108-1124` (`baja.lex` deprecated). `[ev: code Complex.js:663-667,710]`
(block 171 §171.2 of the niagara-research corpus) `[ev: issue #1261]` The `webdev` flag that turns validation on is
`[INFER]` off on a production station.

### 7. Rendering, memory and 24/7 operation
- [both] Render only the visible page; hidden pages are marked dirty and rendered on show.
- [both] Patch interactive panels in place; never rebuild a panel that holds focus or an active press.
- [both] Cache DOM references; write text/classes only on change; batch reads before writes in one
  `requestAnimationFrame`.
- [both] Every timer and listener has a known owner and is created once; buffers are bounded and
  the cap is documented.
- [HMI] Unattended recovery after a station restart (see the kiosk checklist in `dashboard.md`
  § Poll loop reliability). [LAN] Recovery is the user's reload plus session handling (§ LAN profile).
- [both] Boot order of a dashboard with a 3D scene: create the dashboard first, then the 3D scene. Build the 3D in
  phases and release one frame (`requestAnimationFrame`) before each phase, so the page stays responsive. The
  loading overlay covers only the 3D view, never the dashboard. Print each phase's timing to the console.
  `[ev: issue #896]` (retro R7 ΔK6)

### 8. Robustness and security
- [both] Server-derived text goes through `textContent` or an `esc()` helper only — never
  concatenated into `innerHTML`.
- [both] No swallowed errors; log on state transitions, not on every failed poll.
- [both] User-facing errors are plain operator-language messages; technical detail goes to the console.
- [both] Operator text from a module lexicon in the browser (`lex!`; lexicon content is public): `types/lexicon.md` § 4.

### 9. Industrial states and units
- [both] One state vocabulary with one visual treatment everywhere (online, off, on, alarm, manual,
  automatic, defrost, no communication).
- [both] Never rely on color alone: state text or an icon accompanies the color.
- [both] One formatter per unit (°C 1 decimal, psig 0-1 decimal, A 1 decimal, h integer, durations
  `h:mm`); dates/times in the site locale, 24 h, via native `Intl`.

### 10. Accessibility and touch
- [both] Labels on every input; touch targets ≥ 44 px. [HMI] Contrast is checked on the panel, not
  the desktop.
- [both] Error feedback persists until acknowledged (a 3 s toast is too short on a kiosk).
- [both] Contrast is a property of a token PAIR (text on the background it sits on), so it is checked pairwise and
  mechanically, never by eye. The SPA ships a WCAG AA contrast check next to its Node tests (Playwright over each
  screen: the colour of every visible text node against the first opaque background above it, with any ancestor
  `opacity` blended in; disabled controls are exempt; 4.5:1, or 3:1 for large text, 24 px or 18.66 px bold).
  `[ev: retro delivery-guards-and-ui-contrast Δ4]`
- [both] A theme change re-maps EVERY colour token the screens consume: list the consumers with a grep before the
  change (`grep -rn 'var(--<token>' src/rc/`) and pair each text token with the backgrounds it may sit on. A token
  left on the old theme is a contrast defect: a light theme that re-mapped every legacy token except the status-bar
  background left instruction text on a dark bar at about 1.3:1, in 10 of 10 screens.
  `[ev: retro delivery-guards-and-ui-contrast Δ5]`
- [both] Faded state (pending, done, disabled-looking items) is a muted colour that still meets 4.5:1 on its
  background, never `opacity` on text: `opacity` multiplies the contrast down below the floor and the check above
  has to blend it back. `[ev: retro delivery-guards-and-ui-contrast Δ6]`

### 11. Quality, tests and versioning
- [both] Pure logic (classification, unit conversion, timing) is unit-tested in Node (DJS1);
  source-structural JUnit tests only for wiring.
- [both] Run the node tests by FILE, never by directory: `node --test <Module>-ux/srcTest/rc/*.test.js` (one glob
  per directory that holds tests; `.cjs` files the same way with `*.test.cjs`). `node --test <dir>` fails on
  Node 22: it loads the directory as a module and reports no test. `report-module.sh` row `js-tests` runs the form
  for every `-ux` part (below). `[ev: issue #1124]`
- [both] Bump `defaultModuleVersion` on any `rc/` change; the API contract is versioned and the SPA
  tolerates unknown keys.
  `toolbelt/lint-ux-version.sh <module-root>` FAILs a `?v=` that differs from it and WARNs one that is missing.
  A `-[0-9a-f]{8,}.(js|css|mjs)` name (`dist/main-18a30d6b12.js`) is content-addressed and needs no `?v=`. An app
  built and versioned apart (a bundled view in an `<iframe>`) declares it in a scanned file with
  `<!-- ux-version: app3d/ = 1.1 -->`: the iframe and the preloads under `app3d/` must all carry `?v=1.1`
  (`subtree-version` FAIL otherwise). A `?v=` built in JavaScript (`"view3d.html?v=" + VERSION`) is read: a
  `var|let|const VERSION = "1.2"` of the same file is judged like a literal `?v=`, an unresolved name is a
  `dynamic-version` WARN (check by hand).
- [both] No large change goes to a station without review, the verify gate and a preview pass.

## Component layout (`rc/`, classic scripts, no bundler) `[ev: retro dashboard-frontend-standard Δ11]` `[ev: retro dashboard-rc-file-split Δ1]`

The React-style tree (`components/ pages/ services/ hooks/ types/`) mapped onto plain classic
scripts — same separation, no build step. Applies to NEW servlet-SPAs; a deployed single-file SPA is
split only as its own explicitly requested, behavior-neutral work unit.

```
rc/
  index.html                 markup + ordered <script src="...?v=X.Y.Z"> (no inline blocks beyond a boot tag)
  css/  base.css (tokens, reset) · layout.css · components.css
  img/  separate image files, referenced with ?v=
  vendor/ <lib>-<version>.min.js + LICENSE + rc/vendor/VENDORED.md + rc/vendor/THIRD-PARTY.md (§ Vendored libraries)
  js/
    config.js                pollMs, timeouts, base path (one object)
    types.js                 JSDoc @typedef Room, Compressor, Alarm, WriteResult (tsc --checkJs --noEmit)
    slots.js                 slot-key table matching the reader's slot arrays
    services/ api.js (apiFetch, the only fetch) · equipment.service.js · alarms.service.js · setpoint.service.js
    store.js                 poll loop + validate + immutable model + subscribe()   (the "hooks" role)
    watchdog.js              reload / recovery
    components/ header.js · status-badge.js · metric-card.js · equipment-card.js
                alarm-table.js · trend-chart.js · hoa-selector.js · toast.js
    pages/ one file per nav tab
    nav.js                   tab switching
    main.js                  boot only: wire store → visible page
```

- [both] A component is a pure function `(container, slice) → void` that patches the DOM.
- [both] A page composes components and subscribes to the store only while it is visible.
- [both] Services never touch the DOM; only `services/api.js` calls `fetch`.
- [both] `types.js` holds JSDoc typedefs checked with `tsc --checkJs --noEmit` in WSL (no TypeScript build).
- [HMI] Classic scripts plus the DJS1 dual-export shim, not ES `type="module"`; load order is
  explicit in `index.html` (`dashboard.md` § HMI kiosk). [LAN] A LAN-only SPA may use ES modules.
  `[ev: retro dashboard-rc-file-split Δ4]`
- [both] Serving the split needs no Java change in a DashboardDispatch-style router — verify per module
  (`dashboard.md` § ux — servlet + SPA). `[ev: retro dashboard-rc-file-split Δ3]`
- [both] A new dashboard starts split: `scaffold-module.sh --type dashboard` emits `rc/index.html` (markup and the
  ordered `<script src>` list, no inline script) plus `js/config.js`, `js/services/api.js` (the only `fetch`, with
  the XHR header and an abort timeout), `js/store.js` (poll loop, state, subscribe, one reload when reads
  succeed again after `reloadAfterMs` without one), `js/components/status.js`, `js/pages/home.js` and
  `js/main.js` (boot), each a classic script with the DJS1 shim; its
  `<module-root>/MODULE-MAP.md` lists them in a `frontend-data` row (services,
  store, config) and a `frontend` row (markup, boot, components, pages). `[ev: retro modularity-gaps Δ4]`

## Technology choices `[ev: retro dashboard-frontend-standard Δ12]`

| Situation | Use | Why |
|---|---|---|
| On-station HMI / station web UI (JACE or Supervisor) | Niagara servlet (`BWebServlet`) backend + static SPA in `-ux` `rc/` | The station already owns auth, alarms, histories and points; a JACE JVM is Java 8 Compact3, so Spring Boot cannot run there (`third-party-libraries.md`) |
| Small/medium SPA (today's dashboards) | Plain JS classic scripts + JSDoc types + ESLint (§ Component layout) | No build step; loads on Chromium 83; logic testable with Node |
| Large NEW SPA with many screens or 3D | Vite + TypeScript (optionally React/Preact) built OUTSIDE gradle into a pre-built bundle in `src/rc/`, `build.target` = the panel engine (`chrome83`), bundle budget enforced in preview | Components and typed contracts; served by the pre-built bundle recipe (`dashboard.md` § JS build strategy) |
| Charts on the panel | Hand-rolled SVG (`dashboard.md` § Charts on an HMI) or a small vetted library (§ Vendor catalog) | Large chart libraries add hundreds of KB to a panel that reloads the shell |
| Charts in a Px/Hx page or a `lan` view | The stock webChart `ChartWidget`, or `/webChart/query/data/<ord>` from the SPA | Server-side query under the user's read permission, no library to vendor (`dashboard.md` § Charts on an HMI) `[ev: retro devguide415-r2-web-ui-hmi Δ8]` |
| Live data inside the station | REST polling (~5 s) through the servlet | No BOX/Fox subscription in a plain `BWebServlet` |
| Off-station, multi-site or cloud viewer | Separate frontend + its own backend reading oBIX; writes through one gated write service | Different trust boundary; never expose the station to browsers directly |
| Styling | CSS design tokens (§ 1); utility-CSS frameworks only with a framework build | Utility CSS needs a build step |

- [both] Decision rule: a framework does not replace the backend — in a module the backend is the station.
  Pick a framework only when the SPA size justifies a build pipeline, and always target the panel
  engine. [LAN] A LAN-only SPA may target evergreen browsers.

## Vendored libraries `[ev: retro dashboard-frontend-standard Δ14]`

- [both] A browser library lives as separate files in `rc/vendor/<lib>-<version>.min.js` plus its
  LICENSE file, pinned, loaded with `?v=`. Never paste it inline into `index.html`; never fetch it
  from a CDN at runtime (the panel and many site LANs have no internet).
- [both] A deprecated build (e.g. the three.js legacy global `build/three.min.js`, deprecated since
  r150) is recorded with a migration note next to its pin in `rc/vendor/THIRD-PARTY.md`.
- [HMI] Every vendored file passes `toolbelt/lint-vendor-floor.sh <rc-dir>` on every library bump:
  it must parse as an ES2020 classic script (FAIL otherwise — one unparsable file breaks the whole
  page on the panel) and each API above the floor (WARN — it may be feature-guarded) is reviewed.
  Record the verdict (`vendor-floor: clean` or the accepted WARN list with the reason) next to the
  pin in `rc/vendor/THIRD-PARTY.md`. [LAN] A LAN-only build may record the WARNs as accepted.
  `[ev: retro dashboard-frontend-standard Δ16]`
- [both] `rc/vendor/VENDORED.md` lists every vendored file: a markdown table with one row per file, its path below
  `rc/vendor/` (forward slashes), the library, its version (a three.js r-number such as `r161`, or a semver such
  as `1.4.2`) and the source URL it was fetched from:

  ```
  | File | Library | Version | Source URL |
  |---|---|---|---|
  | OrbitControls.js | three.js | r160 | https://example.org/three/r160/examples/OrbitControls.js |
  ```

  `rc/vendor/THIRD-PARTY.md` keeps the licence, the deprecation note and the verdict; `rc/vendor/VENDORED.md` is the
  table the lint reads. Update the row in the same commit as the file.
- [both] A library has defects that a build and a test do not show. `toolbelt/lint-vendored.sh <rc-dir>` WARNs a
  listed file whose library and version are in the kit's known-defects table (`data/vendored-defects.md`: library,
  file pattern, affected versions, defect, fix). The first row: three.js `OrbitControls*.js` below r161 zooms wrong
  at `devicePixelRatio` < 1 (the issue's evidence). It also WARNs a file under `rc/vendor/` that no row lists, and
  vendor files with no `rc/vendor/VENDORED.md`. Fix: upgrade to the fixed version, or add the row. Add a table row
  when a library defect reaches a station. `[ev: issue #1123]`
- [both] Vendored code belongs under a path segment named `vendor` (`rc/vendor/...`): ESLint skips `vendor/`, `ext/` and
  `*.min.js`. A library kept under another name (`rc/app/lib/three/` with its `LICENSE`) is a **third-party root**: a
  directory below `rc/`, outside `vendor/` and `ext/`, that holds a `LICENSE`, `LICENCE`, `COPYING` or `NOTICE` file, or
  that `rc/vendor/THIRD-PARTY.md` names with a line `vendored-root: <path below rc>` (for a library that ships no
  licence file; the path is a plain directory name, no glob character, never under `vendor/`, `ext/` or a dot entry).
  `report-module.sh` has ESLint ignore the root and names it with one WARN row `vendored code outside vendor/: <root>`
  instead of one FAIL per upstream style rule; `lint-vendor-floor.sh` parses its `*.js`, `*.mjs` and `*.cjs` files at
  the ES floor, and `lint-vendored.sh` checks them against `rc/vendor/VENDORED.md` and the known-defects table, where
  the ledger row names the file by its path below `rc/` (`| app/lib/three/OrbitControls.js | three.js | r160 | <url> |`).
  `[ev: issue #1354]`
- [both] For `Demo-ux/src/rc`, the module's `BUILD-STATE.md` beside `Demo-ux/` can also declare roots in its
  single `module: Demo` envelope. Write `vendored_roots: app/lib/three, lib/charts` at column zero. Paths are
  relative to `src/rc`, comma-separated, and must name existing directories without symlinks, glob characters,
  dot segments, `vendor/` or `ext/`. Unsafe or missing paths are ignored. Omit the field or use `unknown` to
  declare nothing. An empty list item, repeated field or ambiguous envelope invalidates the entire declaration.
  The physical UX directory determines which module ledger applies, even when entered through a symlink.
  Licence files and `rc/vendor/THIRD-PARTY.md` still count independently. `[ev: issue #1568]`

## Vendor catalog `[ev: retro dashboard-frontend-standard Δ15]`

One recommended library per need. Method: files pulled from the npm tarballs, sizes measured
(raw / gzip -9, KB), syntax parsed with acorn, API floor from MDN browser-compat-data. "C83" is a
static scan only — nothing was run on the panel yet, so the first use of each library needs a panel
smoke test. The pinned versions are the [HMI] picks; [LAN]-only modules may use current versions.

| Need | Pick (pinned) | Size raw / gz | C83 | License | Notes |
|---|---|---|---|---|---|
| 3D | three.js **r160** `build/three.min.js` (global) | 670 / 166 | yes | MIT | Last global build (removed in r161). Later path: ESM ≤ r183 with addon imports rewritten to relative paths (no import maps before C89); r184+ needs esbuild `target: chrome83`; r163+ needs WebGL2 (panel GPU support unverified). |
| 3D models | GLB as a separate file in `rc/models/`; meshopt decoder (29 KB) if compression is needed | — | — | — | Base64 costs +33% and blocks caching; the Draco decoder (~1 MB) is too heavy for the panel. |
| Trends | uPlot **1.6.22** IIFE + CSS | 45 / 19 | yes | MIT | 1.6.23+ uses `??=` (fails C83). |
| Charts (desktop) | Chart.js 4.5.1 UMD | 209 / 70 | yes | MIT | ECharts 6.1 = 1,122 / 368, too big for the panel. |
| Gauges | canvas-gauges 2.1.7 | 45 / 14 | yes | MIT | P&ID symbols (valves, pumps): hand-rolled SVG. |
| Plan pan/zoom | svg-pan-zoom 3.6.2 | 30 / 8 | yes | BSD-2 | Native Pointer Events, not Hammer.js (unmaintained). |
| Alarm table | Grid.js 6.2.0 | 53 / 17 | yes | MIT | List.js 2.3.1 (19 / 6.5) for simple filters; Tabulator only on desktop. |
| Sanitization | DOMPurify 3.4.16 | 29 / 11 | yes | MPL-2.0 OR Apache-2.0 | Record the Apache-2.0 election for closed deliverables. |
| Components without build | Preact 10.x UMD + hooks + htm 3.1.1 | ≈ 28 / 12 | yes | MIT / Apache-2.0 | Preact 11 has no UMD; lit 3.x and model-viewer ≥ 4.1 use `??=` (fail C83). |
| Icons | Lucide 1.49.0 sprite, trimmed to the icons used | 517 KB full | — | ISC | Never ship the full sprite. |
| Dates/numbers | native `Intl` (C83 has DateTimeFormat, RelativeTimeFormat, PluralRules, ListFormat, DisplayNames) | 0 | yes | — | dayjs 1.11.23 (7 / 3) only if `Intl` falls short. |

- [HMI] Rejected for the HMI: Babylon.js (8.6 MB raw), ECharts (size), model-viewer ≥ 4.1 and lit 3
  (syntax above C83), petite-vue (unmaintained), zod (unmeasured; hand-roll contract validation).
- [HMI] Budget proposal: the whole `rc/vendor/` ≤ 600 KB gz (the full pick list ≈ 280 KB gz with
  three.js, ≈ 115 KB without).
- [HMI] Not verified: runtime on the real panel, WebGL2 on the panel SoC, feature-guarded call sites
  (`replaceAll` in Tabulator, `toSorted` in Alpine), performance claims.

## LAN profile `[ev: retro dashboard-deployment-profiles Δ3]`

Rules that only the `lan` audience needs (the kit had none before — every earlier frontend rule was
written for the panel):

- [LAN] Responsive at ~360 / 768 / 1280+ px; no hover-only interaction (tablets).
  Mechanized by `rc-scan.sh` `responsive` (§ Enforcement): viewport meta, an `@media` width query, no fixed
  `width` above 360px. Runtime check: `toolbelt/hmi-sweep.js --url <page> --profile lan` (360/768/1280 px) fails
  a horizontal document scroll; `--widths W1,W2,...` sweeps custom widths, each row names its `width=`.
- [LAN] Pause polling on `visibilitychange` while `document.hidden`; resume with an immediate poll.
  `toolbelt/lint-spa-poll-rate.sh` WARNs a `setInterval` or a recurring `setTimeout` under 2000 ms (`--min-interval-ms`)
  in a file whose `visibilitychange` handler does not pause it, and an interval it cannot read as a number or a const;
  the feature document states the requests per minute per open tab (§ Poll budget of its template).
  `[ev: issue #1207]` `[ev: corpus B1474 §1474.7 K8]` `[ev: corpus B806 §806.5]`
- [LAN] Handle session expiry: a 401 shows a re-login prompt, never a silent retry loop.
- [LAN] Write audit uses the real Niagara user — per-user attribution is possible only here (the
  panel runs one shared login).
- [LAN] State the load budget per site: open sessions × payload / poll period.
- [LAN] HTTPS with the station certificate; document the self-signed-certificate warning for the
  client.

## Prototype → module `[ev: retro dashboard-frontend-standard Δ13]`

- [both] A standalone design HTML (simulated data) is DECOMPOSED into § Component layout when it
  becomes a module: live data enters as the `services/` + `store.js` layer, never as an appended
  block that reassigns the prototype's global functions. The simulation mode survives only as a mock
  service selected by `config.js`. Complements the "module is the SKELETON" rule in `dashboard.md`
  § Extending an existing dashboard.

## UI API changes across NRE versions `[ev: retro t9c-reference-gaps Δ3]`

Our `-ux` modules target 4.13, 4.14 and 4.15 stations. A classic-script servlet-SPA (this standard) uses
no Tridium UI API, so the list below binds only code that imports bajaux / webEditors / BajaScript or ships
Px. Source: the devguide `ui/uiChangelog` page — read the copy of the NEWEST release you target
(`niagara-help/versions/4.15.6.20/devguide-clean/ui/uiChangelog.txt`, cited `CL:` below; the default
`devguide-clean` copy stops at 4.14). The page lists 4.10 to 4.15; corpus B1303 records that no block covers it.

| Since | Change that breaks or alters `-ux` code | Action | Cite |
|---|---|---|---|
| 4.13 | `Widget.load()` rejects until `initialize()` resolves; `doChanged()` waits for it too | chain `initialize().then(() => load(v))` | [CERT-doc] `CL:297-336` |
| 4.13 | a custom `BIBajaScriptTypeExt.encodeToJson()` must return an array of arrays | update the encoder (B957 type-ext recipe in `dashboard.md`) | [CERT-doc] `CL:390` |
| 4.13 | `BIWebResource` / `BCssResource`: a `BJsBuild` can declare its CSS | declare CSS on the build, drop manual `<link>` loading | [CERT-doc] `CL:349-357` |
| 4.14 | `makeCommands()` moved from `DriverMgr` to `Manager` and is async | `return Promise.resolve(super.makeCommands()).then(c => [...c, mine])` | [CERT-doc] `CL:152-171` |
| 4.14 | `MgrCommand` flags replace `isShowInActionBar` and mixin use (deprecated) | pass flags | [CERT-doc] `CL:175-177` |
| 4.14 | Manager New/Add/Edit/Match now call save; `PropertyColumn` formats with slot facets | re-test manager edits and column text | [CERT-doc] `CL:181-189` |
| 4.14 | `spandrel.jsx` returns a Thenable, not data | await it | [CERT-doc] `CL:217` |
| 4.15 | `UxModel`/`BindingList` moved to `bajaux/model/...` (old ids deprecated) | change the AMD ids | [CERT-doc] `CL:10-14` |
| 4.15 | UxModel.jsx child `readonly` now inherits from the parent | set `readonly` explicitly where it matters | [CERT-doc] `CL:32` |
| 4.15 | shape CSS `.ux-shape-Rect` → `.ux-Rect` (Ellipse, Line, Path, Polygon too) | rename selectors | [CERT-doc] `CL:39-43` |
| 4.15 | `IconOrdEditor` replaces `IconEditor` as the default icon editor | name `IconEditor` explicitly if you need it | [CERT-doc] `CL:48-50` |
| 4.15 | `baja.Complex#getValueOf()` deprecated | use `encodeToString()` / typed getters | [CERT-doc] `CL:60-68` |
| 4.15 | `BDefaultMobileWebProfile` removed (users move to HTML5HxProfile); `HxOp` cookie helpers removed | move off both | [CERT-doc] `CL:114-120` |
| 4.15 | c3.js replaced by billboard.js 3.12.4; d3 7.9.0; jQuery 3.7.1 (also 4.14u1) | do not depend on the bundled c3 | [CERT-doc] `CL:124-140` |

Rule: a module whose lowest target is older than the newest one must work on both sides of every row it
touches — test on the lowest and the newest NRE, not only the build NRE.

**`PxMediaMigration`** is a palette component (`wb:PxMediaMigrator`, class
`com.tridium.workbench.px.BPxMediaMigrator`) that rewrites `.px` files and/or Px views to a target media
(default `uxBuilder:UxMedia`); it never runs by itself. Drop it in the station, configure it, run **Dry Run**,
then **Execute**, with a backup first. [CERT] niagara-research
`organized/pxEditor/pxEditor-wb/extracted/module.palette:31`; [CERT-doc] `niagara-help/devguide-clean/ui/uxMediaMigration.txt:6-12`.
To preview pages in UxMedia without rewriting them: system property `niagara.preferUxMedia=true` [CERT-doc]
`niagara-help/devguide-clean/ui/uxMedia.txt:56`. The page also ships in the 4.13.2.18 docs, so it is not
4.15-only as B1315 first stated (corrected in its 2026-10-22 header, B1315:21-27) [CERT-doc] `niagara-help/versions/4.13.2.18/devguide-clean/ui/uxMediaMigration.txt:1`.

## Enforcement
`toolbelt/rc-scan.sh` gates the checkable browser rules (row format and flags in its header):
`browser-floor` (WARN; FAIL under `--strict` or `--profile hmi|both`), `disabled-gate`,
`fetch-no-signal`, `setinterval-async`, `innerhtml-server` (§ 8 escape rule), `datauri-budget`
(FAIL over 20 KB; WARN with `--legacy` for a deployed module not yet restructured), `orphan-page`
(§ 1 layout shell) and `inline-block-size` (DJS1 split, over 300 lines). A false positive is
silenced on its line with `rc-scan: allow <check-id>` plus a reason.
`static-url-nover` (WARN under every mode, `--strict` included) names a static reference with no `?v=`: a `/module/…`
or `/file/…` path, or a relative `img/`, `css/` or `js/` path, in a `src=`/`href=`, a CSS `url(…)`, a JS `fetch(` /
`new URL(` / `import` string. A browser keeps such an asset after a module update until its cache expires (the
station serves `/module/` for 30 days; an empty `?v=` does not count); a `require(`/`define(` string is a
module id and is never judged. Its
waiver needs a reason: `<!-- rc-scan: allow static-url-nover <why> -->` (`/* */` or `//` in CSS and JS), and a
bare marker waives nothing. `lint-servlet.sh` `cache-nofinger` reads the same references. `[ev: issue #1035]`
Under a module map (`types/structure.md` § Module map) two structure checks join them, WARN in a
`modularity: legacy` module and FAIL in a `modularity: strict` (new) one; a module with no map gets neither:
`fetch-outside-services`, a `fetch(` in rc JavaScript (a `.js` file or an inline `<script>`) outside an
`rc/js/services/` file `[ev: retro modularity-gaps Δ2]`, and `js-file-size`, a `.js` file over 400 lines (the
allow marker goes on its line 1) `[ev: retro modularity-gaps Δ3]`.
`toolbelt/lint-spa-poll-no-recovery.sh` gates the success-time watchdog (`dashboard.md` § Poll loop
reliability). Doctrine: reload only when the station still answers HTTP, and keep polling on network loss. A poll file
may call a probe-then-reload helper (a name holding `probe` and `reload`, e.g. `probeThenReload()`) in place of a bare
`location.reload()`; the lint takes that call as the recovery, and it still needs the `lastOk*` key.
A poll whose catch swallows the failure and then stamps `lastOk*` after the try/catch (a block `catch` or a promise
`.catch(handler)`) is a FAIL, not a WARN; the rule and its reasoning are in `dashboard.md` § Poll loop reliability. The
lint reads the handler's own exit: a `return` in a callback the handler passes on is not one. A tick that swallows in
another file is not seen by the lint; make the tick throw on failure.
`[ev: issue #895]` `[ev: retro dashboard-frontend-standard Δ2]` `[ev: retro dashboard-frontend-standard Δ3]`
`[ev: retro dashboard-frontend-standard Δ5]` `[ev: retro dashboard-rc-file-split Δ6]`

`rc-scan.sh` `responsive` (`--profile lan|both`; `hmi` is a fixed 1280×800 kiosk and `unknown` is not
enforced, so neither gets a row) reports three things. An HTML entry page (`<head`/`<html`) without
`<meta name="viewport" content="width=device-width…">`. No `@media` width query (`min-width`, `max-width`,
`width`, also the range form `(width <= 768px)`) in any rc `.css` or `<style>` block: one module-level row. A
`width:` or `min-width:` above 360px outside `@media`, at its file:line (`max-width`, `%`, `vw`, `rem`, `em` and
`calc()` are fine). WARN, FAIL under `--strict`; waive with `rc-scan: allow responsive` (on the declaration's
line, anywhere in the page, or in any scanned file for the module-level row). `vendor/`, `ext/` and `*.min.js`
are skipped. `[ev: issue #1087 R1]` At run time, `toolbelt/hmi-sweep.js --profile lan` renders the page at 360,
768 and 1280 px and FAILs a horizontal document scroll at any of them (`--profile hmi` is the single 1280×800
run, `both` adds it to the lan widths). `[ev: issue #1087 R2]`

`toolbelt/report-module.sh` passes the module's `ui_profile` (read by the caller from the module's
BUILD-STATE envelope) as `--profile` and `--legacy` through to `rc-scan.sh`, so an `hmi`/`both`
module gets browser-floor FAIL in the aggregated report. `[ev: retro dashboard-frontend-standard Δ10]`

ESLint (§ 2 function size, § 11 quality): `toolbelt/eslint.config.mjs` is the kit flat config —
`ecmaVersion: 2020` + `sourceType: "script"` (the Chromium 83 floor: syntax above it is a parse
error, FAIL), browser globals, `no-unused-vars` (locals; classic scripts share one global scope, so
a top-level symbol used by another file is not flagged), `max-lines-per-function` 60 (WARN),
`no-console` except `console.error`, `eqeqeq`. `report-module.sh` runs it on every `-ux`
artifact's own `src/rc` js (vendor/, ext/, `*.min.js` and a third-party root excluded) and relays its rows (error → FAIL,
warning → WARN). This covers the function-length and dead-local rule; a dead TOP-LEVEL symbol and a
`typeof` guard on an own symbol are not mechanized (review). Prettier is optional.
`[ev: retro dashboard-frontend-standard Δ10]` `[ev: retro dashboard-frontend-standard Δ4]`
ES modules: a file whose only script-mode error is "'import' and 'export' may appear only with
'sourceType: module'" (loaded with `<script type="module">`) is linted again with
`toolbelt/eslint.module.config.mjs` (same rules, `sourceType: "module"`), so it gets real rows instead of a
parse FAIL; any other parse error stays a FAIL. Content-hashed bundle output (`name-<8+ hex>.js`) is not linted
(build output; `lint-vendor-floor.sh` judges its syntax). `[ev: issue #1157]`

Vendored libraries: `toolbelt/lint-vendor-floor.sh` (§ Vendored libraries), also run by
`report-module.sh` on `src/rc/vendor`; `toolbelt/lint-vendored.sh <rc-dir>` reads `rc/vendor/VENDORED.md` (run it
by hand, `report-module.sh` does not yet). `[ev: retro dashboard-frontend-standard Δ16]` `[ev: issue #1123]`

Pre-compressed bundle: `report-module.sh` row `bundle-gzip` (native, no toolbelt script) WARNs a
`src/rc/dist/*.js` over 300 KB with no `.gz` twin (§ 5, `dashboard.md` § Static serving).
`[ev: retro kit-gzip-bundle-writer-briefs Δ2]`

HMI layout fit: `toolbelt/hmi-sweep.js` sweeps every nav view (and declared sub-tabs) at 1280×800 for
document scroll, unnamed inner scrollers and an occluded target such as the alarm banner
(`build-verify.md` § Frontend verify step). `[ev: retro comppan-fase2-amps-alarms Δ3]`

JS tests: `report-module.sh` row `js-tests` lists the part's `srcTest/**/*.test.js` and `*.test.cjs` files itself (no
shell glob; none under `node_modules/` or a dot directory) and runs `node --test <file>...` in the `-ux` part: a
non-zero exit is a FAIL row with the tail of node's output, a run past `KIT_JS_TESTS_TIMEOUT` seconds (default 600)
a FAIL row, no node on PATH (or `KIT_NODE`) a SKIP row naming it, a `srcTest/` with no such file a SKIP row; a part
with no `srcTest/` prints no row. `[ev: issue #1124]`

Tools: node + `npm install --prefix toolbelt/eslint` (pinned eslint + acorn); `hmi-sweep.js` needs
puppeteer-core and a Chrome. A missing tool is one SKIP row naming it (exit 4 for the standalone
scripts), never a silent pass. Still DECLARED, not gated: the preview budgets (out-of-repo preview
harness, deferred).
