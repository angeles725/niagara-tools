#!/usr/bin/env bash
# lint-dynamic-slot-store.sh — WARNs dynamic slots used as a data store: an add( whose name comes from data, and a saved slot added per event.
#
# A module that adds one dynamic slot per reading, per session or per device name turns the component tree into a database. Each slot that is not
# transient is saved and reloaded for ever, nothing prunes the old ones, and a name built from field text breaks the slot-name rules and throws
# IllegalNameException. The guides give the pieces (escape the name with SlotPath.escape, migrate orphans in started()); no lint pointed at an add(
# that takes its name from data. [ev: issue #1254] [ev: code BComponent.java:908] [ev: code SlotPath.java:249] [ev: doc module-best-practices §7 rule F16]
# [ev: corpus B1137] [ev: corpus B1138] [ev: corpus B1110] [ev: doc SlotPath.txt:10-17] BComponent differs between 4.14.0.162 and 4.15.6.20 only by
# generated annotations (module-best-practices §7.6).
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java is read as code: a call in a
# comment, a Javadoc or a string never matches. An add is a call of `add` with two, three or five arguments (name, value[, flags[, facets, context]])
# with no receiver, on `this`, or on a component: a name the file declares with a BXxx or Component type, or assigns from a cast to one, `new BXxx(`
# or get( / getParent( (a collection's add, a map's put and an undeclared receiver are NOT rows). An add whose first argument is an int (a number, a
# name declared int, long, short or byte, arithmetic of those: AgentList add(index, x)) is a collection's add too.
#   unescaped-name   The first argument is not a string literal, is not `null` (the station picks a unique name) or a constant (an upper case name or chain: WS, AutoSetup.SERVLET_NAME) and holds no SlotPath.escape( call.
#                    Not a row either, the name is legal whatever the data: getTypeName(), or a literal that starts with a letter (or a constant)
#                    followed by int indexes ("value" + (i + 1)) or a last "?" (CONST + "?", the station picks a free name).
#   add-in-callback  The first argument is not a string literal or null, no argument names TRANSIENT, the add is in changed/added/removed with a
#                    Property parameter, a do<Action> handler, a poll or message callback (doPing, ping, poll, readOk, onMessage, ...) or a same-class
#                    method one of them calls (to any depth), and the class has no remove( call. Both rows on one call when the name is not escaped.
# Escape: a `// slot-store-ok: <reason>` comment line directly above the line of the add silences both rows; a marker with no reason, one further up, one
# that trails code and a block comment do not. Advisory: WARN, never FAIL.
# Limits (one class, no data flow): a name escaped by a helper, a remove( in another class and a slot added through a variable of unknown type are not
# seen. Pruning orphans on a station, frozen slots and the BQL concatenation lint are out of scope.
#
# Implementation: rule package go/internal/lint/rules/dynamicslotstore on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-dynamic-slot-store <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-dynamic-slot-store.sh [--strict] <src-root>
#   Row:  WARN  lint-dynamic-slot-store  <file>:<line>  unescaped-name: add(<name>, ...) takes a slot name that is not a string literal and not wrapped in SlotPath.escape(...): ... (types/logic-authoring.md § Dynamic slot names)
#   Row:  WARN  lint-dynamic-slot-store  <file>:<line>  add-in-callback: add(<name>, ...) in <Class>.<method>(), <callback>, adds a saved slot per event with no Flags.TRANSIENT and no remove( in the class: ...
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: DSS1 -- dropping the callback walk (same-class helpers included) leaves the adds in changed() and in a message helper clean
# Mutation: DSS2 -- not looking for SlotPath.escape(, TRANSIENT, remove( or a collection receiver WARNs the clean fixture
# Mutation: DSS3 -- reading every method as a callback WARNs an escaped add in a method that no callback calls
# Mutation: DSS4 -- accepting a marker with no reason, or one that is not directly above, silences the add
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-dynamic-slot-store: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-dynamic-slot-store "$@"
