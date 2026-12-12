#!/usr/bin/env bash
# dist-manifest-report.sh — read the manifest and the entry list of a backup .dist without extracting it (issue #1305).
#
# Usage: dist-manifest-report.sh [--help] <file.dist> [--facts restore_facts.json]
#   Reads a file the user gives it; the file is UNTRUSTED INPUT. Read-only: it reads the zip's entry list and its
#   META-INF/dist.xml (capped at 8 MiB) and never extracts anything; an entry name with .. or an absolute path
#   refuses the whole file. Prints the installable name, host id, licence mode, target OS, every dependency, the NUMBER
#   of platform accounts (never a name or a hash), the directory rules and the directories marked clean, the counts of
#   *.hdb, *.adb, .kr and keystore entries, and whether the passphrase validator is present (without the passphrase the
#   file cannot be installed). With --facts every dependency the target does not meet is listed with the file's version
#   and the target's.
#   The element and attribute names of dist.xml are code-derived (DistributionManifest.java, BundleManifest.java,
#   BDependency.java, BBackupService.java, 4.14.0.162), not yet checked against a real backup .dist; --help lists which
#   were seen in real install-type .dist files and which were not.
# exit:  0 nothing unmet (or no --facts) · 1 something unmet · 3 usage, an unreadable or refused file, no META-INF/dist.xml
#
# Implementation: the Go module at <repo>/go (go/internal/distmanifest); go/go-tool.sh builds go/bin/dist-manifest-report.
# This script is VCS-free by design — version control is never invoked (kit-links L2).
set -u

here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'dist-manifest-report: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" dist-manifest-report)" || exit 3
exec "$BIN" "$@"
