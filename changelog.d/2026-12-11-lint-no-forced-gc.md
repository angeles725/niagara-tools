### Added — lint-no-forced-gc

- New `toolbelt/lint-no-forced-gc.sh [--strict] <src-root>` (WARN, advisory; issue #1326): flags `System.gc()`,
  `Runtime.getRuntime().gc()` and `Runtime.gc()` in module main source. A forced full collection pauses every thread
  of the JVM, so on a single-core controller it stops the engine for as long as the pause lasts. A call in a comment,
  a Javadoc, a string or a text block is not code, and `srcTest/` and a part's own `test/` and `build/` are not read.
  A `// gc-ok: <reason>` comment on the line directly above silences one call (a marker with no reason, one further up
  or one that trails code does not). Rule package `go/internal/lint/rules/noforcedgc`; `types/diagnostics.md` § 5
  names the places where the platform forces a collection itself; `tests/lint-no-forced-gc.bats` NFG1-NFG4.
- `report-module` runs `lint-no-forced-gc` (WARN rows relayed, no verdict row) on every artifact's `src/`, after
  `lint-intrinsic-lock`.
