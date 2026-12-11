### Added — the ten kit deltas of the wymx-planta3-module retro (issues #1400-#1409)

- `build.sh` builds the `-doc` part's jar (`:<MOD>-doc:clean :<MOD>-doc:jar`, no slotomatic: it registers no type) when
  the module has one, and `report-module` runs only `verify-module` and the lexicon lints on a `-doc` artifact, printing
  one SKIP `source-lints` row instead of 31 environment faults, so a `--with-doc` scaffold reaches a report that is not
  INCOMPLETE (environment) (#1400).
- `run-pure-test` puts the sibling `<Mod>-rt/src` on the source path of a `-ux` or `-wb` part, so a ux pure test that uses
  an rt model compiles through the wrapper; the `-rt` part and a `-ux` with no sibling are unchanged (#1401).
- `lint-ws-placement` WSP2: a type extending `BComponent`, `BAbstractService` or `BFolder` that declares a frozen
  component property (`@NiagaraProperty` or `newProperty`) and never mentions `wsAnnotation`, `BWsAnnotation` or `WsGrid`
  WARNs once, naming the first property; `types/logic-authoring.md` § Wire-sheet placement carries the frozen-children
  rule. A driver framework type (`BNNetwork`, `BNDevice`, ...) is not read, so the driver scaffold stays warn-free
  (#1404).
- `scaffold-module.sh --type dashboard`: the module service (`templates/dashboard-login`) has a boolean `autoSetup` slot
  (default true). At station start it adds, each step guarded on its own and never changing what exists, a wire-sheet
  position for the components below it, the alarm classes `<Module>_Warning` and `<Module>_Alarm` under the AlarmService
  (routed alarm to routeAlarm to the ConsoleRecipient found by type) and the ux servlet beside it (only when a walk of the
  component tree finds none), then saves the station once together with the login. The rules are the pure
  `setup/model/AutoSetup` with a copied `WsGrid` and their pure tests; `api(":alarm-rt")`, the `autoSetup` lexicon key and
  an `auto-setup` MODULE-MAP row come with it. The activator's Baja code is compiled only by the module's build (#1405).
- `scaffold-module.sh --type dashboard`: `-ux/src/rc/model.html?device=<id>` draws one device from `js/devices/index.js`
  (contract `{id, kind, root, apply, update}`) on a neutral background, a front and a three-quarter view side by side;
  textures return null without a DOM, so a model builds in node (`<Module>DevicesSpec.js`). `preview-shot.sh --serve <rc>
  <file> --path '/model.html?device=<id>'` renders it with no station and no ad-hoc server (#1408).

### Changed — the doctrine of the wymx-planta3-module retro

- `types/dashboard.md`: the ES2020 floor and the rewrites for syntax above it, so a prototype is adapted before it enters
  `rc/` (#1403); how to find a servlet by walking the component tree instead of `Sys.getServices(type)` (#1406, with
  `types/service.md` § 3); where the servlet goes and that it mounts at the next station start (#1407); the
  `autoSetup` slot and the single-device render (#1405, #1408); a third-party 3D device model records its source and exact
  variant (#1409).

### Fixed — lint-servlet and the class header

- `lint-servlet` and `lint-servlet-write-guards` read the class header as one text, so `class B extends` with
  `BWebServlet` on the next line (or after a comment) is a servlet instead of a skipped file, and `report-module` tells a
  clean servlet (PASS) from none (SKIP "no BWebServlet") (#1402).
