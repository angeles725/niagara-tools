#!/usr/bin/env bash
# lint-shell-subst-errexit.sh — WARNs a shell script under errexit that takes a value through $(...) or backticks from a pipeline or a script function without shopt -s inherit_errexit.
#
# Under `set -e` bash still clears errexit inside a command substitution unless `shopt -s inherit_errexit` is set
# (bash 4.4 or later). A helper called as `n=$(count_something ...)` that runs a tool such as `javap` then goes on
# after the tool fails and prints `0`: the caller sees a clean count (a platform probe printed `checkWrite=0
# checkInvoke=0`, exit 0, for a class whose javap had failed; with the option and the same stub it aborts).
# Row: SE1, one per script, at the first substitution whose own commands hold a pipeline (a single `|` or `|&`, not `||`) or
# a call of a function the script defines, the others counted in the row. A script is judged when it has `set -e`
# (alone, in a bundle such as -euo, as `-o errexit`, or as a shebang option) and no `shopt -s inherit_errexit`; a
# script without set -e, a `$(date +%F)` with neither a pipeline nor a script function, `$((..))`, `||` and `&&` lists
# are clean. A BASH_VERSINFO guard alone does not clear the row: it does not change what the substitution does
# (types/structure.md § Shell scripts: errexit inside $(...) is the fix: guard the version, set the option).
# Read by go/internal/shsrc (comments, heredoc bodies and quoted text are not code); a construct left open is exit 3.
# Advisory: existing scripts are fixed one at a time as it finds them. [ev: issue #1330]
#
# Implementation: rule package go/internal/lint/rules/shellsubsterrexit on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-shell-subst-errexit <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-shell-subst-errexit.sh [--strict] <scripts-dir>...
#   Row:  WARN  lint-shell-subst-errexit  <file>:<line>  SE1 a command substitution runs a pipeline or a script function with errexit off ...
#   Exit: 0 clean or WARN-only · 1 any WARN under --strict · 3 usage/env, a root with no *.sh (testdata/ and fixtures/ pruned)
# Mutation: SE1 -- not reading a call of a script function as the hazard passes the false-zero script
# Mutation: SE2 -- not reading a pipeline as the hazard passes a tool piped into a counter
# Mutation: SE3 -- ignoring the shopt line WARNs the fixed form
# Mutation: SE4 -- treating a script with no set -e as in scope WARNs plain.sh
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-shell-subst-errexit: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-shell-subst-errexit "$@"
