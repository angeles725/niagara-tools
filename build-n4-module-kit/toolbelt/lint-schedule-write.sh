#!/usr/bin/env bash
# lint-schedule-write.sh — WARNs a time range built with no effectiveValue, and a special event written with no station save.
#
# A control schedule finds its output by searching its child schedules, in order, for the first effective one with a dynamic
# property named effectiveValue. `new BTimeSchedule(start, finish)` makes a range with none, so the station ignores it (a
# lab run on 4.15.6.20: out did not change); BDaySchedule.add(start, finish, value) and the three-argument constructor set it.
# And addSpecialEvent( changes the live component only: nothing writes the station to disk but the auto-save loop, every hour
# on a Windows host and every 24 hours on a controller by default, so an event can wait that long in memory.
# [ev: issue #1554] [ev: corpus B1490 §1490.7.2] [ev: corpus B1490 §1490.5.1] [ev: code BTimeSchedule.java:56-61]
# [ev: code javax/baja/schedule/BDaySchedule.java:53-57] [ev: code BWeeklySchedule.java:76-78]
# [CERT-doc] niagara-help/versions/4.15.6.20/devguide-clean/schedule.txt:22
# [CERT-doc] niagara-help/versions/4.15.6.20/guides-clean/Platform/platform-PlatformServiceContainer.txt:43
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java
# is read as code: a call in a comment or a string is not one. Rows: each `new [pkg.]BTimeSchedule(` with no argument or two,
# in a file that names no effectiveValue (an identifier such as setEffectiveValue, or a string) and no BTriggerSchedule or
# addTrigger (a trigger time carries no value); each `addSpecialEvent(` call and each `getSpecialEvents().add|remove|set|
# removeAll(`, in a file with no save call (save, saveAsync, doSave, saveStation, or a BStation.save reference). A -ux part
# is left to lint-dashboard-write-save and a -wb part is Workbench client code: neither is read for the save row. Escape:
# `// schedule-write-ok: <reason>` on the comment line directly above, or at the end of the line; a marker with no reason,
# or one further up, does not. Advisory: WARN, never a verdict.
# Limits: one file, no data flow; a station save in another class of the module is not seen (the marker says so); a range
# built through a helper or a static import, and a value set in another file, are not read.
#
# Implementation: rule package go/internal/lint/rules/schedulewrite on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-schedule-write <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-schedule-write.sh [--strict] <src-root>
#   Row:  WARN  lint-schedule-write  <file>:<line>  new BTimeSchedule(start, finish) has no effectiveValue ... (types/schedules.md § 1)
#         WARN  lint-schedule-write  <file>:<line>  addSpecialEvent() changes the live schedule and nothing in this file saves ... (types/schedules.md § 2)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: SW1 -- counting a three-argument BTimeSchedule as valueless WARNs a range that carries its value
# Mutation: SW2 -- not reading effectiveValue or BTriggerSchedule in the file WARNs a valued range and a trigger time
# Mutation: SW3 -- not reading a save call WARNs a special event of a file that saves the station
# Mutation: SW4 -- reading a method declaration named addSpecialEvent as a call WARNs the declaration
# Mutation: SW5 -- accepting a marker with no reason silences the row
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-schedule-write: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-schedule-write "$@"
