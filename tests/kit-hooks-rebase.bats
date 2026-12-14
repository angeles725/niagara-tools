#!/usr/bin/env bats
# kit-hooks-rebase.bats — the kit's git hooks stay quiet while a rebase or a cherry-pick replays commits, and a rebase
# of a branch that touches go/ rebuilds the kit-state binary at most once (#1541). Before: post-commit (every replayed
# commit) and post-checkout ran `kit-state --write`, and every replayed commit that rewrote a file under go/ moved its
# mtime past the binary, so go_tool_bin rebuilt it again: one `kit-state: rebuilding` line per commit (about 30 for a
# 17-commit branch, 12-26 minutes per shipped PR).
#
# git is REAL, on throwaway repos. go/ is a tiny module of its own (a kit-state command that only logs its runs) so the
# test can commit real changes under go/; HOME's caches and the shared binary cache are the test's own.
bats_require_minimum_version 1.5.0

setup_file() {
  GOCACHE="$(go env GOCACHE)" GOMODCACHE="$(go env GOMODCACHE)"
  export GOCACHE GOMODCACHE
}

g() { local d="$1"; shift; git -C "$d" -c user.name=t -c user.email=t@example.com -c commit.gpgsign=false "$@"; }

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  export XDG_CACHE_HOME="$BATS_TEST_TMPDIR/xdg"   # the shared binary cache never reaches the real ~/.cache
  export KIT_STATE_LOG="$BATS_TEST_TMPDIR/log" GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
  O="$BATS_TEST_TMPDIR/origin"; C="$BATS_TEST_TMPDIR/clone"
  mkdir -p "$O/go/cmd/kit-state" "$O/build-n4-module-kit/toolbelt"
  cp -R "$REPO/.githooks" "$O/"
  cp "$REPO/.gitignore" "$O/"
  cp "$REPO/go/go-tool.sh" "$O/go/"
  cp "$REPO/build-n4-module-kit/toolbelt/kit-state.sh" "$O/build-n4-module-kit/toolbelt/"
  printf 'module example.com/fx\n\ngo 1.21\n' > "$O/go/go.mod"
  cat > "$O/go/cmd/kit-state/main.go" <<'GO'
package main

import (
	"fmt"
	"os"
)

// a stand-in for kit-state: it only appends one line per run to $KIT_STATE_LOG
func main() {
	if p := os.Getenv("KIT_STATE_LOG"); p != "" {
		if f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
			fmt.Fprintln(f, "kit-state")
			f.Close()
		}
	}
}
GO
  g "$O" init -q -b main
  g "$O" add -A
  g "$O" commit -qm base
  git clone -q "$O" "$C"
  # hooks that log their own name, then run the kit's real hook of that name
  mkdir -p "$BATS_TEST_TMPDIR/hooks"
  local h
  for h in post-checkout post-commit post-merge post-rewrite; do
    # shellcheck disable=SC2016  # the hook's own $KIT_STATE_LOG and "$@", expanded when the hook runs
    printf '#!/usr/bin/env bash\necho "hook %s" >> "$KIT_STATE_LOG"\nexec bash "%s/.githooks/%s" "$@"\n' "$h" "$C" "$h" \
      > "$BATS_TEST_TMPDIR/hooks/$h"
    chmod +x "$BATS_TEST_TMPDIR/hooks/$h"
  done
  g "$C" config core.hooksPath "$BATS_TEST_TMPDIR/hooks"
  # a feature branch of five commits, each adding a file under go/; main then moves on without touching go/
  g "$C" switch -q -c feat
  local i
  for i in 1 2 3 4 5; do
    mkdir -p "$C/go/internal/p$i"
    printf 'package p%s\n' "$i" > "$C/go/internal/p$i/p$i.go"
    g "$C" add -A
    g "$C" commit -qm "feat: p$i"
  done
  g "$C" switch -q main
  printf 'x\n' > "$C/m.txt"; g "$C" add -A; g "$C" commit -qm "docs: m"
  g "$C" switch -q feat
  bash "$C/build-n4-module-kit/toolbelt/kit-state.sh" --write   # the binary is built and current at the branch tip
  : > "$KIT_STATE_LOG"
}

# runs <log> — how many times kit-state ran, and rebuilds <text> — how many `rebuilding` lines it printed.
runs() { grep -c '^kit-state$' "$KIT_STATE_LOG" || true; }
rebuilds() { grep -c 'rebuilding' <<<"$1" || true; }

@test "KR1: a rebase of five commits that touch go/ rebuilds kit-state at most once and runs the hooks' kit-state once" {
  # Mutation: KR1 -- hooks that run kit-state per replayed commit (or an mtime-only staleness check) rebuild again and again.
  run -0 g "$C" rebase main
  local n; n="$(rebuilds "$output")"
  echo "# rebuilding lines: $n; kit-state runs: $(runs); hooks: $(grep '^hook' "$KIT_STATE_LOG" | sort | uniq -c | tr -s ' ' | tr '\n' ',')" >&3
  [ "$n" -le 1 ]
  [ "$(g "$C" rev-list --count main..HEAD)" -eq 5 ]
  [ "$(runs)" -eq 1 ]
  # post-rewrite fires once, at the end, and its kit-state run is the last thing the log shows
  [ "$(grep -c '^hook post-rewrite' "$KIT_STATE_LOG")" -eq 1 ]
  [ "$(tail -n 1 "$KIT_STATE_LOG")" = kit-state ]
}

@test "KR2: a cherry-pick of a range runs kit-state once, after the last commit, and rebuilds at most once" {
  g "$C" switch -q main
  : > "$KIT_STATE_LOG"
  run -0 g "$C" cherry-pick feat~4..feat
  local n; n="$(rebuilds "$output")"
  echo "# rebuilding lines: $n; kit-state runs: $(runs); hooks: $(grep '^hook' "$KIT_STATE_LOG" | sort | uniq -c | tr -s ' ' | tr '\n' ',')" >&3
  [ "$n" -le 1 ]
  [ "$(grep -c '^hook post-commit' "$KIT_STATE_LOG")" -eq 4 ]
  [ "$(runs)" -eq 1 ]                                   # the commit that ends the sequence regenerates; the three before it are quiet
  [ "$(tail -n 1 "$KIT_STATE_LOG")" = kit-state ]
}

@test "KR3: a single cherry-pick and a plain commit still regenerate the state" {
  g "$C" switch -q main
  : > "$KIT_STATE_LOG"
  run -0 g "$C" cherry-pick feat
  [ "$(runs)" -eq 1 ]
  : > "$KIT_STATE_LOG"
  run -0 g "$C" commit -q --allow-empty -m "chore: empty"
  [ "$(runs)" -eq 1 ]
}

@test "KR4: a conflicted rebase stays quiet until it ends, then regenerates once" {
  g "$C" switch -q main                                               # main and feat both add go/internal/p1/p1.go
  mkdir -p "$C/go/internal/p1"
  printf 'package p1\n\nvar Main = 1\n' > "$C/go/internal/p1/p1.go"
  g "$C" add -A; g "$C" commit -qm "feat: p1 on main"
  g "$C" switch -q feat
  : > "$KIT_STATE_LOG"
  run -1 g "$C" rebase main                                         # stops on the p1 conflict
  [ -d "$C/.git/rebase-merge" ]
  local mid; mid="$(runs)"
  printf 'package p1\n\nvar Main = 1\n' > "$C/go/internal/p1/p1.go"
  g "$C" add -A
  run -0 env GIT_EDITOR=true git -C "$C" -c user.name=t -c user.email=t@example.com -c commit.gpgsign=false rebase --continue
  [ "$(rebuilds "$output")" -le 1 ]
  [ "$(runs)" -le $((mid + 1)) ]
  [ "$(tail -n 1 "$KIT_STATE_LOG")" = kit-state ]
}

# _hook_runs — run each of the four hooks by hand while the git dir is in a mid-sequence state, and print
# how many times kit-state ran for it.
_hook_runs() {
  local h
  for h in post-checkout post-commit post-merge post-rewrite; do
    : > "$KIT_STATE_LOG"
    env -C "$C" bash ".githooks/$h" </dev/null >/dev/null 2>&1
    printf '%s=%s ' "$h" "$(runs)"
  done
}

@test "KR5: while .git/rebase-merge or .git/rebase-apply exists only post-rewrite runs kit-state" {
  local d
  for d in rebase-merge rebase-apply; do
    mkdir "$C/.git/$d"
    run _hook_runs
    [ "$output" = "post-checkout=0 post-commit=0 post-merge=0 post-rewrite=1 " ] || { echo "$d: $output" >&2; return 1; }
    rmdir "$C/.git/$d"
  done
  run _hook_runs
  [ "$output" = "post-checkout=1 post-commit=1 post-merge=1 post-rewrite=1 " ]
}

@test "KR6: CHERRY_PICK_HEAD with commits left to replay is quiet; with none left it runs" {
  mkdir "$C/.git/sequencer"
  : > "$C/.git/CHERRY_PICK_HEAD"
  printf 'pick aaaaaaa one\npick bbbbbbb two\n' > "$C/.git/sequencer/todo"   # the one being committed, and one more
  run _hook_runs
  [ "$output" = "post-checkout=0 post-commit=0 post-merge=0 post-rewrite=1 " ] || { echo "$output" >&2; return 1; }
  printf 'pick bbbbbbb two\n' > "$C/.git/sequencer/todo"                      # only the one being committed
  run _hook_runs
  [ "$output" = "post-checkout=1 post-commit=1 post-merge=1 post-rewrite=1 " ] || { echo "$output" >&2; return 1; }
}

@test "KR7: a hook stage prints '<stage> <s>s' under KIT_HOOKS_TIMING=1, and a fast hook is silent without it" {
  run env -C "$C" bash .githooks/post-merge </dev/null
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  run env -C "$C" KIT_HOOKS_TIMING=1 bash .githooks/post-merge </dev/null
  [ "$status" -eq 0 ]
  [[ "$output" =~ kit-hooks:\ skill-drift\ [0-9]+s ]]
  [[ "$output" =~ kit-hooks:\ kit-state\ [0-9]+s ]]
}
