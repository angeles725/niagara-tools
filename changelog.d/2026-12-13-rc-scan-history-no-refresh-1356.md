### Added — rc-scan: history-no-refresh (#1356)

- New WARN check `history-no-refresh` in `rc-scan.sh` (advisory: WARN under every mode, `--strict` included): a file
  that queries history and has no `setInterval`, `setTimeout`, `visibilitychange` or `hidden` has no refresh path, so a
  chart queried once on open goes stale while the view stays open. A query is a `fetch(` or `fetchT(` of a history
  URL, or a call of a function or method named `*History*`; a declaration is no call.
- One row per file, at its first query. A `js/services/` file, `rc/vendor`, `rc/ext` and `*.min.js` are not read, and
  a timer in another file hides the row. `rc-scan: allow history-no-refresh` on the query line waives it.
- Rule file `go/internal/rcscan/historyrefresh.go`; goldens `history-*.txt`; `tests/rc-scan.bats` RC43;
  `types/dashboard.md` (Open detail view) names the check.
