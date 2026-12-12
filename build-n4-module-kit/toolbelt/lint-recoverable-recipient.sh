#!/usr/bin/env bash
# lint-recoverable-recipient.sh — WARNs a BRecoverableRecipient whose sendAlarm returns false from a catch, and (with --target-version below 4.15.6) one with no queue and no one-retry note.
#
# sendAlarm returns "true if alarm was sent successfully, false if alarm failed and no retry is needed" and a thrown
# exception "causes alarm to be added to retry queue" (docSource alarm-rt javax/baja/alarm/BRecoverableRecipient.java:583-587);
# handleAlarm returns at once on false, with no queue and no status change (:434-436). A recipient that catches a delivery
# failure and returns false therefore drops the alarm. Row 1 is each `return false;` inside a catch block of sendAlarm of
# a class that extends BRecoverableRecipient (or a same-file subclass); the fix is to rethrow, or to log and set a failure
# slot first (types/driver-authoring.md § 7.5.1, item 2). [ev: issue #1238] [ev: corpus B1476 §1476.4]
# [ev: code alarm-rt javax/baja/alarm/BRecoverableRecipient.java:434-436]
#
# Row 2, only when --target-version is below 4.15.6: a class that extends BRecoverableRecipient directly and neither
# says in a comment (within ten lines above the class or inside it) that an alarm gets one retry nor declares a field of
# a Queue or Deque type. The 4.14.0.162 source calls handleAlarm from the disk retry and then deletes the file whatever
# the outcome (BRecoverableRecipient.java:569-573), so a failed persistent alarm gets one retry there; that reading is from
# the source and was not run (gap B1476-G3), and 4.15.6.20 deletes before the call and recounts (bytecode, block 1476
# self-verify row 31). The version is compared over the parts given: 4.14 and 4.14.0.162 are below, 4.15 is not (the kit's
# x.y target cannot say). Without the option row 2 is not checked; report-module does not pass it, so a report run gives row 1 only.
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered. The class test is by
# `extends` in the same file: a recipient that inherits through a module base class in another file is not seen.
#
# Implementation: rule package go/internal/lint/rules/recoverablerecipient on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-recoverable-recipient <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-recoverable-recipient.sh [--strict] [--target-version <x.y[.z]>] <src-root>
#   Row:  WARN  lint-recoverable-recipient  <file>:<line>  return false in a catch of <Class>.sendAlarm(): a recoverable recipient drops the alarm at once on false ... (types/driver-authoring.md § 7.5.1)
#         WARN  lint-recoverable-recipient  <file>:<line>  <Class> extends BRecoverableRecipient and the module targets <version>: ... (types/driver-authoring.md § 7.5.1)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a --target-version that is not numeric parts, a root with no *.java
# Mutation: RR1 -- dropping the catch-block test WARNs every return false of sendAlarm; widening the method test WARNs other()
# Mutation: RR2 -- dropping the extends test WARNs NotRecipient.sendAlarm
# Mutation: RR3 -- ignoring the version gate WARNs the recipient with no --target-version too
# Mutation: RR5 -- dropping the srcTest/test/build prune WARNs the recipient in test source
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-recoverable-recipient: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-recoverable-recipient "$@"
