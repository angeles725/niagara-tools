#!/usr/bin/env bash
# registry-merge.sh — git merge driver of go/internal/mcpn4/registry/registry.json (.gitattributes: merge=registry-json).
# A three-way merge by tool name: each tool entry keeps its text, theirs wins for a tool theirs changed from the base,
# ours otherwise, and tools new in theirs go after ours' own additions (two batches that each append a tool merge clean).
# It refuses (exit 1, ours untouched, git keeps the conflict) when a side changed `server` or `cli`, a tool was removed
# or added differently, or a document is not valid JSON.
# One-time setup per clone (scripts/install-hooks.sh does it too):
#   git config merge.registry-json.driver 'scripts/registry-merge.sh %O %A %B %P'
#   git config merge.registry-json.name 'mcp-n4 registry merge by tool name'
# git runs the driver at the work tree root, so the relative script path resolves.
# Usage:  registry-merge.sh BASE OURS THEIRS [PATH]     (git passes %O %A %B %P; the result replaces OURS)
# Exits:  0 merged · 1 refused (conflict) · 2 usage or an unreadable or unwritable file · 3 no Go toolchain or a failed build
#
# Implementation: go/internal/registrymerge, built on demand by go/go-tool.sh `go_tool_bin`.
set -u

here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'registry-merge: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" registry-merge)" || exit 3
exec "$BIN" "$@"
