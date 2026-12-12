#!/usr/bin/env bash
# lint-alarm-recipient-swallow.sh — FAILs an empty or comment-only catch block in handleAlarm, sendAlarm or doRouteAlarm of a custom alarm recipient.
#
# A custom alarm recipient (a webhook, a chat message, a device) is where a module can lose an alarm without a trace.
# The stock Station recipient shows the pattern: its handleAlarm ends in an empty `catch (Exception)` and hides four
# causes behind it (alarm-rt com/tridium/alarm/BStationRecipient.java:68-78). A recipient that does the same loses the
# alarm with no log line and no failure slot; a catch that logs and sets a slot passes (types/driver-authoring.md
# § 7.5.1, item 2). [ev: issue #1238] [ev: corpus B1476 §1476.4]
# [ev: code alarm-rt com/tridium/alarm/BStationRecipient.java:68-78]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only).
# Java is read as code, so a catch that holds only a comment is empty. A class is a recipient when it extends
# BAlarmRecipient, BAlarmDeviceExt or BRecoverableRecipient, or extends a class of the same file that does (the test is
# by `extends` in the file: a recipient that inherits through a module base class in another file is not seen, and a
# recipient written in a Program object is out of scope). A row is each `catch (...) { }` with no token in its block
# inside a method named handleAlarm, sendAlarm or doRouteAlarm of such a class, at the line of `catch`; an empty catch
# in another method of the class is not a row. The catch may name any exception type.
#
# Implementation: rule package go/internal/lint/rules/alarmrecipientswallow on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-alarm-recipient-swallow <args>`.
# Needs `go` on PATH to build (exit 3 otherwise). A FAIL lint is rolled out with the sweep of BUILD-LOOP.md § 5 (counts
# only in the public repository).
#
# Usage:  lint-alarm-recipient-swallow.sh [--strict] <src-root>
#   Row:  FAIL  lint-alarm-recipient-swallow  <file>:<line>  empty catch block in <Class>.<method>(): a delivery failure is swallowed ... (types/driver-authoring.md § 7.5.1)
#   Exit: 0  no FAIL · 1  any FAIL · 3  usage/env, a root with no *.java
# Mutation: ARS1 -- dropping the comment-only case (stripped text is not blank-tested) leaves `catch { /* ignore */ }` clean
# Mutation: ARS2 -- widening the method test to every method of the class WARNs cleanup(); dropping the extends test WARNs Other
# Mutation: ARS3 -- dropping the srcTest/test/build prune FAILs the recipient in test source
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-alarm-recipient-swallow: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-alarm-recipient-swallow "$@"
