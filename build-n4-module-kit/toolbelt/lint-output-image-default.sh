#!/usr/bin/env bash
# lint-output-image-default.sh — WARNs an output image that starts at a constant and is sent whole from a timer or a thread.
#
# A driver that keeps its outputs as an image in memory and sends the whole image must not start that image at zero: a channel nobody wrote yet goes out as
# OFF or 0 V after a restart, which commands equipment off without any command. The stock NRIO driver does it (image fields initialised to 0, a point write
# only sets its bit, the whole image sent when forced or changed and forced at start). Inferred, not run: gap B1481-G2. [ev: issue #1249]
# [ev: corpus B1481 §1481.2] [ev: corpus B1481 §1481.4] [ev: code BNrio16Module.java:906-907] [ev: code BNrio16Module.java:718-735]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java is read as code: a field or a call in
# a comment, a Javadoc or a string never matches. A row, on the field, is a non-static field of a class that is:
#   1. an output buffer: a primitive array initialised by `new T[n]` or a `{...}` list, or an int, long, short or byte named like an output image (out, image,
#      buffer, bits, coil, relay) initialised to a number;
#   2. sent whole from a periodic callback: passed by its bare name (not as an element, image[i]) to a call named send, write, transmit, push, flush, put, emit,
#      output, publish, post or update in a ticket handler a Clock.schedule* call names, a poll or ping callback, run(), or a same-class method one of them calls;
#   3. with no per-channel mark: no identifier named written, known, valid, touched, seeded, isset, hasvalue, present or initialized (case-insensitive part)
#      before the send in that method or in the callback it is reached from;
#   4. never seeded: no assignment of the field outside its initialiser and no Arrays.fill of it.
# One row per field, naming the send line. The heuristic is names and shape only, so it is advisory: a send in a lambda or through a helper of another class is
# not seen, and a zero image that the device also starts at is a reason to waive. Advice: seed the image from the device or mark each channel unknown, never
# zero, and test the mark before the send. Escape: a `// output-image-ok: <reason>` comment line directly above the field; a marker with no reason, one that
# trails code and one further up do not. Advisory: WARN, never FAIL.
#
# Implementation: rule package go/internal/lint/rules/outputimagedefault on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-output-image-default <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-output-image-default.sh [--strict] <src-root>
#   Row:  WARN  lint-output-image-default  <file>:<line>  output-image-default: field <name> is initialised to a constant and sent whole at line <n>, from <callback>, with no per-channel written mark tested before the send: ... (types/driver-authoring.md § 4)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: OID1 -- dropping the callback pass (ticket handler, poll, run) leaves a periodic send of a zero image clean
# Mutation: OID2 -- ignoring the written-mark test WARNs the image that tests a written[] mask before the send
# Mutation: OID3 -- ignoring an assignment or an Arrays.fill of the field WARNs the image that is seeded at start
# Mutation: OID4 -- accepting a marker with no reason, or one that is not directly above, silences the row
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-output-image-default: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-output-image-default "$@"
