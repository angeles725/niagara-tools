#!/usr/bin/env bats
# worktree-merged-report.bats — scripts/worktree-merged-report.sh (#1542) lists the worktrees whose branch is already
# merged into origin/main, with their size, and only reports: nothing is deleted. Real git on a throwaway repository
# whose origin/main is a local ref; XDG_CACHE_HOME is the test's own.
bats_require_minimum_version 1.5.0

load helpers/prebuild

setup_file() {
  local root; root="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime
  . "$root/go/go-tool.sh"
  go_tool_bin_once "$root/go" ci-steps
}

g() { local d="$1"; shift; git -C "$d" -c user.name=t -c user.email=t@example.com -c commit.gpgsign=false "$@"; }

setup() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  export XDG_CACHE_HOME="$BATS_TEST_TMPDIR/xdg" GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
  R="$BATS_TEST_TMPDIR/main"; W="$BATS_TEST_TMPDIR/wt"
  mkdir -p "$R/scripts" "$W"
  cp "$ROOT/scripts/worktree-merged-report.sh" "$R/scripts/"
  ln -s "$ROOT/go" "$R/go"
  printf 'go\n' > "$R/.gitignore"
  g "$R" init -q -b main
  printf 'a\n' > "$R/a.txt"; g "$R" add -A; g "$R" commit -qm base
  g "$R" update-ref refs/remotes/origin/main HEAD
  REPORT="$R/scripts/worktree-merged-report.sh"
}

# branch_wt <name> — a worktree $W/<name> on a new branch with one commit of its own (not merged yet)
branch_wt() {
  g "$R" worktree add -q "$W/$1" -b "$1"
  printf '%s\n' "$1" > "$W/$1/$1.txt"
  head -c 50000 /dev/zero > "$W/$1/payload.bin"
  g "$W/$1" add -A; g "$W/$1" commit -qm "feat: $1"
}
# land <name> — origin/main moves to contain the branch (a merge: the branch tip becomes an ancestor)
land() { g "$R" merge -q --no-ff --no-edit "$1"; g "$R" update-ref refs/remotes/origin/main HEAD; }

@test "WR1: a merged branch is listed with its size and path; an unmerged one, the main worktree and a fresh one are not" {
  branch_wt merged; branch_wt open
  g "$R" worktree add -q "$W/fresh" -b fresh
  land merged
  run -0 bash "$REPORT"
  [[ "$output" == "worktree-merged: 1 worktrees already merged into origin/main hold "*"(report only; remove with: git worktree remove <path>)"* ]]
  [[ "$output" == *"  merged  $W/merged"* ]]
  [[ "$output" != *"$W/open"* ]]
  [[ "$output" != *"$W/fresh"* ]]
  [[ "$output" != *"$R"$'\n'* ]]
  [[ "$output" =~ [0-9.]+\ (KB|MB|GB)\ \ merged ]]
}

@test "WR2: a branch whose commits are already in the base by patch (a rebase-merge) is listed" {
  branch_wt rebased
  printf 'b\n' > "$R/b.txt"; g "$R" add -A; g "$R" commit -qm "docs: b"       # the base moves on, so the pick is a new commit
  g "$R" cherry-pick rebased >/dev/null
  g "$R" update-ref refs/remotes/origin/main HEAD
  run -0 bash "$REPORT"
  [[ "$output" == *"  rebased  $W/rebased"* ]]
}

@test "WR3: a merged worktree with uncommitted changes is listed and marked" {
  branch_wt dirty; land dirty
  printf 'x\n' >> "$W/dirty/dirty.txt"
  run -0 bash "$REPORT"
  [[ "$output" == *"$W/dirty  (uncommitted changes)"* ]]
}

@test "WR4: it only reports: every worktree, branch and file is still there afterwards" {
  branch_wt merged; land merged
  run -0 bash "$REPORT"
  [ -f "$W/merged/payload.bin" ]
  g "$R" rev-parse --verify -q refs/heads/merged
  [ "$(g "$R" worktree list | wc -l)" -eq 2 ]
}

@test "WR5: --cache prints nothing and writes the report where ci-local reads its first line" {
  branch_wt merged; land merged
  run -0 bash "$REPORT" --cache
  [ -z "$output" ]
  head -n 1 "$XDG_CACHE_HOME/niagara-tools/worktrees-merged.txt" | grep -q '^worktree-merged: 1 worktrees already merged into origin/main hold '
}

@test "WR6: nothing merged is one line saying so" {
  branch_wt open
  run -0 bash "$REPORT"
  [ "$output" = "worktree-merged: no worktree is merged into origin/main" ]
}

@test "WR7: run from another repository it reports its own clone" {
  branch_wt merged; land merged
  git init -q "$BATS_TEST_TMPDIR/foreign"
  run -0 bash -c "cd '$BATS_TEST_TMPDIR/foreign' && bash '$REPORT'"
  [[ "$output" == *"$W/merged"* ]]
}

@test "WR8: --base names what merged means, and a base that does not exist is exit 3" {
  branch_wt merged; land merged
  run -0 bash "$REPORT" --base main
  [[ "$output" == *"$W/merged"* ]]
  run -3 bash "$REPORT" --base nope
  [[ "$output" == *"worktree-merged-report: no nope in $R"* ]]
  run -2 bash "$REPORT" --what
}

# sc_fixture — a throwaway clone of this script, go/go-tool.sh it sources, an unrelated script and a workflow that
# lints all three with shellcheck; origin/main is its first commit. Prints the fixture root.
sc_fixture() {
  local f="$BATS_TEST_TMPDIR/sc"
  mkdir -p "$f/scripts" "$f/go" "$f/.github/workflows"
  cp "$ROOT/scripts/worktree-merged-report.sh" "$f/scripts/"
  cp "$ROOT/go/go-tool.sh" "$f/go/"
  printf '#!/usr/bin/env bash\necho unrelated\n' > "$f/scripts/unrelated.sh"
  printf 'name: CI\non: pull_request\njobs:\n  lint:\n    runs-on: ubuntu-latest\n    steps:\n      - name: shellcheck\n        run: shellcheck scripts/*.sh go/*.sh\n' \
    > "$f/.github/workflows/ci.yml"
  printf '%s\n' "$f"
}
# sc_changed <fixture> — commit the fixture as origin/main, touch this script, run `ci-steps changed` in it
sc_changed() {
  g "$1" init -q -b main; g "$1" add -A; g "$1" commit -qm base; g "$1" update-ref refs/remotes/origin/main HEAD
  printf '# touched\n' >> "$1/scripts/worktree-merged-report.sh"
  cd "$1" || return
  run --separate-stderr "$ROOT/go/bin/ci-steps" changed --ci-file .github/workflows/ci.yml --tree "$BATS_TEST_TMPDIR/tree"
}

@test "WR9: a change to this script is shellchecked with go/go-tool.sh it sources, not with CI's whole file set" {
  # Mutation: WR9 -- without the source=SCRIPTDIR directive the source line is unresolved and every script is checked.
  f="$(sc_fixture)"
  sc_changed "$f"
  [ "$status" -eq 0 ]
  # shellcheck disable=SC2154  # $stderr is set by bats run --separate-stderr
  [ "$stderr" = "" ]
  [ "$output" = $'shellcheck\tgo/go-tool.sh\nshellcheck\tscripts/worktree-merged-report.sh' ]
  [ -f "$BATS_TEST_TMPDIR/tree/go/go-tool.sh" ]
  [ ! -e "$BATS_TEST_TMPDIR/tree/scripts/unrelated.sh" ]
}

@test "WR10: a source line no file resolves still checks CI's whole file set, and says which line" {
  f="$(sc_fixture)"
  printf '%s\n' '#!/usr/bin/env bash' ". \"\$(pick)\"" > "$f/scripts/dynamic.sh"
  sc_changed "$f"
  [ "$status" -eq 0 ]
  # shellcheck disable=SC2154  # $stderr is set by bats run --separate-stderr
  [ "$stderr" = "ci-steps changed: scripts/dynamic.sh:2: cannot resolve the sourced path; shellchecking CI's whole file set" ]
  [ "$output" = $'shellcheck\tgo/go-tool.sh\nshellcheck\tscripts/dynamic.sh\nshellcheck\tscripts/unrelated.sh\nshellcheck\tscripts/worktree-merged-report.sh' ]
  [ -f "$BATS_TEST_TMPDIR/tree/scripts/unrelated.sh" ]
}
