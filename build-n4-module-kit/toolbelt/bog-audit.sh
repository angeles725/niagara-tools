#!/usr/bin/env bash
# bog-audit.sh — Niagara station config.bog auditor (Campaign 8 PR10, B810/B816)
# [ev: retro campaign8-bog-audit]
#
# Audits a station config.bog against the deployed module source.  The bog
# is a zip containing file.xml; the script also accepts a bare .xml path.
#
# Usage:
#   bog-audit.sh <config.bog|file.xml> --module <MOD> [--module <MOD>]...
#                [--source-dir <DIR>] [--controller] [--strict]
#
# Row format: <CHECK_ID>  PASS|FAIL|WARN|SKIP  <component-path>  <detail>
# Exits:      0 clean · 1 any FAIL · 2 usage · 3 not a file, no file.xml in a zip, a malformed bog
#             (xmlsrc path:line:col) or no component of the named modules
#
# Checks that run from the bog alone (no --source-dir needed):
#   CHECK1  inventory              INFO  component count per own module
#   CHECK8  hoa-leftover           WARN  writable with active manual override
#   CHECK9  orphan-handle          FAIL  link sourceOrd not in any component
#   CHECK10 duplicate-handle       FAIL  same handle on multiple components
#   CHECK11 proxy-link-safety      FAIL  own-module output -> writable, no fallback  [ev: corpus B810]
#   CHECK12 dashboard-write-link   WARN  servlet-written slot is also a link target (dashboard-write-to-LINK_TARGET; needs --source-dir)  [ev: corpus B816]
#   CHECK13-19 station logic        relay-double-source FAIL · own-output-unlinked WARN · sensor-crossed-by-name WARN ·
#                                   hasDefrost<->DefrostController FAIL · roomN-index FAIL · tile-number FAIL · link-direction WARN
#   CHECK20 numeric-to-bool-direct FAIL  Mode/Command/Cmd slot -> BOrLogic/BAndLogic/BNotLogic, no Equal() intermediate
#           Limitation: name heuristic only — type reflection not available from bog XML.
#                       False negative when the numeric source slot does not carry Mode/Command/Cmd in its name.
#   CHECK21 history-volume         WARN  numeric COV history with changeTolerance 0 (the default: every change is a record); with
#                                        --controller (the station runs on a controller) also a history of unlimited capacity ("0:<max>").
#                                        A slot absent from the file is read as its code default. Reads the file only. [ev: issue #1211]
#                                        [ev: code BNumericCovHistoryExt.java:99] [ev: corpus B1463 §1463.3] [ev: corpus B1474 §1474.4]
#   CHECK22-24 restart checks (beside CHECK11; each for an output of an own module linked into a writable; a slot absent from the file is read as its
#           code default; WARN/INFO rows never fail the run):
#           CHECK22 min-off-on-start  WARN  BooleanWritable with a non-zero minInactiveTime and setMinInactiveTimeOnStart false: the off time is not
#                                           applied at start. A writable with no minimum time is not a row.
#           CHECK23 nrio-write-on-start WARN  writable under an NrioNetwork whose tuning policy (the proxy extension's tuningPolicyName, default
#                                           defaultPolicy) has writeOnStart false: the image restarts at 0 and is sent whole (gap B1481-G2).
#           CHECK24 saved-down        INFO  component saved with health.down true: the up write, not the start write, applies after a restart (gap B1481-G4).
#                                           [ev: issue #1250] [ev: corpus B1481 §1481.2] [ev: corpus B1481 §1481.7] [ev: code BBooleanWritable.java:1229]
#   CHECK25-26 status strip (issue #1271; WARN, file only, never fail the run). A link from a status value to a plain number or boolean runs a converter
#           that tests only for null: a down, stale, disabled or faulted source delivers its last value as if it were good and its status bits do not reach
#           the target. CHECK25 status-strip-link: a ConversionLink whose converter is Status<Numeric|Boolean|Enum>To<plain> (not ...ToStatus<X>) into a
#           writable's in<N>, a saved action, or a component feeding a writable or saved action. A plain b:Link and a display-only strip link are clean.
#           CHECK26 propagate-flags-default: a link from a point or proxy point (a type ending Point or Writable) into a kitControl math, logic or switch
#           object that saves no propagateFlags (a slot absent from the file is at its default). Row: link, source, target, "status bits are dropped here:
#           set propagateFlags or keep the status type end to end". CHECK25 recognizes an action only by a direct <a n="..." f="..."/> override on the
#           target component. Default flags may leave no marker. This is not a registry lookup and does not prove a command ran.
#           [ev: issue #1271] [ev: corpus B1468 §1468.2] [ev: corpus B1468 §1468.3] [ev: code BStatusNumericToBoolean.java:49]
#   CHECK27-29 Modbus configuration (issue #1621; station settings, not module source: decision #1554, types/drivers-modbus.md; WARN, file only,
#           never fail the run; a slot absent from the file is read as its code default). Run over every modbus* component of the station, not only
#           those of the named modules; the run still needs one component of a named module to start (exit 3 otherwise).
#           CHECK27 modbus-torn-write      a NumericWritable whose ModbusClientNumericProxyExt dataType takes 2 registers (longType, unsignedLong,
#                                          floatType) or 4 (doubleType, signed64BitLongType, unsigned64BitLongType), on a device that writes with
#                                          function code 6: usePresetMultipleRegister false on the device when its modbusConfig overrideNetwork is
#                                          true, on the network otherwise. One single-register write per register, so a reader sees a torn value.
#           CHECK28 modbus-critical-data   an enabled ModbusRegisterRangeEntry under validCoilsRange or validHoldingRegistersRange (the banks a master
#                                          writes) with criticalData false: a value the master wrote can be lost at an ungraceful shutdown.
#           CHECK29 modbus-hex-address     a dataAddress or pingAddress in the hex format (the default) holding a five-digit 1x, 3x or 4x reference
#                                          (40001 reads as 262145, not register 0). The modbus and decimal formats and four-digit hex are clean.
#           Not checked (no corpus or guide evidence, or no saved slot to read): dataSource, the ping address being empty, overrideNetwork, a second
#           writable on one register, a bit window past bit 15, the slave bind address and connection cap. See types/drivers-modbus.md.
#           [ev: issue #1621] [ev: corpus B315 §315.3] [ev: corpus B299 §299.2] [ev: corpus B297 §297.4] [ev: corpus B298 §298.4] [ev: corpus B296 §296.3]
#           [CERT-doc] niagara-help/versions/4.15.6.20/guides-clean/Modbus/ModbusData-5FD097AE.txt:23,28,34,37
#
# Checks that need --source-dir (emits SKIP rows without it):
#   CHECK2  action-flag-drift      WARN  (--strict -> FAIL)
#   CHECK3  out-of-facet           WARN  value below source MIN facet
#   CHECK4  transient-persisted    WARN  TRANSIENT slot has value in bog
#   CHECK5  schema-drift-bog-extra FAIL  slot in bog not in source class
#   CHECK6  src-missing            WARN  slot in source not in bog
#   CHECK7  link-dangling          FAIL  link targetSlotName not in source class
#
# Dot-directories are excluded when walking --source-dir (D9b).
# The last stdout line is `# bog-audit: parse time <s>s`.
# This script is VCS-free by design (kit-links.bats L2).
#
# Implementation: go/internal/bogaudit (command go/cmd/bog-audit; go/README.md). The bog is read once by the shared
# XML scanner go/internal/xmlsrc (a zipped .bog through its file.xml member; R8-D12) and replayed through the state
# machine of the python line scanner it replaced; python3 is no longer needed. This wrapper is the stable entry
# point: go/go-tool.sh `go_tool_bin` builds go/bin/bog-audit when it is missing or older than a Go source, then
# this script execs it. Needs `go` on PATH to build (exit 3 otherwise). [ev: retro go-bog-audit]
#
# [ev: corpus B810] [ev: corpus B816]
set -u
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'bog-audit: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" bog-audit)" || exit 3
exec "$BIN" "$@"
