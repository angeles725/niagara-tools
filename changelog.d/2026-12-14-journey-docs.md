### Changed — exit-code tables, one cache-buster convention, a bundling rule, the scaffold default (#1563)

- `ng-deploy.sh --help` gets an "Exit codes at a glance" table; build-verify.md lists the `build.sh` codes as a table.
  Code 50 is the verify stage in both tools (documented, not renumbered).
- hot-reload-rules.md and GOTCHAS.md state the `?v=<defaultModuleVersion>` convention that `lint-ux-version` checks.
- frontend-standard.md § 5 gets a rule for when to bundle scripts and names the scaffold's poll shape.
- BUILD-LOOP.md says `scaffold-module.sh` targets 4.14 unless `--target-version 4.15` is given (default unchanged).
