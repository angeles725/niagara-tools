#!/usr/bin/env bash
# n4kit.sh — the kit's ONE entry command: n4kit <verb> [args...], a thin dispatcher over the existing tools.
#
#   new      toolbelt/scaffold-module.sh        scaffold a module skeleton
#   build    toolbelt/build.sh                  build a module (preflight, gradle, verify gate, report)
#   deploy   scripts/ng-deploy.sh               build, back up and copy a module to a station
#   lint     toolbelt/report-module.sh          the aggregated conformance report of a module
#   state    toolbelt/kit-state.sh              the kit's generated state
#   doctor   scripts/doctor.sh                  check the developer environment (exit 69 if neither path exists, #1552)
#   verify   toolbelt/verify-live.sh            read-only live check of a deployed module (exit 3 if it is missing)
# Arguments pass through unchanged and the tool's exit code is kept; --shared-exit maps it to the shared table.
# The tools keep working on their own. `n4kit help [verb]`, `n4kit exit-codes [--markdown]` (the one exit-code table,
# EXIT-CODES.md is generated from it) and `n4kit completion bash` (source <(n4kit.sh completion bash)).
#
# Implementation: go/internal/n4kit (command go/cmd/n4kit), built on demand by go/go-tool.sh `go_tool_bin`
# (as kit-state.sh). Needs `go` on PATH.
# Usage:  n4kit.sh [--shared-exit] <verb> [args...] | help [verb] | exit-codes [--markdown] | completion bash
# Exits:  the tool's own code · 2 usage or unknown verb · 3 usage/env (no Go toolchain, a failed build, a tool missing)
#         · 69 doctor missing from both scripts/ and toolbelt/
# VCS-free by design (kit-links L2).
set -u

# readlink -f: resolve a symlinked copy of this file to the real kit, so ../../go exists.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'n4kit: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4kit)" || exit 3
N4KIT_ROOT="${N4KIT_ROOT:-$(cd "$here/.." && pwd)}" exec "$BIN" "$@"
