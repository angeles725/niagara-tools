#!/usr/bin/env bash
# lint-backup-excluded-names.sh — WARNs a module file written under a name or into a folder the online backup leaves out.
#
# A module that writes its own files into the station folder loses them silently at a restore when the name matches an exclude of the BackupService.
# The default exclude lists are `*.hdb;*.adb;*.lock;*backup*;console.*;config.bog.b*;config_backup*` and the folders `history`, `alarm`, `webFileCache`, plus
# `dataRecovery` when a DataRecoveryService exists; each pattern is a whole-name glob where `*` matches any run of characters. So a module's `run-backup.json`
# or `mybackup.csv` is missing from every backup file. The kit had one sentence on the names, marked as inferred, and no lint. [ev: issue #1306]
# [ev: corpus B1486 §1486.2] [ev: code BBackupService.java:129-158] [ev: code BBackupService.java:241-262] [ev: code BBackupService.java:1002-1008]
# [ev: code PatternFilter.java:56-99]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java is read as code: a literal in a
# comment or a Javadoc never matches. A class is read when it names a station-file anchor (a string literal holding `file:^` or `^^`, or the name
# getStationHome, BIFile, BFileSpace or BDirectory). In such a class:
#   excluded-name    A string literal that is a plausible file name or path (letters, digits, . _ - + and path separators, ending in an extension) whose
#                    last segment contains `backup` (any case: whether the filter ignores case was NOT read, so every case is reported), ends in `.hdb`,
#                    `.adb` or `.lock`, starts with `console.` or starts with `config.bog.b`. The row names the pattern.
#   excluded-folder  A literal under `file:^^` and one of history, alarm, webFileCache or dataRecovery; or, with getStationHome in the class, a relative path
#                    whose first segment is one of them. `file:^` is the shared folder, so `file:^history/...` is no row.
# One row per literal, at its line. Escape: a `// backup-excluded-ok: <reason>` comment line directly above the line (a file that is exported on purpose, a
# name that is no file); a marker with no reason, one that trails code and one further up do not. Advisory: WARN, never FAIL.
# Limits (literal names only, one class, no data flow): a name built at run time is not judged; a text that looks like a file name (a lexicon key such as
# backup.ok) is a false positive the marker covers; a file that is exported before the backup is not detected. How a module file is written is
# lint-power-safe-write; changing the exclude lists of a station is out of scope. Lab proof of the case question stays open (issue #1306).
#
# Implementation: rule package go/internal/lint/rules/backupexcluded on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-backup-excluded-names <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-backup-excluded-names.sh [--strict] <src-root>
#   Row:  WARN  lint-backup-excluded-names  <file>:<line>  excluded-name: "<literal>" matches the online backup's exclude pattern <pattern>: a file with that name in the station folder is left out of every online backup, ... (types/logic-authoring.md § A module that keeps data must survive a restore)
#   Row:  WARN  lint-backup-excluded-names  <file>:<line>  excluded-folder: "<literal>" is under the station's <folder> folder and is left out of every online backup, ...
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: BEN1 -- not reading the station-file anchor WARNs a literal in a class that works on no station file
# Mutation: BEN2 -- matching the name case-sensitively passes Backup.json, and matching the whole literal passes file:^mod/run-backup.json
# Mutation: BEN3 -- reading file:^history (the shared folder) as the station's history folder WARNs a clean path
# Mutation: BEN4 -- accepting a marker with no reason, or one that is not directly above, silences the row
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-backup-excluded-names: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-backup-excluded-names "$@"
