### Changed — share concurrent Go tool builds across worktrees

- `go_tool_bin` waits up to 30 seconds for a build of the same tool and source hash, then rechecks the cache
  and verifies the waiting worktree's sources before reuse. Other tools and hashes still build independently.
  If opening the lock fails (including in Bash POSIX mode), `flock` is unavailable, or the wait times out,
  a cache miss still builds independently. On Bash versions
  with `BASHPID`, sibling subshells use distinct temporary outputs for their shared cache entry.
