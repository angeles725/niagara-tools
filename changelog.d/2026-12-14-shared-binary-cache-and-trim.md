### Added — shared binary cache, a bounded Go build cache and a merged-worktree report (#1542)

- `go_tool_bin` builds a tool once per source hash into `${XDG_CACHE_HOME:-~/.cache}/niagara-tools/bin/<hash>/<tool>`
  and `go/bin/<tool>` becomes a link to it: worktrees on the same sources share one binary (55 worktrees held ~4 GB
  of `go/bin`). A cache hit needs no toolchain; an entry the trim removed is rebuilt on the next call; no cache root
  or a directory that cannot be created builds into `go/bin` as before. A source edited during a build is exit 3.
- `scripts/gocache-trim.sh`: removes Go build cache files unused for N days (default 7), then the oldest until the
  cache is under a cap (default 15 GB), and shared binaries unused for N days. `--days`, `--max-gb`, `--dry-run`,
  `--if-due` (once a day, by a stamp), `--quiet`; `GOCACHE` and `XDG_CACHE_HOME` are overridable. `.githooks/post-merge`
  starts it detached after a pull (`GOCACHE_TRIM=0` turns it off); `scripts/ci-local.sh` prints what the last run freed.
- `scripts/worktree-merged-report.sh`: the worktrees whose branch is already merged into origin/main, with size, and
  `ci-local.sh` prints their count. Report only: nothing is deleted.
- `host-budget` WARN for a Go cache above 20 GB now names `scripts/gocache-trim.sh` before `go clean -cache`.
- `BUILD-LOOP.md` § 7 documents the WSL disk maintenance (`fstrim`, `wsl --shutdown`, compact, `--set-sparse true`).
