#!/usr/bin/env bash
# run-tests-wsl.sh — client template: run the Baja-free JUnit tests of one module part in WSL through the kit's
# run-pure-test.sh, with the CALLER's scratch dir (#1493).
# Copy it to the client repository (for example scripts/run-tests-wsl.sh) and keep it there.
#
# Usage:  SCRATCH_DIR=<dir> run-tests-wsl.sh <module-rt-dir> [<pkg.TestClass>]
#   <pkg.TestClass>  one class; without it every *Test.java under srcTest/ runs (run-pure-test.sh --all).
#   SCRATCH_DIR      an existing directory the run makes its own subdirectory (run-tests.XXXXXX) in, hands to
#                    run-pure-test.sh --scratch and removes at the end, and only that subdirectory. Default $TMPDIR.
#                    Never a literal /tmp: a WSL restart wipes it. With SCRATCH_DIR unset and TMPDIR unset or
#                    /tmp the template fails (exit 3) instead of using it.
# Kit toolbelt: $N4_KIT_TOOLBELT, else `git config n4kit.toolbelt` (the installer, scripts/install-client-hooks.sh,
# records it per clone).
# Exit: run-pure-test.sh's own (0 passed · 1 a test FAILED · 3 environment) · 2 usage · 3 no scratch dir, no toolbelt.
set -u

fail() { printf 'run-tests-wsl: %s\n' "$1" >&2; exit "${2:-3}"; }

[ "$#" -ge 1 ] && [ "$#" -le 2 ] || fail "usage: SCRATCH_DIR=<dir> run-tests-wsl.sh <module-rt-dir> [<pkg.TestClass>]" 2

scratch="${SCRATCH_DIR:-}"
if [ -z "$scratch" ]; then
  case "${TMPDIR:-}" in
    "" | /tmp | /tmp/) fail "no scratch dir: set SCRATCH_DIR to a directory that outlives a WSL restart (TMPDIR is '${TMPDIR:-unset}', which means /tmp)" ;;
  esac
  scratch="$TMPDIR"
fi
[ -d "$scratch" ] || fail "scratch dir not found: $scratch"

toolbelt="${N4_KIT_TOOLBELT:-$(git config --get n4kit.toolbelt 2>/dev/null || true)}"
runner="$toolbelt/run-pure-test.sh"
if [ -z "$toolbelt" ] || [ ! -f "$runner" ]; then
  fail "run-pure-test.sh not found (toolbelt '${toolbelt:-unset}'): set N4_KIT_TOOLBELT or run the kit's scripts/install-client-hooks.sh"
fi

mine=$(mktemp -d "$scratch/run-tests.XXXXXX") || fail "cannot make a directory in $scratch"
trap 'rm -rf "$mine"' EXIT

if [ "$#" -eq 2 ]; then
  bash "$runner" --scratch "$mine" "$1" "$2"
else
  bash "$runner" --scratch "$mine" --all "$1"
fi
