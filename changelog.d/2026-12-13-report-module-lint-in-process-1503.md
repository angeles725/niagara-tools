### Changed — report-module runs the kit's lint members in process, no bash wrapper per member (#1503)

- A plain `lint-<x>.sh` wrapper of the kit's own toolbelt runs on the same n4lint rule in process (about 39 ms each).
- A stubbed toolbelt, a wrapper with its own flags, `lint-ntpl-manifest-deps` and non-lint members still run as scripts.
- A rule that panics gives an `ERROR` row (exit 3) for its member, never a crash of the report.
- Rows and exit codes are unchanged: the golden cases in `go/internal/reportmodule/testdata` pass without edits.
