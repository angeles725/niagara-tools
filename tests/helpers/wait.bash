#!/usr/bin/env bash
# wait.bash — shared bats helpers that wait for an event instead of a fixed `sleep N` (#1550). Loaded with
# `load helpers/wait`. A sleep that IS the behaviour under test (a timer that must not fire early) stays a sleep,
# with a comment saying so; a sleep that only waits for something to happen becomes one of these.
#
#   wait_for <timeout-seconds> <command> [args...]   poll the command until it succeeds (exit 0), every 50 ms.
#       Returns 0 at once when it does; 1 after the timeout with one line naming the command; 2 on a bad call.
#       The command is the event: `test -e FILE`, `grep -q text FILE`, `kill -0 PID` ...
#   wait_for_file <timeout-seconds> <path>           wait_for test -e <path>
#
# The timeout is a bound for a failure, not the time a pass takes: give it seconds, a loaded host stretches
# the wait up to it and no further.

wait_for() {
  local limit="${1:-}"
  if [ $# -lt 2 ] || [[ ! "$limit" =~ ^[0-9]+$ ]]; then
    printf 'wait_for: usage: wait_for <timeout-seconds> <command> [args...]\n' >&2
    return 2
  fi
  shift
  local deadline=$(( ${EPOCHREALTIME//[.,]/} + limit * 1000000 ))
  until "$@" >/dev/null 2>&1; do
    if (( ${EPOCHREALTIME//[.,]/} >= deadline )); then
      printf 'wait_for: timed out after %ss waiting for: %s\n' "$limit" "$*" >&2
      return 1
    fi
    sleep 0.05
  done
}

wait_for_file() { wait_for "$1" test -e "$2"; }
