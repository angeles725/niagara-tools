#!/usr/bin/env bash
# audit-signing-roots.sh — one-shot audit of client trees for gradle roots that sign with the development key (#1481).
#
# A root build.gradle.kts that applies com.tridium.niagara-signing with no niagaraSigning {} block signs a direct
# `gradlew jar` with the per-machine development key, and the station refuses the jars. A module that predates
# templates/signing-root.gradle.kts needs the block appended once; this lists the roots that still lack it.
#
# Usage:  scripts/audit-signing-roots.sh <client-dir>...
# For every module under each <client-dir> (a directory holding a BUILD-STATE.md; dot directories, node_modules and
# build are not entered) it runs the full lint-structure in process and keeps the L15 rows, one per gradle root.
# Output: `NO-SIGNING-BLOCK  <root build.gradle.kts>  (expected_signer: <alias|not recorded>)`, then a summary line.
# Reads source and BUILD-STATE.md, never writes to the client tree. go/go-tool.sh builds the Go command
# (go/internal/signingaudit) on demand; a missing toolchain when a build is needed or a build failure is exit 3.
# Exit: 0 every audited root has the block · 1 at least one does not · 2 usage · 3 a directory is missing, holds no
#       module, or the lint could not run (never a clean pass over nothing).
set -u

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck disable=SC1091  # sibling lib, resolved at runtime via here
. "$here/lib/cli.sh" || exit 3
cli_name audit-signing-roots

[ "$#" -ge 1 ] || usage_exit 'usage: audit-signing-roots.sh <client-dir>...'
lint="$here/../build-n4-module-kit/toolbelt/lint-structure.sh"
[ -f "$lint" ] || die "$EXIT_PREREQ" "lint-structure.sh not found at $lint"

GO_DIR="$(cd "$here/.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || die "$EXIT_PREREQ" "no Go module at $GO_DIR (go-tool.sh missing)"
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" audit-signing-roots)" || exit "$EXIT_PREREQ"
exec "$BIN" "$@"
