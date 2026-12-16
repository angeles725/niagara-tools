#!/usr/bin/env bash
# kit-state.sh — the ONE reader command for the kit's generated state.
#
# BUILD-STATE.md (the build-session ledger: every module envelope + the kit block), retros/INDEX.md (the
# retro promotion registry) and toolbelt/INDEX.md (the lint index) are GENERATED and NOT committed
# (.gitignore): two PRs that each add a ledger.d/ fragment, a retro or a lint used to conflict on them.
# Their only sources are committed:
#   BUILD-STATE.src.md   every hand-kept field (module envelopes, kit fields); the kit envelope's
#                        last_change / open_issues items / session log stay empty there
#   ledger.d/*.md        one fragment per change (contract: toolbelt/gen-build-state.sh)
#   retros/*.md          one retro each; the INDEX row comes from its header (toolbelt/gen-retro-index.sh)
#   toolbelt/lint-*.sh   one lint each; the lint index row comes from its header (toolbelt/gen-lint-index.sh)
# Read the state with this command, never from a possibly stale local file. `--write` materializes
# every file in the kit (scripts/install-skill.sh and the .githooks post-merge/post-checkout/
# post-rewrite hooks run it) and prints each path written. [ev: retro ledger-generated-not-committed]
#
# Implementation: go/internal/kitstate over the go/internal/buildstate, go/internal/retroindex and
# go/internal/lintindex generators, built on demand by go/go-tool.sh `go_tool_bin` (as gen-build-state.sh). Needs `go` on PATH.
#
# Usage:  kit-state.sh build-state|retro-index|lint-index [<kit-root>]            print to stdout
#         kit-state.sh --write [build-state|retro-index|lint-index] [<kit-root>]  write (default: all)
#         (default kit root: this script's ../)
#         kit-state.sh set-field [--apply] <module-root> niagara_target|plugin_version|api_inventory <value>
#         Preview by default. Use --apply before the root to update one module field silently, never a generated file.
#         Versions: 2–4 dotted numbers. Supply unknown for any field to record no value.
#         For api_inventory, quote the summary after 'api_inventory:' from api-inventory.sh --state-line.
#         A handwritten inventory note cannot be previewed or replaced here. It does not block other fields.
#         Resolve module directory links before ..; reject a symlinked BUILD-STATE.md.
#         Use a trusted checkout without concurrent editors. --apply uses BUILD-STATE.md.lock while replacing the file;
#         a busy or stale lock returns 3 even for the current value. Check for an active writer before removing a lock.
#         If cleanup fails, exit 3 reports whether the value was saved. Do not use with hard-linked ledgers.
#         A returned output error exits 3. A closed pipe can terminate the process via SIGPIPE on Unix.
#         Do not combine with --write. Use ./set-field for a kit root literally named set-field.
# Exits:  0 ok · 1 a ledger fragment, BUILD-STATE.src.md, retro- or lint-header violation (nothing written)
#         · 2 usage (no or an unknown view, an unknown option, no root) · 3 environment, including no Go toolchain or a failed build
# VCS-free by design (kit-links L2).
set -u

# readlink -f: resolve a symlinked copy of this file to the real kit, so ../../go exists.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'kit-state: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" kit-state)" || exit 3
KIT_STATE_DEFAULT_ROOT="$(cd "$here/.." && pwd)" exec "$BIN" "$@"
