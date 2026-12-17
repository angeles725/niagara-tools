#!/usr/bin/env bats
# prebuild-helper.bats — tests/helpers/prebuild.bash (#1550): go_tool_bin_once makes each Go binary the bats suites
# exec current ONCE per bats run: the first caller builds it (through go_tool_bin), every other file of the run (also
# one running at the same moment under `bats -j`) waits for that build and skips it. The go dir here is a fixture
# whose go-tool.sh logs each go_tool_bin call, so no Go build runs.

load helpers/wait
load helpers/prebuild

setup() {
  unset PB_TRACE BUILD_GATE # Only the concurrency tests set these, inside their temporary directories.
  GD="$BATS_TEST_TMPDIR/go"
  LOG="$BATS_TEST_TMPDIR/calls.log"
  FAIL="$BATS_TEST_TMPDIR/fail"
  export LOG FAIL
  mkdir -p "$GD"
  cat >"$GD/go-tool.sh" <<'FAKE'
go_tool_bin() {
  printf 'build %s\n' "$2" >>"$LOG"
  [ -z "${PB_TRACE:-}" ] || printf '%s build %s\n' "$BASHPID" "$2" >>"$PB_TRACE"
  [ -z "${BUILD_SLEEP:-}" ] || sleep "$BUILD_SLEEP"
  [ -z "${BUILD_GATE:-}" ] || wait_for_file 20 "$BUILD_GATE"
  if [ -e "$FAIL" ]; then printf '%s: go build failed in %s\n' "$2" "$1" >&2; return 3; fi
  printf '%s/bin/%s\n' "$1" "$2"
}
FAKE
  export BATS_RUN_TMPDIR="$BATS_TEST_TMPDIR/run"
  mkdir -p "$BATS_RUN_TMPDIR"
}

# the first build of the run is over: its record exists and its lock is gone
_gap_closed() {
  compgen -G "$BATS_RUN_TMPDIR/prebuild/*.done" >/dev/null && ! compgen -G "$BATS_RUN_TMPDIR/prebuild/*.lock" >/dev/null
}
builds() { grep -c "^build $1\$" "$LOG" || true; }

# PB2 diagnostics (CI-only flake, #1550): inside ONE caller's subshell, log each mkdir/rmdir the helper runs (pid, path
# under the run dir, so the cksum key is visible, and the exit status) to $PB_TRACE. The real command runs unchanged and
# its exit status is returned as is; its stderr is not touched.
# shellcheck disable=SC2329  # called by the helper under test, through the shell
_trace_lock_ops() {
  mkdir() { _traced_op mkdir "$@"; }
  rmdir() { _traced_op rmdir "$@"; }
}
_traced_op() {
  local op="$1" rc=0 path
  shift
  command "$op" "$@" || rc=$?
  path="${*: -1}"
  printf '%s %s %s rc=%s\n' "$BASHPID" "$op" "${path#"$BATS_RUN_TMPDIR"/}" "$rc" >>"$PB_TRACE"
  return "$rc"
}
# printed before the assertions: bats shows a test's output only when it fails
_pb2_report() {
  local f
  printf 'PB2 diagnostics: builds alpha=%s; prebuild entries: %s\n' "$(builds alpha)" \
    "$(if cd "$BATS_RUN_TMPDIR/prebuild" 2>/dev/null; then printf '%s ' *; fi)"
  for f in "$BATS_TEST_TMPDIR"/trace.*; do
    [ -e "$f" ] || continue
    printf -- '-- caller %s:\n' "${f##*.}"
    head -n 20 "$f" || true
  done
}
build_started() { [ "$(builds "$1")" -ge 1 ]; }
# PB2c: the second caller is waiting (marker file $1) or has started a second build
_second_settled() { [ -e "$1" ] || [ "$(builds alpha)" -ge 2 ]; }

@test "PB1: each tool is built once per run: a second call for it builds nothing, another tool does build" {
  run go_tool_bin_once "$GD" alpha beta
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  run go_tool_bin_once "$GD" beta gamma alpha
  [ "$status" -eq 0 ]
  [ "$(sort "$LOG" | tr '\n' ' ')" = "build alpha build beta build gamma " ]
}

@test "PB2: callers running at the same moment share one build and all wait for it" {
  # shellcheck disable=SC2030,SC2031  # read by the fake go_tool_bin of this test's subshells; bats runs each test in its own
  export BUILD_SLEEP=1
  local i
  for i in 1 2 3 4; do
    (
      PB_TRACE="$BATS_TEST_TMPDIR/trace.$i"
      _trace_lock_ops
      go_tool_bin_once "$GD" alpha && : >"$BATS_TEST_TMPDIR/done.$i"
    ) &
  done
  wait
  _pb2_report
  [ "$(builds alpha)" -eq 1 ]
  for i in 1 2 3 4; do [ -e "$BATS_TEST_TMPDIR/done.$i" ]; done
}

@test "PB2b: a caller that stalls between its 'done?' check and taking the lock does not build a second time" {
  local flag="$BATS_TEST_TMPDIR/stalled"
  (
    # the stall: this caller has seen no record yet and is about to take the lock; it is held there until the
    # whole first build is over (record written, lock removed), the exact moment of the check-then-act gap
    # shellcheck disable=SC2329  # called by the helper under test, through the shell
    mkdir() {
      case "${*: -1}" in
        *.lock)
          : >"$flag"
          wait_for 20 _gap_closed || return 1
          ;;
      esac
      command mkdir "$@"
    }
    go_tool_bin_once "$GD" alpha && : >"$BATS_TEST_TMPDIR/done.late"
  ) &
  wait_for_file 10 "$flag"
  go_tool_bin_once "$GD" alpha
  wait
  [ "$(builds alpha)" -eq 1 ]
  [ -e "$BATS_TEST_TMPDIR/done.late" ]
  [ -z "$(compgen -G "$BATS_RUN_TMPDIR/prebuild/*.lock" || true)" ]
}

@test "PB2c: a caller whose mkdir of the lock reports success while the builder holds it does not build or clean up" {
  # The hosted PB2 failure (#1550): two callers got rc=0 from mkdir of one lock, both built, and one rmdir failed.
  # shellcheck disable=SC2030,SC2031  # read by the fake go_tool_bin of this test's subshells; bats runs each test in its own
  export BUILD_GATE="$BATS_TEST_TMPDIR/gate"
  local lied="$BATS_TEST_TMPDIR/lied" waiting="$BATS_TEST_TMPDIR/waiting" entries
  ( go_tool_bin_once "$GD" alpha 2>"$BATS_TEST_TMPDIR/err.1" && : >"$BATS_TEST_TMPDIR/done.1" ) &
  wait_for 10 build_started alpha   # the first caller holds the lock and is building
  (
    # shellcheck disable=SC2329  # called by the helper under test, through the shell
    mkdir() {
      case "${*: -1}" in
        *.lock) if [ -d "${*: -1}" ]; then : >"$lied"; return 0; fi ;;
      esac
      command mkdir "$@"
    }
    # observe the wait without changing it
    eval "$(declare -f wait_for | sed '1s/^wait_for/_real_wait_for/')"
    # shellcheck disable=SC2329  # called by the helper under test, through the shell
    wait_for() { : >"$waiting"; _real_wait_for "$@"; }
    go_tool_bin_once "$GD" alpha 2>"$BATS_TEST_TMPDIR/err.2" && : >"$BATS_TEST_TMPDIR/done.2"
  ) &
  # the second caller either waits (correct) or starts a second build; only then may the first build end
  wait_for 10 _second_settled "$waiting"
  : >"$BUILD_GATE"
  wait
  entries="$(cd "$BATS_RUN_TMPDIR/prebuild" && printf '%s ' *)"
  printf 'builds alpha=%s; entries: %s\nerr.1: %s\nerr.2: %s\n' "$(builds alpha)" "$entries" \
    "$(cat "$BATS_TEST_TMPDIR/err.1")" "$(cat "$BATS_TEST_TMPDIR/err.2")"
  [ -e "$lied" ]
  [ "$(builds alpha)" -eq 1 ]
  [ -e "$BATS_TEST_TMPDIR/done.1" ]
  [ -e "$BATS_TEST_TMPDIR/done.2" ]
  [ ! -s "$BATS_TEST_TMPDIR/err.1" ]
  [ ! -s "$BATS_TEST_TMPDIR/err.2" ]
  [[ "$entries" =~ ^[0-9]+\.done\ $ ]]   # the record only: no lock, owner marker or released directory left
}

@test "PB3: a failed build is exit 3 with go_tool_bin's message, and the next call tries again" {
  : >"$FAIL"
  run go_tool_bin_once "$GD" alpha
  [ "$status" -eq 3 ]
  [ "$output" = "alpha: go build failed in $GD" ]
  rm "$FAIL"
  run go_tool_bin_once "$GD" alpha
  [ "$status" -eq 0 ]
  [ "$(builds alpha)" -eq 2 ]
}

@test "PB4: a waiter whose builder failed builds the tool itself and reports the failure (never a silent skip)" {
  # shellcheck disable=SC2030,SC2031  # read by the fake go_tool_bin of this test's subshells; bats runs each test in its own
  export BUILD_SLEEP=1
  : >"$FAIL"
  ( rc=0; go_tool_bin_once "$GD" alpha 2>/dev/null || rc=$?; echo "$rc" >"$BATS_TEST_TMPDIR/rc.1" ) &
  wait_for 10 build_started alpha   # the first caller holds the build
  run go_tool_bin_once "$GD" alpha
  wait
  [ "$status" -eq 3 ]
  [ "$(cat "$BATS_TEST_TMPDIR/rc.1")" = 3 ]
  [ "$(builds alpha)" -eq 2 ]
}

@test "PB5: outside a bats run (no BATS_RUN_TMPDIR) every call builds, and a go dir without go-tool.sh is exit 3" {
  unset BATS_RUN_TMPDIR
  go_tool_bin_once "$GD" alpha
  go_tool_bin_once "$GD" alpha
  [ "$(builds alpha)" -eq 2 ]
  run go_tool_bin_once "$BATS_TEST_TMPDIR/nogo" alpha
  [ "$status" -eq 3 ]
  [ "$output" = "go_tool_bin_once: no go-tool.sh in $BATS_TEST_TMPDIR/nogo" ]
}

@test "PB6: no tool named is a usage error (exit 2)" {
  run go_tool_bin_once "$GD"
  [ "$status" -eq 2 ]
  [ "$output" = "go_tool_bin_once: usage: go_tool_bin_once <go-dir> <tool> [tool...]" ]
}
