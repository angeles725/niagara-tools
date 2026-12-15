#!/usr/bin/env bats
# cli-lib.bats — scripts/lib/cli.sh, the one `die` / usage / exit-code definition of the scripts/ helpers (#1551).
# The constants are pinned to the shared classes of build-n4-module-kit/EXIT-CODES.md (generated from
# go/internal/n4kit/exitcodes.go), so the bash names and the documented table cannot drift apart. The scripts that
# source the lib keep their own exit codes and stderr text (their own bats files pin those).
# shellcheck disable=SC2016  # the snippets run in a child bash, where the $... expands
# shellcheck disable=SC2154  # $stderr is set by bats run --separate-stderr

bats_require_minimum_version 1.5.0

setup() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  LIB="$ROOT/scripts/lib/cli.sh"
}

# Run <snippet> in a fresh bash that sourced the lib.
_lib() { run /bin/bash -c ". '$LIB'; $1"; }
# Run <snippet> with stdout and stderr kept apart: $output is stdout, $stderr is stderr.
_lib_split() { run --separate-stderr /bin/bash -c ". '$LIB'; $1"; }

# shared_code <class> — the code of a class in the "Shared meanings" table of EXIT-CODES.md (5 fields: | code | class | meaning |).
shared_code() {
  awk -F'|' -v c="$1" 'NF == 5 { n = $2; k = $3; gsub(/ /, "", n); gsub(/ /, "", k); if (k == c && n ~ /^[0-9]+$/) print n }' \
    "$ROOT/build-n4-module-kit/EXIT-CODES.md"
}

@test "CL1: every EXIT_* constant is the code of its class in the documented shared table" {
  local pair var class want
  for pair in OK:ok FAILED:failed USAGE:usage PREREQ:prerequisite INCOMPLETE:incomplete REFUSED:refused \
    BUILD:build DEPLOY:deploy INTERRUPTED:interrupted; do
    var="EXIT_${pair%%:*}" class="${pair#*:}"
    want="$(shared_code "$class")"
    [ -n "$want" ]
    _lib "printf '%s' \"\$$var\""
    [ "$status" -eq 0 ]
    [ "$output" = "$want" ]
  done
}

@test "CL2: the convention is usage 2 and prerequisite 3" {
  _lib 'printf "%s %s" "$EXIT_USAGE" "$EXIT_PREREQ"'
  [ "$output" = "2 3" ]
}

@test "CL3: die prints '<name>: <message>' on stderr only and exits with the code it was given" {
  _lib_split 'cli_name demo; die 3 "no Go module at /x (go-tool.sh missing)"'
  [ "$status" -eq 3 ]
  [ "$output" = "" ]
  [ "$stderr" = "demo: no Go module at /x (go-tool.sh missing)" ]
  _lib_split 'cli_name demo; die 10 "deploy refused"'
  [ "$status" -eq 10 ]
  [ "$stderr" = "demo: deploy refused" ]
}

@test "CL4: die with no cli_name prints the bare message; with an empty name too" {
  _lib_split 'die 2 "plain"'
  [ "$status" -eq 2 ]
  [ "$stderr" = "plain" ]
  _lib_split 'cli_name ""; die 2 "plain"'
  [ "$stderr" = "plain" ]
}

@test "CL5: die prints the message verbatim (a % or a backslash in it is not a format) and joins several words" {
  _lib_split 'cli_name demo; die 3 "100%s done\n" "and %d"'
  [ "$status" -eq 3 ]
  [ "$stderr" = 'demo: 100%s done\n and %d' ]
}

@test "CL6: a code that is not an integer is a caller bug: the message is printed and the exit is 1" {
  _lib_split 'cli_name demo; die abc "oops"'
  [ "$status" -eq 1 ]
  [ "$stderr" = "demo: oops" ]
  _lib_split 'cli_name demo; die "" "oops"'
  [ "$status" -eq 1 ]
  [ "$stderr" = "demo: oops" ]
}

@test "CL7: usage_exit prints its text on stderr and exits 2; with no text it prints nothing" {
  _lib_split 'usage_exit "usage: demo <arg>"'
  [ "$status" -eq 2 ]
  [ "$output" = "" ]
  [ "$stderr" = "usage: demo <arg>" ]
  _lib_split 'usage_exit'
  [ "$status" -eq 2 ]
  [ "$output" = "" ]
  [ "$stderr" = "" ]
}

@test "CL8: die and usage_exit work in a || list under set -eu, and the lib can be sourced twice" {
  _lib_split "set -eu; . '$LIB'; cli_name demo; false || die \"\$EXIT_PREREQ\" refused"
  [ "$status" -eq 3 ]
  [ "$stderr" = "demo: refused" ]
  _lib_split 'set -eu; [ "$#" -ge 1 ] || usage_exit "usage: demo <x>"'
  [ "$status" -eq 2 ]
  [ "$stderr" = "usage: demo <x>" ]
}

@test "CL9: sourcing the lib prints nothing and leaves the shell options and the environment alone" {
  run --separate-stderr /bin/bash -c 'before=$-; . "$1"; cli_name demo; [ "$before" = "$-" ] && ! env | grep -qE "^(EXIT_|CLI_NAME)"' _ "$LIB"
  [ "$status" -eq 0 ]
  [ "$output" = "" ]
  [ "$stderr" = "" ]
}

@test "CL10: a script whose lib is missing stops with exit 3 (the sourcing guard), not with a half-run" {
  local d="$BATS_TEST_TMPDIR/nolib"
  mkdir -p "$d/scripts"
  cp "$ROOT/scripts/land.sh" "$d/scripts/land.sh"
  run /bin/bash "$d/scripts/land.sh" origin main
  [ "$status" -eq 3 ]
}

@test "CL11: a converted script's usage and prerequisite errors keep their codes and text" {
  run "$ROOT/scripts/land.sh"
  [ "$status" -eq 2 ]
  [ "$output" = "usage: land.sh <remote> <branch> [--timeout <seconds>]" ]
  run "$ROOT/scripts/audit-signing-roots.sh" "$BATS_TEST_TMPDIR/missing"
  [ "$status" -eq 3 ]
  [ "$output" = "audit-signing-roots: not a directory: $BATS_TEST_TMPDIR/missing" ]
}

@test "CL12: a script that sources the lib names itself with cli_name and does not define its own die" {
  local f n=0
  for f in "$ROOT"/scripts/*.sh; do
    grep -q 'lib/cli.sh' "$f" || continue
    n=$((n + 1))
    grep -qE '^cli_name [A-Za-z0-9._-]+$' "$f" || { echo "no cli_name: $f"; return 1; }
    if grep -qE '^(die|usage_exit)\(\)' "$f"; then echo "redefines die: $f"; return 1; fi
  done
  [ "$n" -ge 1 ]
}
