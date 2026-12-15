#!/usr/bin/env bash
# gen-launchers.sh — generates the body of the toolbelt launchers listed in toolbelt/launchers.tsv (issue #1551).
#
# Most launchers repeat one stanza (`set -u` to `exec "$BIN"`) that differs only in the tool name. The table names each
# one; this script rewrites from the first non-comment line to the end of the file and keeps the `#` header as it is,
# because the lint index and the docs read the header. A launcher that is not in the table is never touched.
# `--check` writes nothing and names each listed launcher whose body differs from the table.
#
# Usage: gen-launchers.sh [--check] [<kit-root>]     (default kit root: this script's ../)
# Exits: 0 launchers rewritten / all match under --check · 1 --check found a launcher that differs from the table
#        (nothing written) · 2 usage (an unknown option, a second root) · 3 environment: no or a malformed
#        toolbelt/launchers.tsv, an unreadable launcher, no Go toolchain or a failed build (nothing written)
# VCS-free by design (kit-links L2). Deterministic: no timestamps.
set -u

# readlink -f: resolve a symlinked copy of this file to the real kit, so ../../go exists.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'gen-launchers: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" launchergen)" || exit 3
LAUNCHERGEN_DEFAULT_ROOT="$(cd "$here/.." && pwd)" exec "$BIN" "$@"
