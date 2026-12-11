### Added — retro deltas file themselves, and CI proves it (CONTRIBUTING.md § 6.3)

- `retro-issues.sh --auto [--if-filled] <retro.md>...` is `--apply --write-back` for a filled retro. It files only when `gh` is authenticated and the client denylist exists; otherwise it files nothing and prints one line naming what is missing and the command to run later (exit 0). Any non-empty `RETRO_ISSUES_NO_AUTO` opts out the same way. `--if-filled` keeps it silent when the retro has no delta row without an issue.
- `retro-issues.sh --check-unlinked [<retro.md>...|all]` needs no `gh` and no denylist: it lists every kit delta row with no trailing `#N` that is not `APPLIED`/`DISMISSED` and exits 1 when any. `all` (the default) checks the retros whose `review-status` is `pending`; a retro named on the command line is checked whatever its status. CI runs it in the `lint-sweeps` job.
- `new-retro.sh` hands the retro it writes to `retro-issues.sh --auto --if-filled`; a fresh stub prints nothing extra. `--no-issues` skips the hand-off, and a failed hand-off is a stderr note that never changes the exit code.

### Fixed — a new-retro stub's placeholder rows are never filed

- `retro-issues.sh` skips an unfilled `<the change, one line>` row (reported as `N skipped (placeholder)`) instead of filing it as an issue.
- `retro-issues.sh --auto --if-filled` decides "nothing to file" (and the `RETRO_ISSUES_NO_AUTO` opt-out) before it reads the client denylist, so a malformed denylist no longer fails a fresh `new-retro.sh` stub.
- The placeholder skip matches only the exact stub text `new-retro.sh` renders (`<the change, one line>`), not any single `<...>` token; a real delta that is one such token is filed.

### Fixed — a pipe inside a delta cell no longer splits it (retro rows, `--write-back`, the fold audit)

- A `|` inside an inline code span (`` `alarm:|bql:select * from openAlarms` ``) or escaped as `\|` stays in its table cell. `retro-issues.sh` used to cut the delta at the pipe: the issue title and body carried half the text, and `--write-back` put ` #N` in the middle of the cell. `go/internal/retrorows` now has one cell splitter that `Parse` (the filer, `--check-unlinked`, the fold audit) and `AppendIssue` (the write-back) share, so the number lands at the end of the delta cell. A stray backtick that would pair across two cells is ignored when the escape-only reading gives the width of the table header, so no existing retro row reads differently except the ones that carried a pipe in a code span.
- The client-e retro's Δ24 (#1389) is restored: its query text is whole again and ` #1389` closes the delta cell.

### Fixed — CI runs again

- `.github/workflows/ci.yml` had a step name with an unquoted `Scope: kit` since 2026-11-26. GitHub could not parse the file (`mapping values are not allowed`), so every CI run since then failed in 0 s and no PR got the go, bats, lint-sweeps or changelog jobs. The step name no longer holds `: `.
