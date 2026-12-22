#!/usr/bin/env bash
# lint-no-audit-visible.sh — FAILs a slot flagged NO_AUDIT that is not hidden: an action an operator can give, or a property a user can write.
#
# A slot flagged NO_AUDIT (0x800) is skipped for audit on every write and every invocation, whoever makes it
# (ComplexSlotMap.java:1659, ComponentSlotMap.java:1365, Flags.java:107-110). The flag belongs on a hidden internal
# callback (a timer tick); a visible action that carries it is a command that no audit record names, and a property that
# carries it is a value nobody can show was changed.
# FAIL rows, on the line of the annotation or of the newAction( / newProperty( call: an action with Flags.NO_AUDIT and
# without Flags.HIDDEN, and a property with Flags.NO_AUDIT (hidden or not) and without Flags.READONLY (the station
# writes a READONLY property itself, with no user, which is never audited). A hidden timer callback with
# `HIDDEN | ASYNC | NO_AUDIT` passes. A `// lint-no-audit-visible: waived <reason>` comment on the slot's line or on the
# comment-only line directly above turns the row into a WARN that prints the reason; a marker with no reason waives
# nothing. Only named flags are read (Flags.NO_AUDIT, a static import), not numeric flag values and not setFlags calls,
# as the sibling lints read them. Source is read as the sibling lints read it (go/internal/javasrc).
# [ev: issue #1208] [ev: corpus B1471 §1471.3.4 item 3] [ev: corpus B1477 §1477.6]
#
# Implementation: rule package go/internal/lint/rules/noauditvisible on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-no-audit-visible <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-no-audit-visible.sh [--strict] <src-root>...
#   Row:  FAIL  lint-no-audit-visible  <file>:<line>  NO_AUDIT on the visible action "x": no invocation of it by a person is audited ...
#   Exit: 0  clean or WARN-only (a waived row) · 1  any FAIL, or any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: NAV1 -- judging a HIDDEN action FAILs the hidden timer callback the flag is for
# Mutation: NAV2 -- skipping a property with the flag leaves a property no write of which is audited
# Mutation: NAV3 -- accepting a waiver with no reason, or one further up, silences a row it must not
# Mutation: NAV4 -- reading a numeric flags value or comment text flags a slot the lint does not read
# VCS-free by design.
set -u
# -h/--help prints this header (the comment lines above), never a code line.
case "${1:-}" in -h | --help) sed -n '2,/^set -u$/ { /^#/ s/^# \{0,1\}//p }' "${BASH_SOURCE[0]}"; exit 0 ;; esac
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-no-audit-visible: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-no-audit-visible "$@"
