#!/usr/bin/env bash
# lint-history-id-from-name.sh — WARNs a BHistoryId built from a component's name.
#
# The history id is the contract between stations: an import descriptor uses the one stored id both to ask the JACE and to name the local copy, and an
# export keys on it. A module that builds a BHistoryId from a component's name at the moment it needs it gets an id that changes when the component is
# renamed, with nothing on the module side that knows. The kit's own cloud-connector example builds BHistoryId.make("/" + stationName + "/" + historyName)
# from names. [ev: issue #1302] [ev: corpus B1485 §1485.4] [ev: corpus B1485 §1485.6] [ev: code BHistoryExt.java:685-692]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java is read as code: a call in a
# comment, a Javadoc or a string never matches. A row is a `BHistoryId.make(` call whose arguments hold a concatenation (a `+`, String.format( or .concat() and
# a name: getName(), getDisplayName(), getSlotPath*(), or an identifier ending in name or Name, slotPath or path. No row when the file declares a BHistoryId
# property that stores the id: a `newProperty(` with BHistoryId among its arguments, an annotation with type = "BHistoryId", or a `BHistoryId get...(` getter.
# One row per call, at its line.
# Escape: a `// history-id-name-ok: <reason>` comment line directly above the line (an id derived from a name by design); a marker with no reason, one that
# trails code and one further up do not. Advisory: WARN, never FAIL.
# Limits (one class, heuristic, no data flow): a name that reaches the call through a helper, and a store of the id in another class, are not seen.
# The literal historyName of an extension is lint-history-literal-name.
#
# Implementation: rule package go/internal/lint/rules/historyidfromname on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-history-id-from-name <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-history-id-from-name.sh [--strict] <src-root>
#   Row:  WARN  lint-history-id-from-name  <file>:<line>  id-from-name: BHistoryId.make(<args>) builds the history id from a name; an id built from a name changes with the name, ... (types/logic-authoring.md § History identity)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: HIN1 -- warning on every BHistoryId.make( WARNs a fixed id and a counter
# Mutation: HIN2 -- not reading a BHistoryId property in the class WARNs the classes that store the id
# Mutation: HIN3 -- accepting a marker with no reason, or one that is not directly above, silences the row
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-history-id-from-name: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-history-id-from-name "$@"
