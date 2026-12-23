#!/usr/bin/env bash
# lint-platform-call.sh — WARNs a host call or a daemon session that no permission check guards, and a daemon connect in a callback.
#
# Code that restarts or reboots the station, or opens a platform session, from a request or an action has the host in its
# hands. BSystemPlatformService.reboot() and restartStation() invoke with a null Context, so no user's permission is tested
# (a null Context has no user to check, corpus B1129 §2), and CONFIRM_REQUIRED on restartStation is a client prompt, not a
# gate. PlatformDaemon.make( acts as the platform user whose credentials the module holds, and that user reaches the whole
# host (18 commands; the JACE-9000 guide says its platform users "all have full equal privileges"). It also connects before
# it returns and waits up to niagara.daemonsession.timeout for each message (60000 ms unless the property or debug says
# otherwise), on the one engine thread that serves every timer of the station.
# [ev: issue #1554] [ev: corpus B1129 §2] [ev: corpus B1454 §1454.3] [ev: corpus B626 §626.4] [ev: corpus B660 §660.2]
# [ev: corpus B1470 §1470.4]
# [ev: code BSystemPlatformService.java:781-799] [ev: code PlatformDaemon.java:9-19] [ev: code NiagaraPlatformDaemon.java:44]
# [ev: code BDaemonSession.java:2851-2853] [CERT-doc] niagara-help/versions/4.15.6.20/guides-clean/J9Startup/Commissioning-30E1CE0B.txt:39
#
# Scans *.java under <src-root>, dot-dirs, srcTest/, a part's own test/ and build/ and every -wb part (Workbench is the daemon's
# own client) not entered. Java is read as code: a call in a comment or a string is not one. Rows: a call of restartStation,
# reboot, doRestartStation, doReboot, rebootAsync, rebootSync, stopAllStations or restartNiagaraEnvironment on a receiver,
# in a file that names a platform type (BSystemPlatformService, BPlatformService, BPlatformServiceContainer, PlatformDaemon,
# LocalPlatform, or an import of javax.baja.platform), and every PlatformDaemon.make(, in a method that has a caller (a
# servlet method, one that takes a WebOp or an HTTP request, @NiagaraRpc, or a do<Action> that takes a Context) with no
# permission check before it (checkInvoke, checkWrite, getPermissionsFor, canInvoke, hasOperatorInvoke, hasAdminInvoke, or
# check( / has( naming an invoke or write permission, as lint-post-permission reads them); and every PlatformDaemon.make( in
# changed(), started(), stopped(), atSteadyState() or onExecute(), outside a lambda or anonymous class (the hand-off to a
# worker). A method with no caller (a timer, a lifecycle callback, a helper) is not judged for permission on its own.
# A PRIVATE method of the same class that one of these methods or callbacks calls is judged from it, one level (issue
# #1800): the row names both, and a check before the call protects the helper as one inside it does. Escape:
# `// platform-call-ok: <reason>` on the comment line directly above, or at the end of the line; a marker with no reason, or
# one further up, does not. Advisory: WARN, never a verdict.
# Limits: one file, no data flow; a call two levels away, through a non-private helper or one of another class, a static import,
# or a reflective invoke is not read; a check in a helper the handler calls covers the private helpers called after it, not a
# host call written in the handler itself (the marker says so).
#
# Implementation: rule package go/internal/lint/rules/platformcall on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-platform-call <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-platform-call.sh [--strict] <src-root>
#   Row:  WARN  lint-platform-call  <file>:<line>  restartStation() in doX() acts on the host with no permission check before it ... (types/platform.md § 6)
#         WARN  lint-platform-call  <file>:<line>  PlatformDaemon.make() in doX() opens a platform session with no permission check ... (types/platform.md § 6)
#         WARN  lint-platform-call  <file>:<line>  PlatformDaemon.make() in started() connects to the platform daemon on the thread ... (types/platform.md § 6)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: PC1 -- judging a file that names no platform type WARNs a device's own reboot()
# Mutation: PC2 -- not reading the check before the call WARNs a guarded handler
# Mutation: PC3 -- judging a method with no caller WARNs a timer or a lifecycle callback that restarts the station
# Mutation: PC4 -- reading a lambda or anonymous class in a callback WARNs the hand-off to a worker
# Mutation: PC5 -- accepting a marker with no reason silences the row
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-platform-call: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-platform-call "$@"
