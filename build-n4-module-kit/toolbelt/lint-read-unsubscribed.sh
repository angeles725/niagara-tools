#!/usr/bin/env bash
# lint-read-unsubscribed.sh — WARNs a readUnsubscribed callback that polls or sends and never unregisters.
#
# BProxyExt calls readUnsubscribed when a point leaves the subscribed state. The contract is that the driver "should unregister for changes or cease
# polling" (never read the point once more): a body that sends a poll request there keeps the load on the device for a point nobody reads. The kit once
# taught the opposite, a readUnsubscribed that sent buildPollRequest(). The scheduler path is the right one: register in readSubscribed, unregister in
# readUnsubscribed. [ev: issue #1558] [ev: corpus B1306 §1306.1] [ev: code BProxyExt.java:889-897]
# [CERT-doc] niagara-help/versions/4.15.6.20/devguide-clean/driverPoint.txt:40
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java is read as code. The body of each
# method named readUnsubscribed, plus the methods of its class it calls by bare name, is read. A poll or send is a call named poll, doPoll, pollNow, pollOnce,
# buildPollRequest, postPoll, send, sendRequest, sendMessage or sendAsync; an unregister is a call whose name starts with unsubscribe, unregister, deregister,
# remove or cancel. One row per method with a poll or send and no unregister, at the first poll or send of its own body (a helper's: at the method name).
# Escape: a `// read-unsubscribed-ok: <reason>` comment line directly above that line; a marker with no reason, or one further up, does not. Advisory: WARN.
# Limits: one file, no data flow; a poll through a name not listed, or an unregister that is really a poll, is not read.
#
# Implementation: rule package go/internal/lint/rules/readunsubscribed on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-read-unsubscribed <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-read-unsubscribed.sh [--strict] <src-root>
#   Row:  WARN  lint-read-unsubscribed  <file>:<line>  <call>() call in readUnsubscribed and no unregister: ... (types/driver-authoring.md § 2)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: RU1 -- dropping the unregister test WARNs a readUnsubscribed that calls the scheduler's unsubscribe
# Mutation: RU2 -- not following the helpers of the class misses a poll made through a private method
# Mutation: RU3 -- accepting a marker with no reason silences the row
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-read-unsubscribed: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-read-unsubscribed "$@"
