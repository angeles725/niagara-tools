### Changed — `report-module --ready` and the `build.sh` mirror report end with `install into: <installation>/modules` (#1485)

- `report-module --ready`: a ready jar's text report now ends with `install into: <installation>/modules`. The folder is the marker's `source=` of a mirror compile home, else `STATION_MODULES_DIR`, else a real compile home's own `modules/`; with none of them it says `install into: unknown (<why>)` instead of guessing. `--json` carries `install_into` (or `install_note`). A NOT READY jar names no folder.
- `build.sh` against a mirror: the report ends with `==> install into: <source>/modules` after the line that gives the `check-target-version.sh` and `cp` command.
- Doc part (the delivery rule, "deliverable" removed) was merged in PR #1511.
