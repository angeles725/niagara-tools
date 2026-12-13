### Added — `preflight.sh` and `check-target-version.sh` print the Gradle plugin the install ships (#1487)

- `preflight.sh`: a passing `plugin-pin` is followed by `PASS  plugin-ships  plugin <v> shipped by <niagara_home>` (plural for several), read from `<niagara_home>/etc/m2`; no row when etc/m2 holds no plugin directory. The goldens of `go/internal/preflight/testdata` that pass the pin were re-recorded with that one added line (86 cases, nothing else changed).
- `check-target-version.sh <jar> <install>`: the PASS or FAIL row is unchanged; `INFO  plugin-ships  plugin <v> shipped by <install>` follows it when the install ships one. New one-argument form `check-target-version.sh <install>` prints only that row (exit 2 when the install ships none).
- New package `go/internal/pluginship` holds the lookup; `preflight`'s FAIL advice uses it too.
- Doc part (the install-to-plugin table removed) was merged in PR #1511; `build-verify.md` now points at the two commands.
