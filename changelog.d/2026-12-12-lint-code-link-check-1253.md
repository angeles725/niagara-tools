### Added — lint-code-link-check

- New `toolbelt/lint-code-link-check.sh [--strict] <src-root>` (WARN, advisory; issue #1253): WARNs a method or constructor that
  calls `.linkTo(` (three or four arguments) or constructs `new BLink(` and never calls `checkLink(`. A link made in Workbench is
  validated (a second link into one slot, a type mismatch, a read-only target); a link made in code skips `LinkCheck`, so the
  station accepts it and fan-in has no arbiter. One row per method, at the first trigger; a `-wb` part is not read (it wires widget
  events with `linkTo`). A `// link-check-ok: <reason>` comment directly above the method silences it (a bare marker, a distant one
  and one that trails code do not). Rule package `go/internal/lint/rules/codelinkcheck`; `types/logic.md` § Link lifecycle names
  the lint; `tests/lint-code-link-check.bats` CLC1-CLC4.
- `report-module` runs `lint-code-link-check` (WARN rows relayed, no verdict row) on every artifact's `src/`, after
  `lint-poll-no-ping`.
- New shared helpers `linescan.Args`, `linescan.CloseParen` and `linescan.WaivedAbove` (`go/internal/lint/rules/linescan`).
