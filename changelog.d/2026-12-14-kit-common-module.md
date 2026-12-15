### Added — kit-common: the dashboard login and the service export call shared, tested cores (#1572)

- New `templates/kit-common`: the `kitCommon` library module (`kitCommon-rt`, Java 8, `--release 8`) with the Baja-free
  cores `LoginScreen` (the same first screen for every user name), `SafePaths` (plain redirect targets, normalised
  asset paths), `CsvCell` (formula-safe export cells) and `BoundedExecutor` (bounded queue, start and stop).
  Semantic `KitCommon.VERSION`, `CHANGELOG.md` and `UPGRADE.md` ship with it.
- `scaffold-module.sh --type dashboard` and `--type service` emit `<out>/<Module>/kitCommon` beside the module's root
  and `api(project(":kitCommon-rt"))` in the `-rt` gradle file; the plugin writes the `module.xml` dependency.
- The templates keep thin adapters: `SchemeChoice`, `LoginRedirect`, `LoginAssets` and `ModuleAExport.line` call the
  cores. `run-pure-test.sh` puts `<group>/kitCommon/kitCommon-rt/src` on the source path of the group's parts.
