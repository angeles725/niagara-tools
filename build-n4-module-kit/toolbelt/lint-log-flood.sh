#!/usr/bin/env bash
# lint-log-flood.sh — WARNs a log call at INFO or above that runs on every call of a hot callback, with no state-change guard.
#
# The station keeps INFO and above in its log history by default (BLogHistoryService.java:78) and a controller writes that
# history to flash; one repeated message was 214 of 456 system-log lines in the field. A hot callback is changed(), the
# do<Name> of an action that a Clock.schedule* call in the same class names (a periodic tick), and a per-message handler
# (onMessage, handleMessage, messageReceived, onReceive, processMessage). A log call is <logger>.info|warning|severe( or
# <logger>.log(Level.INFO|WARNING|SEVERE, ... on a name that holds "log" or on getLogger(). The call does not WARN
# under a guard that compares against a remembered state (`if (state != lastState) { LOG.info(...) }`, or an
# `if (state == lastState) return;` before it); FINE and below do not WARN; started(), stopped() and an action an
# operator invokes run once and are not read. Doctrine: log a state change, not every call (types/observability.md § 1).
# WARN only, never FAIL. Source is read as the sibling lints read it (go/internal/javasrc, comments stripped, literals one
# token); the scan stays inside the class. [ev: issue #1205] [ev: corpus B1474 §1474.7 K4] [ev: corpus B1295 §1295.1]
#
# Implementation: rule package go/internal/lint/rules/logflood on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-log-flood <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-log-flood.sh [--strict] <src-root>...
#   Row:  WARN  lint-log-flood  <file>:<line>  changed() logs at INFO or above on every call (LOG.info) with no state-change guard ...
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: LF1 -- treating every log call as a flood WARNs a call under a state-change guard
# Mutation: LF2 -- reading started() or a FINE call as hot WARNs a call that runs once or is below the kept level
# Mutation: LF3 -- reading comment or string text flags a quoted log call
# VCS-free by design.
set -u
# -h/--help prints this header (the comment lines above), never a code line.
case "${1:-}" in -h | --help) sed -n '2,/^set -u$/ { /^#/ s/^# \{0,1\}//p }' "${BASH_SOURCE[0]}"; exit 0 ;; esac
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-log-flood: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-log-flood "$@"
