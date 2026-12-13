### Added

- `BUILD-LOOP.md` § 7 Shared host documents the pre-push runtime ("Push timeout"): about two minutes on the host that measured it, the first push in a worktree also builds the Go tools; give `git push` at least 5 minutes, never pipe it, and read `git ls-remote origin <branch>` after a timeout before retrying. It carries a `push_bounded` snippet that does that read, pinned by a bats case with a fake slow hook (issue #1496).
- `scripts/ci-local.sh` prints the seconds of every replayed step (`PASS <name> (12s)`, `FAIL <name> (exit 1, 12s)`), the total in its summary, and the total of a `--changed` run (which the pre-push hook runs). The per-stage seconds of the hook itself, the `CONTRIBUTING.md` § 8 rule and a `scripts/land.sh` are outside this change and remain.
