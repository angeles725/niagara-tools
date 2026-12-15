#!/usr/bin/env bats
# wait-helper.bats — tests/helpers/wait.bash (#1550): wait_for polls a command until it succeeds, bounded by a
# timeout, so a test waits for the event it needs instead of a fixed `sleep N`.

load helpers/wait

# _us — microseconds since the epoch (no bc: bash 5 only)
_us() { printf '%s' "${EPOCHREALTIME//[.,]/}"; }

@test "WH1: wait_for returns at once when the command already succeeds" {
  local t0; t0=$(_us)
  run wait_for 10 true
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  (( $(_us) - t0 < 2000000 ))
}

@test "WH2: wait_for sees an event another process produces after a delay, and returns before the timeout" {
  ( sleep 0.3; touch "$BATS_TEST_TMPDIR/ready" ) &
  local t0; t0=$(_us)
  run wait_for 20 test -e "$BATS_TEST_TMPDIR/ready"
  [ "$status" -eq 0 ]
  (( $(_us) - t0 < 10000000 ))
  wait
}

@test "WH3: wait_for fails with the command named after the timeout, and never earlier" {
  local t0; t0=$(_us)
  run wait_for 1 test -e "$BATS_TEST_TMPDIR/never"
  [ "$status" -eq 1 ]
  [ "$output" = "wait_for: timed out after 1s waiting for: test -e $BATS_TEST_TMPDIR/never" ]
  (( $(_us) - t0 >= 1000000 ))
}

@test "WH4: wait_for_file waits for a path, and a bad timeout is a usage error (exit 2, nothing run)" {
  ( sleep 0.2; touch "$BATS_TEST_TMPDIR/f" ) &
  run wait_for_file 20 "$BATS_TEST_TMPDIR/f"
  [ "$status" -eq 0 ]
  wait
  run wait_for abc touch "$BATS_TEST_TMPDIR/ran"
  [ "$status" -eq 2 ]
  [[ "$output" == "wait_for: usage: wait_for <timeout-seconds> <command> [args...]"* ]]
  [ ! -e "$BATS_TEST_TMPDIR/ran" ]
  run wait_for 5
  [ "$status" -eq 2 ]
}
