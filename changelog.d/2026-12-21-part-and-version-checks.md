### Added — declare a part empty on purpose; warnings for a part not built and a placeholder licence

- `empty-part: <profile> — <reason>` in the `MODULE-MAP.md` header turns the `bytecode` FAIL of `verify-module.sh` and
  the L9 FAIL of `lint-structure.sh` into an INFO row that quotes the reason, for that part only. A declaration with no
  reason or an unknown profile is refused; one on a part that holds classes, Java source, rc
  files or types WARNs as stale. (#1744)
- `build.sh` without `--profiles` prints one WARN line for each part with a `<MOD>-<profile>.gradle.kts` that it does
  not build. Exit codes are unchanged. (#1745)
- A jar whose licence entry is still the scaffold's `REPLACE THIS FILE` is a WARN of `lint-third-party-jar.sh` and a
  FAIL `licence` row of `report-module.sh --ready`.

### Changed — preflight `version-drift` compares only related trees

- A newer version is reported only for a tree that builds the same module, or shares the directory or the repository
  of the gradle root, and the WARN names which. Other client directories no longer warn. (#1749)
