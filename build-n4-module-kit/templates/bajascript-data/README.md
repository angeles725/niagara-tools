# templates/bajascript-data

What `scaffold-module.sh --type bajascript-data` emits: a data panel component with a read-only server-side call, and a
bajaux widget in a `-ux` part that reads the panel's points with BajaScript: one server-side call, one batch resolve,
one Subscriber, released when the widget is destroyed. It starts from the library fixture and `files/` is laid over it
(`go/internal/scaffoldmodule/typeoverlay.go`). This README is not emitted. The BajaScript rules it applies are in
`types/dashboard.md` § Reading the station directly with BajaScript.

## What is in the module

| Part | File | Role |
|---|---|---|
| rt | `BModuleADataPanel` | the component: a `points` slot (slot ORDs, one per line) and `pointList(Context)`, a read-only `@NiagaraRpc` on BOX |
| rt | `model/PanelPoints` | the rule for an accepted ORD (a slot ORD of the station, no pipeline), at most 50 of at most 300 characters; what fails is counted |
| ux | `BModuleADataView` | registers the widget as a view of the panel: `@AgentOn`, `BIJavaScript`, `JsInfo.make(BOrd.make("module://ModuleA/rc/js/ModuleAWatch.js"))` |
| ux | `rc/js/ModuleAWatch.js` | the widget |
| ux | `rc/js/watchShape.js` | the pure half: what the page accepts from the server, a row's text, rows as HTML |

`PanelPoints` and `watchShape.js` have no Baja or browser dependency: `run-pure-test.sh --all <rt dir>` and
`node --test <ux dir>/srcTest/rc/spec/*.test.js` run them, and the widget against a fake BajaScript, without a station.

## The three calls, from the docDeveloper examples

- **Server-side call**: `panel.rpc('pointList')` runs the `@NiagaraRpc` method of the component and resolves its result
  [CERT-doc] `niagara-help/devguide-examples/examples/bajaScript/serverSideCall.js` (the example calls `comp.rpc('hello', 'Thomas')`).
  The method asks for `r`, serves BOX (the wire `Component.rpc` rides, `types/data-access.md` § 8) and its last
  parameter is the caller's `Context`.
- **Batch resolve**: `new baja.BatchResolve(ords).resolve({ subscriber })` resolves every ORD in one network call and
  subscribes each mounted component with the given Subscriber, so a panel of 50 points is one call, not 50
  [CERT-doc] `niagara-help/devguide-examples/examples/bajaScript/batchResolve.js`; the constructor and `resolve`
  [ev: code BatchResolve.js:30-49] [ev: code BatchResolve.js:720-740]. An ORD that does not resolve rejects the whole
  batch, and the widget shows that one message. From 4.10 on most requests batch together by themselves and manual
  batching is largely obsolete [CERT-doc] `niagara-help/devguide-examples/examples/bajaScript/batching.js`; `BatchResolve`
  stays the form that resolves and subscribes a known list in one call.
- **Subscribe and release**: one `baja.Subscriber` for the life of the widget; its `changed` handler is armed once in
  `doInitialize` and only redraws. `doDestroy` calls `unsubscribeAll()` (the network call that releases every component)
  and then `detach()` (only drops the handlers)
  [CERT-doc] `niagara-help/devguide-examples/examples/bajaScript/subscription.js`. A destroy that arrives while the
  batch is resolving releases what the batch subscribed. `toolbelt/lint-subscribe-js.sh` finds the teardown.

## The view, as the bajaux tutorial registers one

An `@AgentOn` singleton that implements `BIJavaScript` and `BIFormFactorMax` names the script; the `-ux` jar carries
`rc/`; no `module-include.xml` entry is written by hand in the tutorial, while the kit's `lint-agent-on-include-sync`
wants the `<agent><on type=.../></agent>` block the processor would write, so the template carries it
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/jsdoc/bajaux-ux/tutorial-10-mfw-gettingStarted.txt:2145-2200`.
The tutorial writes the widget as an ES6 class with no build step; so does this template. `JsInfo.make(BOrd)` carries no
`BJsBuild`: for a larger widget move to the grunt toolchain and name its build too (`types/wb-widgets.md`).
The extra module dependencies of the `-ux` build file (`bajaScript-ux`, `bajaux-ux`) are an [INFER] from the scripts'
AMD ids; no Gradle build was run against them here.

## Not a security boundary

The widget resolves the ORDs as the signed-in user, so the station enforces that user's permissions on every call. The
server-side list only keeps the page to the points the integrator named: it is not a permission check, and a user who can
read other points can read them without this page.

## Add to an existing module

1. Copy `files/ModuleA-rt/src` and `srcTest` into your module's `<Module>-rt/`. The view is a `-ux` part: when your module has none, copy
   `files/ModuleA-ux` whole as `<Module>-ux/`; otherwise copy its `src` and `srcTest` and merge its `module-include.xml`
   types, `module.lexicon` lines and gradle dependencies into yours.
2. Rename in the paths, file names and text: `com.example` (`com/example`) to your package group, `ModuleA` to
   `<Module>`, and the lowercase `modulea` to `<Module>` in lower case.
3. Add the type inside `<types>` of `<Module>-rt/module-include.xml`:

   ```xml
   <type class="com.example.ModuleA.BModuleADataPanel" name="ModuleADataPanel"/>
   ```
4. Copy the key lines of `files/ModuleA-rt/module.lexicon` into yours (each key once), and the `<p n=...>`
   row of its `module.palette` into yours, with your module's palette symbol in place of `@SYM@`.
5. No gradle change: it needs only `:baja`, which the module already has.
6. Add to the table of `MODULE-MAP.md` in the module root (renamed as in step 2). The rows name the tests the map requires,
   and every class under `model/` keeps its own `<Class>Test`:

   | Concern | Part | Files | Tests | Change here when |
   |---|---|---|---|---|
   | point-list | rt | ModuleA-rt/src/com/example/ModuleA/BModuleADataPanel.java; ModuleA-rt/src/com/example/ModuleA/model/PanelPoints.java | ModuleA-rt/srcTest/test/com/example/ModuleA/model/PanelPointsTest.java | the panel slot, the server-side call or the accepted ORDs change |
   | watch-view | ux | ModuleA-ux/src/com/example/ModuleA/ux/BModuleADataView.java; ModuleA-ux/src/rc/js/ModuleAWatch.js; ModuleA-ux/src/rc/js/watchShape.js | ModuleA-ux/srcTest/rc/spec/ModuleAWatch.test.js; ModuleA-ux/srcTest/rc/spec/watchShape.test.js | the widget, its BajaScript calls or the view registration changes |
   | plumbing | ux | ModuleA-ux/ModuleA-ux.gradle.kts; ModuleA-ux/module-include.xml; ModuleA-ux/module.lexicon; ModuleA-ux/module-permissions.xml | — | build, packaging or lexicon only |
7. Run `toolbelt/run-pure-test.sh --all <root>/<Module>-rt` (0 failures), `node --test <Module>-ux/srcTest/rc/spec/*.test.js`,
   then `toolbelt/report-module.sh <root>` (0 FAIL).
