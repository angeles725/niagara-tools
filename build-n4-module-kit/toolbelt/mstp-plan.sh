#!/usr/bin/env bash
# mstp-plan.sh — plans BACnet MS/TP addresses set by DIP switches: per device its MAC, the switches to
# turn ON (switch n has weight 2^(n-1)) and its device ID (id-base + MAC), refusing a MAC that is
# reserved (0-3 by default: the JACE and spare masters), above maxMaster, beyond what the switches can
# set, or already used on the trunk (--existing CSV with a `mac,device_id` header). [ev: retro mstp-plan Δ1]
#
# Max Master: by default a MAC above --max-master is refused (a plan rule: the station forwards the value and compares nothing). With
# --max-masters mac:max,mac:max (the known field masters; the station is a master at --station-mac, default 0, holding --max-master) a device MAC
# is refused only when no master below it has a Max Master at or above it, the table gets a Max Master column ("covered by 62"), and a warning
# (stderr, exit unchanged) says when the highest-MAC master holds a Max Master more than --max-gap (default 10, a figure of ours) above the
# highest MAC. The polling-node rule is vendor text and an inference, not the standard (gap B1483-G3). [ev: issue #1292] [ev: corpus B1483 §1483.2]
#
# Implementation: the Go module at <repo>/go (go/internal/mstpplan); go/go-tool.sh builds go/bin/mstp-plan
# on demand, then this script execs it.
#
# Usage:  mstp-plan.sh --first-mac N --count N [--dip 7] [--id-base 2000] [--max-master 127]
#           [--reserved-max 3] [--label Device] [--label-start 1] [--existing file.csv] [--format md|csv]
#           [--max-masters mac:max,mac:max] [--station-mac 0] [--max-gap 10]
# Output: a markdown (or CSV) table Label | MAC | Switches ON | Device ID.
# Exit:   0 plan OK · 1 conflict (every one listed on stderr, no table) · 2 usage · 3 no Go toolchain
set -u
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'mstp-plan: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" mstp-plan)" || exit 3
exec "$BIN" "$@"
