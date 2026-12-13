### Added — size ratchet for the shell and JavaScript tools: script-debt.txt (#1502)

- `go test ./internal/filesize` also fails when a `*.sh` or `*.js` under `toolbelt/` or `scripts/` passes 200 lines.
- Same limits and line format as `modularity-debt.txt`; the five files over 200 today are `legacy` entries.
- `tests/*.bats` and the two long guides are report-only: their counts are logged, nothing fails.
- Not done: `ci-local.sh --changed` runs the gate only for a Go change (its table is `go/internal/cisteps`).
