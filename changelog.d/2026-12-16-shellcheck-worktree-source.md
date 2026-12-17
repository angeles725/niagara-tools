### Fixed — Incremental ShellCheck for worktree reports
- `ci-local.sh --changed` now resolves the Go helper sourced by `worktree-merged-report.sh` instead of checking the entire shell file set because of that path. Unresolved sources still trigger the full check.
