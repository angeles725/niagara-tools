#!/usr/bin/env bash
# api-inventory.sh — the Niagara API surface of a module, for an upgrade review: what it imports, which private com.tridium API it uses, what is deprecated, where it reflects.
#
# An upgrade review started from zero: a review of two modules took four hand-written scripts and a day to learn which com.tridium classes they use, whether the
# README records them, and what is deprecated now and next (68 distinct imports, 1 com.tridium import and 1 inline use, 0 deprecated in one; 78, 5 plus 1, 0 in the other).
# This reads the module's *.java (srcTest/ and a part's own test/ and build/ not entered) as code, never a comment or a string, and prints, in this order:
#   INFO      api-package     <package>  <n> imports       the imports ranked by package (distinct imported names, then the package name)
#   ADVISORY  api-tridium     <file>:<line>  <name> is private API; the module README records it | does not record it
#                             every com.tridium import and fully qualified use; "recorded" is the module root's README.md (or README) naming the class or its package
#                             (com.tridium.<x> at least; "com.tridium" alone records nothing). [ev: issue #1266]
#   ADVISORY  api-deprecated  <file>:<line>  <member> is deprecated in Niagara <v>: <replacement> | in the next version, Niagara <w> (the build targets <v>)
#                             lint-deprecated-api's rows for --version, and with --next the entries that version adds (the data of #1255); with no --version one INFO row
#                             says it was not checked.
#   ADVISORY  api-reflection  <file>:<line>  Class.forName( | .loadClass( | .getDeclaredMethod(s) | .getDeclaredField(s) | .getDeclaredConstructor(s) | .setAccessible( |
#                             .getMethod( .getField( .getConstructor( with an argument
#   ADVISORY  api-no-page-in-next  with --next-pages: each explicit javax.baja import or static owner absent from the next release's public class index
#   INFO      api-no-page-in-next  number of imports checked, or not checked when --next has no local index
#   SUMMARY   api-inventory   imports=N packages=N tridium=N (not in README: N) deprecated=N [next=N] reflection=N   the line report-module relays (ADVISORY) with --target-version
#   INFO      api-state       with --state-line: `api_inventory: <the summary>`, the optional DECLARED field of the module's BUILD-STATE envelope (BUILD-STATE.src.md
#                             § How to read); this command only prints it. Paste it or pass the quoted summary to kit-state.sh set-field. [ev: issue #1266]
# Every row is INFO, ADVISORY or SUMMARY: it reads, it fixes nothing, and the verdict of a run never depends on it.
#
# Implementation: rule package go/internal/lint/rules/apiinventory on the shared engine go/internal/lint (go/README.md); the deprecated rows are lint-deprecated-api's own.
# This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when it is missing or older than a Go source, then this script execs
# `n4lint api-inventory --data <kit>/data/deprecated-api <args>`. Needs `go` on PATH to build (exit 3 otherwise). Read-only, no network.
#
# Usage:  api-inventory.sh [--version <v>] [--next <w>] [--next-pages <file>] [--data <dir>] [--state-line] <module-root>
#         <v> a registered version (4.14.0.162) or its major.minor (4.14), the module's `niagara_target`; --next needs --version.
#         --next-pages needs --next and its local bajadoc/allclasses-noframe.html (up to 4 MiB). The names must match <dir>/<resolved-version>.pages.sha256.
#         Package wildcards are not expanded. No index entry does not mean a class was removed. See types/module-wiring.md § Deprecated API.
# Exit:   0 printed · 3 usage or environment: no root, invalid options, an unverifiable catalog, a version with no deprecated list, an unreadable source file, or a root
#         with no *.java under a part's src/ (`ERROR  api-inventory  <root>  no *.java under a part's src/ (wrong path: pass the module root)`: a wrong path is no empty inventory)
# Mutation: AI1 -- reading comments and strings as code gives a row for Class.forName( inside a string and an import in a comment
# Mutation: AI2 -- recording a com.tridium use when the README names only com.tridium marks every use as recorded
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'api-inventory: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" api-inventory --data "$here/../data/deprecated-api" "$@"
