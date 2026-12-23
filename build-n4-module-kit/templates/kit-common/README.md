# templates/kit-common

The `kitCommon-rt` part `scaffold-module.sh --type dashboard` and `--type service --with-sample export` emit beside the module's own parts
(`go/internal/scaffoldmodule/kitcommon.go`): the tested, Baja-free cores the templates' thin adapters call, so a fix
to a core is one file change and one version bump, not an edit of every module's copy. `kitCommon-rt/` is copied into
the module root (package `com.<vendor>.kitCommon.model`); `fragments/` is merged into its plumbing files. This README is not
emitted.

| Core | Called by | What it decides |
|---|---|---|
| `LoginScreen` | dashboard-login `SchemeChoice` | password page or Niagara's own page, from the station's schemes: the same first screen for every user name |
| `SafePaths` | dashboard-login `LoginRedirect`, `LoginAssets` | the redirect stays on the application's own plain pages; asset paths with dot segments, backslash, percent escape or leading `//` are refused |
| `CsvCell` | service-job `ModuleAExport.line` | formula-safe export cells (a leading `= + - @`, tab or CR gets an apostrophe; a plain number is kept) |
| `WsGrid` | dashboard-login `AutoSetupActivator`, ws-placement `WsRelayout` / `BajaWsSheet` | the wire-sheet grid: a stable child index to its `wsAnnotation` cell, clamped inside the sheet (#1548) |
| `BoundedExecutor` | none yet (the logic fixture's `BPanOffload` has the same shape inline) | a named single-thread executor, bounded queue, start/stop |

## Consuming it

- The module's `-rt` gradle file has `api(project(":kitCommon-rt"))`; the plugin writes the `<dependency>` into
  `module.xml` with the floor of the root's `defaultModuleVersion` (major.minor, `types/module-wiring.md` § 1).
- Pure tests: `run-pure-test.sh` puts `kitCommon-rt/src` on the source path of every part of the root that has it
  (`go/internal/puretest/kitcommon.go`), so an adapter test compiles; the cores' own tests are in
  `kitCommon-rt/srcTest` (`run-pure-test.sh --all <root>/kitCommon-rt`).
- Versions: `KitCommon.VERSION` (semantic), `kitCommon-rt/CHANGELOG.md`, `kitCommon-rt/UPGRADE.md`. A module built from
  an older template has its own copy of these rules: `toolbelt/template-drift.sh <root>` says which fixes it lacks.
