### Added — `frontend-budget.sh`: the front-end performance rules measured by running the page

- `toolbelt/frontend-budget.sh <ux-rc-dir> [--budget <file>]` loads `index.html` in a node harness with a fake clock, a
  fake document (`visibilitychange`) and a fake station (`fetch`/`XMLHttpRequest`, from `js/contract.json`), and measures
  eight numbers over two simulated sessions: requests a minute visible and hidden, overlapping reads, `setInterval`
  polls, subscriptions left after page changes, script bytes and files, and time to first data. No npm dependency, no
  browser. Exit 0 within budget, 1 over budget, 2 usage, 3 environment.
- Budgets come from the module's `frontend-budget.json` (or `--budget`), key by key over
  `build-n4-module-kit/frontend-budget.defaults.json`; each default cites the rule it follows
  (`toolbelt/frontend-budget/README.md`). The MinimalDash fixture passes on the defaults: 12 requests a minute visible,
  0 hidden, 7174 script bytes, first data after 50 ms (simulated).
- `tests/frontend-budget.bats` pins the fixture's rows and one seeded regression per metric on a copy of the fixture
  (a `setInterval` poll, no visibility pause, a leaked listener, overlapping reads, 400 kB of script, a delayed first
  read), each failing only its own metric with exit 1.
- `--changed` runs the new `frontend-budget` gate over the fixture when the fixture, the harness or the defaults change
  (`go/internal/cisteps/frontendbudgetgate.go`); without node it prints an `unchecked skip:` line and passes (#1578).
