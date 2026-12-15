### Changed — ci-local --changed: every lint check and gate line ends with its seconds (#1567 F2)

- `PASS <gate> (12s)`, `FAIL <gate> (exit 1, 12s)`, `WARN <gate> (exit 1, 12s)`, as the full replay's step lines do.
- Covers the shellcheck, bats-lint and gofmt checks (`changed_check`) and the tree gates (`gate_run`).
