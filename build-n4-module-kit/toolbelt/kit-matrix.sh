#!/usr/bin/env bash
# kit-matrix.sh — writes the coverage and version tables, matrices/*.md, from matrices/*.json, and lists the CVE rows that apply to one Niagara version (issue #1772).
#
# module-types.json: what each module type has (scaffold, templates, guides, lints, tests), what proves it and its known
# gap. niagara-versions.json: the supported lines, what changes between them, and the CVEs with their first fixed release.
#
# Usage: kit-matrix.sh [--check] [<kit-root>]     (default kit root: this script's ../)
#        kit-matrix.sh cve <version> [<kit-root>]   e.g. cve 4.14.0.162
# Exits: 0 written, fresh, or a CVE row applies · 1 a stale table, invalid data, or no CVE row matched (not proof that
#        the version is safe) · 2 usage · 3 environment, no Go toolchain or a failed build
# VCS-free by design (kit-links L2). Deterministic: no timestamps.
set -u

# readlink -f: resolve a symlinked copy of this file to the real kit, so ../../go exists.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'kit-matrix: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" kit-matrix)" || exit 3
KIT_MATRIX_DEFAULT_ROOT="$(cd "$here/.." && pwd)" exec "$BIN" "$@"
