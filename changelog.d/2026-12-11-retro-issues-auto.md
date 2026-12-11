### Added — retro deltas file themselves, and CI proves it (CONTRIBUTING.md § 6.3)

- `retro-issues.sh --auto [--if-filled] <retro.md>...` is `--apply --write-back` for a filled retro. It files only when `gh` is authenticated and the client denylist exists; otherwise it files nothing and prints one line naming what is missing and the command to run later (exit 0). Any non-empty `RETRO_ISSUES_NO_AUTO` opts out the same way. `--if-filled` keeps it silent when the retro has no delta row without an issue.
- `retro-issues.sh --check-unlinked [<retro.md>...|all]` needs no `gh` and no denylist: it lists every kit delta row with no trailing `#N` that is not `APPLIED`/`DISMISSED` and exits 1 when any. `all` (the default) checks the retros whose `review-status` is `pending`; a retro named on the command line is checked whatever its status. CI runs it in the `lint-sweeps` job.
- `new-retro.sh` hands the retro it writes to `retro-issues.sh --auto --if-filled`; a fresh stub prints nothing extra. `--no-issues` skips the hand-off, and a failed hand-off is a stderr note that never changes the exit code.

### Fixed — a new-retro stub's placeholder rows are never filed

- `retro-issues.sh` skips an unfilled `<the change, one line>` row (reported as `N skipped (placeholder)`) instead of filing it as an issue.
