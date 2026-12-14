### Added — kit-cite-resolve: TOKEN_ABSENT for a prose claim a cited line does not hold (#1500)

- A `file:line` cite whose own sentence (up to the next `. ` or `; `) says it sets `NAME=…` in a backticked span, with
  `NAME` an ALL-CAPS identifier, is checked for `NAME` on the cited lines, give or take 2. When it is not there the row
  is `TOKEN_ABSENT` (a finding under `--strict`; `HISTORICAL_DRIFT` on a history card) instead of `RESOLVED`.
- A bare constant, a lowercase name or a span with no `=` is not read: a sweep of the live kit cards found only
  false positives for those, and none for the assignment form.
- Go: `go/internal/citeresolve/prosetoken.go`; the fixture is `testdata/kit/toolbelt/vars.sh`.
