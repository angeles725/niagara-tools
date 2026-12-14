### Fixed — kit hooks: a rebase no longer rebuilds the Go tools once per replayed commit (#1541)

- `go_tool_bin` decided a binary was stale when any source had a newer mtime, and a rebase rewrites the files of every
  replayed commit. It now compares the sha256 of the sources with the stamp `go/bin/.<tool>.srchash`; mtime only
  decides whether hashing is worth it. A `touch` or a checkout with the same content is not a rebuild (`GT15`-`GT18`).
- `post-checkout`, `post-commit` and `post-merge` exit quietly while `.git/rebase-merge`, `.git/rebase-apply` or a
  cherry-pick/revert sequence with commits left is on disk; `post-rewrite` (the end of a rebase) and the last
  cherry-picked commit run `kit-state --write` and the skill check once. `CHERRY_PICK_HEAD` alone does not silence the
  hook: git keeps it during the last pick's post-commit and a lone cherry-pick has no later hook.
- A hook stage that takes a second or more prints `kit-hooks: <stage> <s>s` (`KIT_HOOKS_TIMING=1`: all stages).
- Measured on a throwaway clone, a 5-commit rebase that touches `go/`: hooks fired post-checkout 1, post-commit 5,
  post-rewrite 1; `kit-state: rebuilding` lines 5 before, 0 after; kit-state runs 7 before, 1 after. A 4-commit
  cherry-pick: post-commit 4; rebuilding lines 4 before, 1 after; kit-state runs 4 before, 1 after.
