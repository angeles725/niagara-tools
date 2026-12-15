### Added — one doctor command for the developer environment: scripts/doctor.sh (#1552)

- `scripts/doctor.sh` (Go: `go/cmd/kit-doctor`, `go/internal/kitdoctor`): one PASS, WARN or FAIL row per check + fix.
- Rows: Java 8 toolchain, Niagara installs, signing configuration, disk and GOCACHE, git hooks, skills drift, `gh` auth.
- Reuses `preflight.sh`, `host-budget.sh`, `install-hooks.sh --check`, `check-skill-drift.sh --all` (exit codes mapped).
- `--json` and `--strict`; exit 0 all pass, 1 any FAIL (a WARN with `--strict`), 2 usage, 3 no Go toolchain.
- Private material is never read: signing is path and stat only; `gh auth status` is its exit code, output discarded.
- `tests/kit-doctor.bats` (16 cases: fake HOME, stub kit scripts, stub `gh`); README and BUILD-LOOP § 0.b route it.
