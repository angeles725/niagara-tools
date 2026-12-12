#!/usr/bin/env bash
# lint-cert-expiry-alarm.sh — WARNs a station file whose certificate expiry point has no alarm extension, or that has no SecurityService.
#
# A station creates one expiry point per certificate its services use and puts no alarm on it: the expiry property of
# nss BCertificateInfo defaults to a bare BCertificateExpiryPoint (BCertificateInfo.java:63). The palette's ExpiryAlarmExt
# alarms under 30 days and faults under 0 (nss module.palette:12-36), but adding it is a manual step (StationSecurity
# /SettingUpAlarmingForCertificateExpi-E093E100.txt:7, :21-23). Unless a person drags it from the palette, nothing warns
# before a certificate expires. Live, 4.14.0.162, one station: /Services/SecurityService/certificates/default/expiry had only
# a NullProxyExt child and read -73 days {down} (lab live check of 2026-11-30, evidence rows 16
# and 17; one station, it does not prove the palette default). Guide: types/security.md § 10.1. [ev: issue #1244]
# [ev: corpus B1479 §1479.5] [ev: code nss-rt com/tridium/nss/BCertificateInfo.java:63] [ev: guide StationSecurity/SettingUpAlarmingForCertificateExpi-E093E100.txt:21-23]
#
# Files: every *.bog under each station directory (a saved config.bog is a zip: its file.xml member is read), as
# lint-mqtt-tls-port does. Types are resolved through the m="prefix=module" declarations of the bog, never by a fixed
# prefix: a certificate is a <p> of type CertificateInfo of module nss; its alarm extension is a child of its expiry point
# (the slot named expiry) of type AlarmSourceExt of module alarm. One WARN for each certificate whose expiry point has no such
# child, or that has no expiry slot (a default-valued slot is not written to a bog, and a default point has no extension),
# at the expiry element (the certificate when it has none); the row names the alias (the slot name when none) and the Workbench step.
# One WARN, at the Services slot, when the bog has a Services container and no nss:SecurityService anywhere (the points cannot
# exist); a bog with no Services container is not a station file and gets no row. Certificate dates are not stored in a bog and
# are not read; the live check is mcp-n4 (#1215). Adding the extension is not done here.
# Not run by report-module: it reads a station file, which a module build does not hold; run it by hand on a station
# directory (BUILD-LOOP.md § 6.b commissioning, or a station-pull copy).
#
# Implementation: rule package go/internal/lint/rules/certexpiryalarm on the shared engine go/internal/lint (walker,
# row formatter; go/README.md) and go/internal/xmlsrc (the bog reader). go/go-tool.sh `go_tool_bin` builds
# go/bin/n4lint when it is missing or older than a Go source, then this script execs `n4lint lint-cert-expiry-alarm
# <args>`. Needs `go` on PATH to build (exit 3 otherwise). VCS-free by design.
#
# Usage:  lint-cert-expiry-alarm.sh [--strict] <station-dir>...
#   Row:  WARN  lint-cert-expiry-alarm  <bog>:<line>  certificate <alias> (<slot path>): its expiry point has no alarm extension, so nothing warns before it expires; in Workbench drag ... (types/security.md § 10.1)
#         WARN  lint-cert-expiry-alarm  <bog>:<line>  no nss:SecurityService under Services: the certificate expiry points cannot exist ... (types/security.md § 10.1)
#   Exit: 0  no row, or WARN rows without --strict · 1  a WARN row under --strict · 3  usage/env, no *.bog under a root, or a malformed or unreadable bog
# Empty root: a root with no *.bog is an env error (exit 3), never a clean pass; stdout gets
# `ERROR  lint-cert-expiry-alarm  <root>  no *.bog under the root (wrong path: pass a station directory)`.
# Mutation: CE1 -- reading only the first CertificateInfo, or skipping a certificate with no expiry element, drops a row
# Mutation: CE2 -- matching the prefix `a:` or the name alone, not the alarm module, clears the decoy (a vendor AlarmSourceExt)
# Mutation: CE3 -- dropping the no-SecurityService row leaves a station with no certificates at all unreported
# Mutation: CE5 -- reading the zip as text instead of through file.xml fails the bog as malformed (exit 3)
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-cert-expiry-alarm: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-cert-expiry-alarm "$@"
