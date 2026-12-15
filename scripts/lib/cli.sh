#!/usr/bin/env bash
# shellcheck shell=bash
# lib/cli.sh — the one `die` / usage / exit-code definition of the scripts/ helpers (#1551). Sourced only (never
# invoked directly), before the first error a script can print: `. "$here/lib/cli.sh" || exit 3`.
#
# The constants are the SHARED classes of the kit's exit-code table (go/internal/n4kit/exitcodes.go, generated as
# build-n4-module-kit/EXIT-CODES.md by `n4kit exit-codes --markdown`): a script that follows the convention exits
# EXIT_USAGE (2) for a wrong argument and EXIT_PREREQ (3) for a missing prerequisite (a tool, a path, an input).
# tests/cli-lib.bats pins each value to that table, so the two cannot drift.
#
# A script keeps the codes it already documents: this lib names them, it renumbers nothing. A script whose usage
# error is 3 (pr-size.sh, pr-size-base.sh, issue-area.sh) or whose own codes are tool-specific (land.sh 124,
# gocache-trim.sh 4) does not use it until the exit code is decided as a contract change.
#
# cli_name <name> sets the prefix of die's message (`cli_name land`); it is a shell variable, never exported, so the
# environment of a Go command the script execs is unchanged. Without it die prints the bare message. The prefix is
# the script's own wording (`ng-deploy.sh`, not `ng-deploy`).
# VCS-free by design.

# shellcheck disable=SC2034  # the constants are read by the scripts that source this file
EXIT_OK=0 EXIT_FAILED=1 EXIT_USAGE=2 EXIT_PREREQ=3 EXIT_INCOMPLETE=4 EXIT_REFUSED=5 EXIT_BUILD=6 EXIT_DEPLOY=7
# shellcheck disable=SC2034
EXIT_INTERRUPTED=130

# cli_name <name> — the prefix die puts before its message ("<name>: <message>").
cli_name() { CLI_NAME="${1-}"; }

# die <code> <message...> — print "<name>: <message>" to stderr and exit <code>. A <code> that is not a
# non-negative integer is a caller bug: the message is still printed and the exit is EXIT_FAILED.
die() {
  local code="${1-}"
  [ "$#" -eq 0 ] || shift
  case "$code" in '' | *[!0-9]*) code="$EXIT_FAILED" ;; esac
  if [ -n "${CLI_NAME-}" ]; then printf '%s: %s\n' "$CLI_NAME" "$*" >&2; else printf '%s\n' "$*" >&2; fi
  exit "$code"
}

# usage_exit [<text>...] — print <text> (when given) to stderr and exit EXIT_USAGE. A script that prints its usage
# some other way (a sed over its own header) prints it first and calls usage_exit with no text.
usage_exit() {
  [ "$#" -eq 0 ] || printf '%s\n' "$*" >&2
  exit "$EXIT_USAGE"
}
