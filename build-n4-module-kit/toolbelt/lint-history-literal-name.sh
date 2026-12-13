#!/usr/bin/env bash
# lint-history-literal-name.sh — WARNs a history extension whose historyName is a literal (Java, XML, bog or palette).
#
# A history extension whose historyName is a literal, set by module code, a palette, a bog or a template, resolves the same id for every copy.
# A copy arrives disabled; enabling a second extension whose literal resolves to an id that already exists throws `Duplicate history id: <id>`, the
# extension faults and records nothing, with no error at build time or at the copy. A template upgrade restores a literal as a literal. The guides said
# "keep historyName a script" and no lint checked it. [ev: issue #1302] [ev: corpus B1485 §1485.4] [ev: code BHistoryExt.java:122]
# [ev: code BHistoryExt.java:603-613] [ev: code BHistoryExt.java:721-723]
#
# Scans *.java, *.xml, *.bog and *.palette under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered. In Java (read as code: a
# comment, a Javadoc or a string never matches): `setHistoryName(BFormat.make("<text>"))` with <text> a literal holding no `%`. In the other files (by
# line, <!-- --> comments cut out): a `<p ...>` element with name="historyName" (or the bog's n="historyName") and a non-empty v="<text>" holding no `%`. A pattern
# (`%parent.name%`, `%parent.parent.name%_%parent.name%`), a non-literal argument and an empty value are clean. One row per call or element, at its line.
# Escape: a `history-name-ok: <reason>` comment line directly above the line (`//` in Java, `<!-- -->` in XML) waives the row; a marker with no reason, one
# that trails code and one further up do not. A fixture that checks the duplicate-id fault carries the same marker. Advisory: WARN, never FAIL.
# Limits: a pattern built at run time, a literal set through a variable and an element split over several lines are not read; a template (.ntpl) and a
# zipped bog are not opened; what a palette's consumer does with the extension is not checked. The id built from a name is lint-history-id-from-name.
#
# Implementation: rule package go/internal/lint/rules/historyliteralname on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-history-literal-name <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-history-literal-name.sh [--strict] <src-root>
#   Row:  WARN  lint-history-literal-name  <file>:<line>  literal-name: setHistoryName(BFormat.make("<text>")) sets the literal historyName "<text>"; a literal historyName makes every copy collide: ... (types/logic-authoring.md § History identity)
#   Row:  WARN  lint-history-literal-name  <file>:<line>  literal-name: <p name="historyName"> holds the literal "<text>"; a literal historyName makes every copy collide: ...
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with none of *.java, *.xml, *.bog, *.palette
# Mutation: HLN1 -- dropping the % test WARNs %parent.name% and the token patterns
# Mutation: HLN2 -- reading only Java passes a palette or a bog line with a literal historyName
# Mutation: HLN3 -- reading comments and strings as code WARNs a commented call and a quoted one
# Mutation: HLN4 -- accepting a marker with no reason, or one that is not directly above, silences the row
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-history-literal-name: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-history-literal-name "$@"
