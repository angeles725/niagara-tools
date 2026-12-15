#!/usr/bin/env bats
# gocache-trim.bats — scripts/gocache-trim.sh (#1542): the Go build cache is trimmed by age and by a size cap, oldest
# first, never wiped; the shared kit binaries unused for N days go with it; --dry-run changes nothing; --if-due runs at
# most once a day; .githooks/post-merge starts it after a pull.
#
# GOCACHE and XDG_CACHE_HOME are the test's own temp directories: the real ~/.cache/go-build is never read or written.
bats_require_minimum_version 1.5.0

load helpers/wait

setup() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  TRIM="$ROOT/scripts/gocache-trim.sh"
  export GOCACHE="$BATS_TEST_TMPDIR/go-build" XDG_CACHE_HOME="$BATS_TEST_TMPDIR/xdg" GOCACHE_TRIM_REPORT=0
  NT="$XDG_CACHE_HOME/niagara-tools"; CB="$NT/bin"
  mkdir -p "$GOCACHE" "$CB"
  printf 'This directory holds cached build artifacts from the Go build system.\n' > "$GOCACHE/README"
  printf '1\n' > "$GOCACHE/trim.txt"
  touch -d '30 days ago' "$GOCACHE/README" "$GOCACHE/trim.txt"
}

# entry <hex2> <name> <bytes> <days old> — a cache file the way Go lays them out: <GOCACHE>/<2 hex>/<name>
entry() {
  mkdir -p "$GOCACHE/$1"
  head -c "$3" /dev/zero > "$GOCACHE/$1/$2"
  touch -d "$4 days ago" "$GOCACHE/$1/$2"
}
# bin_entry <name> <days old> — a shared binary directory <niagara-tools>/bin/<name>
bin_entry() {
  mkdir -p "$CB/$1"
  head -c 1000 /dev/zero > "$CB/$1/tool"
  touch -d "$2 days ago" "$CB/$1"
}
H1=$(printf 'a%.0s' {1..64}); H2=$(printf 'b%.0s' {1..64})
exists() { [ -e "$GOCACHE/$1" ]; }
gone() { [ ! -e "$GOCACHE/$1" ]; }

@test "GC-T1: files unused for more than 7 days go; newer files and the cache's own README and trim.txt stay" {
  # Mutation: GC-T1 -- trimming by size alone (or wiping) removes the hot entries too.
  entry ab old-a 1000 10; entry ab old-b 1000 8; entry cd fresh 1000 2; entry cd newest 1000 0
  run -0 bash "$TRIM"
  [[ "$output" == *"$GOCACHE: removed 2 files (2 KB): 2 (2 KB) unused for 7 days, 0 (0 KB) over the 15 GB cap; cache now 2 KB"* ]]
  gone ab/old-a
  gone ab/old-b
  exists cd/fresh
  exists cd/newest
  exists README
  exists trim.txt
}

@test "GC-T2: above the cap, the oldest files go first until the cache is under it, and the newest stay" {
  # five fresh files of 400 000 bytes (2 MB) against a 1 MB cap: the three oldest go, 800 KB stays
  local i
  for i in 1 2 3 4 5; do entry "a$i" f 400000 "$i"; done
  run -0 bash "$TRIM" --max-gb 0.001
  [[ "$output" == *"removed 3 files (1.2 MB): 0 (0 KB) unused for 7 days, 3 (1.2 MB) over the 0.001 GB cap; cache now 800 KB"* ]]
  gone a5/f; gone a4/f; gone a3/f
  exists a2/f; exists a1/f
}

@test "GC-T3: age first, then the cap, on what is left" {
  entry aa stale 400000 20
  local i
  for i in 1 2 3; do entry "b$i" f 400000 "$i"; done
  run -0 bash "$TRIM" --max-gb 0.001
  gone aa/stale
  gone b3/f                                   # 1.2 MB left after the age step: the oldest of them goes
  exists b2/f; exists b1/f
  [[ "$output" == *"removed 2 files"*"1 (400 KB) over the 0.001 GB cap"* ]]
}

@test "GC-T4: --days changes the age" {
  entry ab two 1000 3; entry ab one 1000 1
  run -0 bash "$TRIM" --days 2
  gone ab/two
  exists ab/one
}

@test "GC-T5: --dry-run prints what would go and changes nothing: no file, no stamp, no last-run note" {
  entry ab old 1000 10; bin_entry "$H1" 10
  run -0 bash "$TRIM" --dry-run --if-due
  [[ "$output" == *"would remove 1 files (1 KB)"* ]]
  [[ "$output" == *"would remove 1 binary entries"* ]]
  exists ab/old
  [ -d "$CB/$H1" ]
  [ ! -e "$NT/gocache-trim.stamp" ]
  [ ! -e "$NT/gocache-trim.last" ]
}

@test "GC-T6: a shared binary directory unused for 7 days goes, a recent one and a directory that is no sha256 stay" {
  bin_entry "$H1" 10; bin_entry "$H2" 1; bin_entry keepme 30
  run -0 bash "$TRIM"
  [[ "$output" == *"$CB: removed 1 binary entries"*"unused for 7 days"* ]]
  [ ! -e "$CB/$H1" ]
  [ -d "$CB/$H2" ]
  [ -d "$CB/keepme" ]
}

@test "GC-T7: the last-run note names what was freed, for ci-local to print" {
  entry ab old 1000 10; bin_entry "$H1" 10
  run -0 bash "$TRIM"
  [ "$(wc -l < "$NT/gocache-trim.last")" -eq 1 ]
  [[ "$(cat "$NT/gocache-trim.last")" == "$(date +%F) freed 2 KB (1 go-build files, 1 binary entries); go-build cache now 0 KB" ]]
}

@test "GC-T8: --if-due trims once a day: a second run inside the day does nothing, a stamp a day old runs again" {
  entry ab old 1000 10
  run -0 bash "$TRIM" --if-due --quiet
  [ -z "$output" ]
  [ -f "$NT/gocache-trim.stamp" ]
  gone ab/old
  entry cd old 1000 10
  run -0 bash "$TRIM" --if-due
  [ -z "$output" ]
  exists cd/old
  touch -d '2 days ago' "$NT/gocache-trim.stamp"
  run -0 bash "$TRIM" --if-due --quiet
  gone cd/old
  [ -z "$(find "$NT/gocache-trim.stamp" -mmin +5)" ]
}

@test "GC-T9: bad usage is exit 2 and changes nothing" {
  entry ab old 1000 10
  local a
  for a in "--days 0" "--days x" "--days" "--max-gb -1" "--max-gb" "--nope"; do
    # shellcheck disable=SC2086  # the case's own words
    run -2 bash "$TRIM" $a
    [[ "$output" == *"usage: gocache-trim.sh"* ]]
  done
  exists ab/old
}

@test "GC-T10: only <2 hex>/<file> entries are touched: nothing outside them goes, however old" {
  entry ab old 1000 10
  mkdir -p "$GOCACHE/zz" "$GOCACHE/ab/deep"
  printf 'x\n' > "$GOCACHE/zz/f"; printf 'x\n' > "$GOCACHE/ab/deep/f"; printf 'x\n' > "$GOCACHE/other.txt"
  touch -d '30 days ago' "$GOCACHE/zz/f" "$GOCACHE/ab/deep/f" "$GOCACHE/other.txt"
  run -0 bash "$TRIM"
  gone ab/old
  exists zz/f; exists ab/deep/f; exists other.txt; exists README
}

@test "GC-T11: a missing Go cache is no error, and a GOCACHE of / is never walked" {
  GOCACHE="$BATS_TEST_TMPDIR/absent" run -0 bash "$TRIM"
  [[ "$output" == *"no Go build cache to trim"* ]]
  GOCACHE=/ run -0 bash "$TRIM"
  [[ "$output" == *"no Go build cache to trim"* ]]
}

@test "GC-T12: a cache path with spaces is trimmed" {
  local d="$BATS_TEST_TMPDIR/my cache"
  mkdir -p "$d/ab"
  head -c 1000 /dev/zero > "$d/ab/old"; head -c 1000 /dev/zero > "$d/ab/new"
  touch -d '10 days ago' "$d/ab/old"
  GOCACHE="$d" run -0 bash "$TRIM"
  [ ! -e "$d/ab/old" ]
  [ -e "$d/ab/new" ]
}

# --- .githooks/post-merge starts the trim, at most once a day, only after a merge (the --ensure step).
_hook_fixture() {
  O="$BATS_TEST_TMPDIR/origin"; C="$BATS_TEST_TMPDIR/clone"
  export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 GOCACHE_TRIM_SYNC=1
  mkdir -p "$O"
  cp -R "$ROOT/.githooks" "$O/"
  ln -s "$ROOT/go" "$O/go"
  ln -s "$ROOT/scripts" "$O/scripts"
  g "$O" init -q -b main; g "$O" add -A; g "$O" commit -qm base
  git clone -q "$O" "$C"
  g "$C" config core.hooksPath .githooks
}
g() { local d="$1"; shift; git -C "$d" -c user.name=t -c user.email=t@example.com -c commit.gpgsign=false "$@"; }

@test "GC-T13: a pull trims once (the daily stamp), a commit, an amend and a checkout do not" {
  # Mutation: GC-T13 -- no call in post-merge leaves the cache unbounded; a call in every hook trims on every commit.
  _hook_fixture
  entry ab old 1000 10
  run -0 g "$C" commit -q --allow-empty -m "chore: empty"
  run -0 g "$C" commit -q --amend --allow-empty -m "chore: empty, reworded"
  run -0 g "$C" checkout -q -b side
  exists ab/old
  [ ! -e "$NT/gocache-trim.stamp" ]
  printf 'x\n' > "$O/change.txt"; g "$O" add -A; g "$O" commit -qm "feat: change"
  run -0 g "$C" pull -q --no-rebase origin main
  gone ab/old
  [ -f "$NT/gocache-trim.stamp" ]
  entry cd old 1000 10
  printf 'y\n' > "$O/change2.txt"; g "$O" add -A; g "$O" commit -qm "feat: change 2"
  run -0 g "$C" pull -q --no-rebase origin main
  exists cd/old                                   # the stamp is under a day old: the second pull trims nothing
}

@test "GC-T14: GOCACHE_TRIM=0 keeps a pull from trimming" {
  _hook_fixture
  entry ab old 1000 10
  printf 'x\n' > "$O/change.txt"; g "$O" add -A; g "$O" commit -qm "feat: change"
  GOCACHE_TRIM=0 run -0 g "$C" pull -q --no-rebase origin main
  exists ab/old
  [ ! -e "$NT/gocache-trim.stamp" ]
}

@test "GC-T15: without GOCACHE_TRIM_SYNC the hook starts the trim detached: the pull returns, the trim finishes by itself" {
  _hook_fixture
  unset GOCACHE_TRIM_SYNC
  entry ab old 1000 10
  printf 'x\n' > "$O/change.txt"; g "$O" add -A; g "$O" commit -qm "feat: change"
  run -0 g "$C" pull -q --no-rebase origin main
  [[ "$output" != *"gocache"* ]]                  # the detached trim prints nothing into the pull
  wait_for 10 gone ab/old   # the detached trim ends by itself: wait for its effect, not a fixed pause
  gone ab/old
}

@test "GC-T16: --if-due refreshes the merged-worktree report; --dry-run and GOCACHE_TRIM_REPORT=0 do not" {
  local R="$BATS_TEST_TMPDIR/kit"
  mkdir -p "$R/scripts"
  cp "$TRIM" "$ROOT/scripts/worktree-merged-report.sh" "$R/scripts/"
  ln -s "$ROOT/go" "$R/go"
  g "$R" init -q -b main
  printf 'a\n' > "$R/a.txt"; g "$R" add -A; g "$R" commit -qm base
  g "$R" update-ref refs/remotes/origin/main HEAD
  g "$R" worktree add -q "$BATS_TEST_TMPDIR/wt-merged" -b merged
  printf 'b\n' > "$BATS_TEST_TMPDIR/wt-merged/b.txt"; g "$BATS_TEST_TMPDIR/wt-merged" add -A; g "$BATS_TEST_TMPDIR/wt-merged" commit -qm b
  g "$R" merge -q --no-ff --no-edit merged; g "$R" update-ref refs/remotes/origin/main HEAD
  GOCACHE_TRIM_REPORT=0 run -0 bash "$R/scripts/gocache-trim.sh" --if-due --quiet
  [ ! -e "$NT/worktrees-merged.txt" ]
  rm -f "$NT/gocache-trim.stamp"
  run -0 bash "$R/scripts/gocache-trim.sh" --dry-run --if-due --quiet
  [ ! -e "$NT/worktrees-merged.txt" ]
  GOCACHE_TRIM_REPORT=1 run -0 bash "$R/scripts/gocache-trim.sh" --if-due --quiet
  head -n 1 "$NT/worktrees-merged.txt" | grep -q '^worktree-merged: 1 worktrees already merged into origin/main'
  [ -d "$BATS_TEST_TMPDIR/wt-merged" ]
}
