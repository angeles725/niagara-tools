#!/usr/bin/env bash
# lint-power-safe-write.sh — WARNs a module write of a station file with no temp file, no sync or no atomic move.
#
# A module that rewrites a file of the station with a plain output stream leaves a half-written file when the power is cut during the write, and
# the old copy is gone once the stream is open. No part of the platform protects a module file: the DataRecoveryService records only the
# component, history and alarm spaces. The station's own save writes a temp file, syncs and renames; BPlatformService.powerSafeSave is the
# platform's recipe. The kit had the Windows-safe replace protocol without the sync step (types/logic.md § Atomic file replace), and
# nothing read what a module writes. [ev: issue #1324] [ev: corpus B1487 §1487.3] [ev: corpus B1487 §1487.4] [ev: code XWriter.java:501-523]
# [ev: code BPlatformService.java:211-225] [ev: corpus B1487 §1487.7]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java is read as code: a
# call in a comment, a Javadoc or a string never matches. The class writes a station file when it names a station-file anchor: a string literal
# holding `file:^` or `^^`, or the name getStationHome, BIFile, BFileSpace or BDirectory. A write is `new FileOutputStream(`, `new FileWriter(`,
# `Files.write(`, `Files.writeString(`, `Files.newOutputStream(`, or `<name>.getOutputStream(` on a name the file declares BIFile or BFile (the
# stream of a servlet response is not read). The write is safe when the class holds all three steps: a temp file (a string literal naming tmp or
# temp, or createTempFile), a sync (a `sync(` or `force(` call: getFD().sync(), FileChannel.force) and a move (`move(`, `renameTo(`, ATOMIC_MOVE);
# `powerSafeSave` counts as all three. One row per write, at its line, naming the missing steps.
# Escape: a `persistence:` line (non-empty, outside a ``` fence) in the nearest MODULE-MAP.md above the file, as lint-dashboard-write-save reads
# it, silences every write of the module; `// power-safe-ok: <reason>` on the line above one write silences that write (a bare marker, one
# further up and one that trails code do not). Advisory: WARN, never FAIL.
# Limits (one class, no data flow): a temp file, sync and move in another class, and a path built far from its anchor, are not seen; a write to
# a path with no anchor in the class (a system temp file) is not a station file. Which file names the online backup leaves out is lint-backup-excluded-names.
#
# Implementation: rule package go/internal/lint/rules/powersafewrite on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-power-safe-write <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-power-safe-write.sh [--strict] <src-root>
#   Row:  WARN  lint-power-safe-write  <file>:<line>  in-place-write: <call> writes a station file with no <missing steps> in the class: ... (types/logic.md § Atomic file replace)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: PSW1 -- dropping the station-file anchor WARNs a system temp file and a servlet response
# Mutation: PSW2 -- treating a temp file alone as safe passes a write that is never synced or moved
# Mutation: PSW3 -- ignoring the persistence: line, or reading one inside a fence, WARNs a module that declares where it persists
# Mutation: PSW4 -- accepting a marker with no reason silences the write
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-power-safe-write: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-power-safe-write "$@"
