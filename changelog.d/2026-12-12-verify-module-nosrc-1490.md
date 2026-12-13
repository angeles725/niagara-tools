### Changed — `verify-module` without `--src`: one SKIP row, a verdict that says the source checks did not run, `--require-src` (#1490)

- Without `--src` the twelve source checks (`typecount` … `station-save`; eleven on a jar that is not `-rt`) are one row, `SKIP  src-checks  <jar>  --src not given: N checks not run (<names>)`, in place of one `no --src` row each. The skipped count in the summary falls to match.
- A run that passes without `--src` ends `ALL PASS (source checks not run)`, exit 0 as before. `--require-src` turns that into `FAILED (--require-src: --src not given)`, exit 1; with `--src` it changes nothing.
- A `--src` whose `<src>/<jar basename>/src` is missing prints the layout it expects once on stderr, so a gradle root given by mistake is not a silent run of SKIP rows.
- Not done here: `report-module --ready` does not pass `--require-src` yet (`go/internal/reportmodule/ready_checks.go`, outside this change).
