#!/usr/bin/env bash
# q.sh — run ONE query command from a chosen directory and record it literally: command, stdout, stderr and the real exit code, nothing truncated.
#
# A research probe that records a query by hand loses the truth three ways: it cuts the output (a fixed head -60), it hardcodes the repository path, and it
# records the exit status of the LAST stage of a pipeline, so `grep ... | head` records success when grep failed. This helper runs the command under
# pipefail, keeps stdout and stderr in two labelled sections with their line counts, never truncates, and takes the directory from -C (default: the current
# directory), so nothing is hardcoded. [ev: issue #1329]
#
# Record layout (never truncated, stdout and stderr kept apart):
#   === [LABEL] <UTC time> ===
#   $ COMMAND
#   --- stdout (N lines)
#   ...
#   --- stderr (N lines)
#   ...
#   --- exit CODE
#
# Usage:  q.sh [-C DIR] [-o LOGFILE | -O LOGFILE] [-e] [--] LABEL COMMAND
#   LABEL     short non-empty one-line id of the query (e.g. c10-unclean-1)
#   COMMAND   one string, run as `bash -c "set -o pipefail; COMMAND"`: the recorded exit code is the pipeline's (the rightmost failing stage), not the last stage's
#   -C DIR    run the command in DIR (default: the current directory); a DIR that cannot be entered is exit 3
#   -o FILE   append the record to FILE as well as printing it (relative to DIR; created with its directory if missing)
#   -O FILE   like -o, but TRUNCATE FILE first (a rerun replaces the old record instead of appending a second one); at most one of -o / -O, once
#   -e        make q.sh itself exit with the command's exit code (default: exit 0 once the record is written, because a zero-hit grep legitimately exits 1)
# Exit:   0 recorded (or the command's exit with -e) · 2 usage (an empty or blank label or command, a repeated or mixed -o / -O, an unknown option) · 3 environment
# Scratch: one directory under the system temp directory ($TMPDIR, else /tmp), removed by a trap installed before it is created. No network, no version control.
# Mutation: Q2 -- dropping `set -o pipefail` from the command records the last stage's exit (tests/probe-helpers.bats)
# VCS-free by design.
# Stays bash: its job is to run COMMAND as a shell command line (bash -c, under pipefail) and record the
# pipeline's own exit code. A Go port would still exec bash for the command, so it would add nothing.
set -euo pipefail

LOG=""; STRICT=0; TRUNC=0; DIR=""
while [ $# -gt 0 ]; do
  case $1 in
    -o) [ $# -ge 2 ] || { echo "q.sh: -o needs a file" >&2; exit 2; }; [ -z "$LOG" ] || { echo "q.sh: give only one of -o / -O" >&2; exit 2; }; LOG=$2; shift 2 ;;
    -O) [ $# -ge 2 ] || { echo "q.sh: -O needs a file" >&2; exit 2; }; [ -z "$LOG" ] || { echo "q.sh: give only one of -o / -O" >&2; exit 2; }; LOG=$2; TRUNC=1; shift 2 ;;
    -C) [ $# -ge 2 ] || { echo "q.sh: -C needs a directory" >&2; exit 2; }; DIR=$2; shift 2 ;;
    -e) STRICT=1; shift ;;
    --) shift; break ;;
    -*) echo "q.sh: unknown option $1" >&2; exit 2 ;;
    *) break ;;
  esac
done
if [ $# -ne 2 ]; then echo "usage: q.sh [-C DIR] [-o LOGFILE | -O LOGFILE] [-e] [--] LABEL COMMAND   (exactly two arguments: quote the command)" >&2; exit 2; fi
LABEL=$1; CMD=$2
case $LABEL in '') echo "q.sh: LABEL is empty" >&2; exit 2 ;; *$'\n'*) echo "q.sh: LABEL must be one line" >&2; exit 2 ;; esac
case $CMD in '') echo "q.sh: COMMAND is empty" >&2; exit 2 ;; esac
[ -n "${CMD//[[:space:]]/}" ] || { echo "q.sh: COMMAND is blank" >&2; exit 2; }

if [ -n "$DIR" ]; then cd -- "$DIR" || { echo "q.sh: cannot cd to $DIR" >&2; exit 3; }; fi

if [ -n "$LOG" ]; then mkdir -p -- "$(dirname -- "$LOG")" || { echo "q.sh: cannot create log directory" >&2; exit 3; }; fi
# -O truncates only after the arguments were validated, and before the command runs (a failed run still leaves a fresh, empty log)
if [ "$TRUNC" -eq 1 ]; then : >"$LOG" || { echo "q.sh: cannot truncate $LOG" >&2; exit 3; }; fi

scratch=""
trap 'if [ -n "$scratch" ]; then rm -rf -- "$scratch"; fi' EXIT   # installed before the directory exists; removes only the one created below
scratch=$(mktemp -d "${TMPDIR:-/tmp}/q.sh.XXXXXX") || { echo "q.sh: mktemp failed" >&2; exit 3; }

rc=0
bash -c "set -o pipefail; $CMD" >"$scratch/out" 2>"$scratch/err" || rc=$?

record() {
  echo "=== [$LABEL] $(date -u +%Y-%m-%dT%H:%MZ) ==="
  echo "\$ $CMD"
  echo "--- stdout ($(wc -l <"$scratch/out") lines)"
  cat -- "$scratch/out"
  echo "--- stderr ($(wc -l <"$scratch/err") lines)"
  cat -- "$scratch/err"
  echo "--- exit $rc"
  echo
}
if [ -n "$LOG" ]; then record | tee -a -- "$LOG"; else record; fi
[ "$STRICT" -eq 1 ] && exit "$rc"
exit 0
