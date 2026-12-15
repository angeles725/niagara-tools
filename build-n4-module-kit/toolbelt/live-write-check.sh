#!/usr/bin/env bash
# live-write-check.sh — run a dashboard module's write-API checks against a fixture that a script makes and removes.
#
# Usage: live-write-check.sh --spec FILE [--show-calls]                          (dry run: the default)
#        live-write-check.sh --spec FILE --run --station NAME=URL --i-own-this-station NAME --env-file FILE
#                            [--insecure-tls] [--state-dir DIR] [--credential-env PREFIX] [--cleanup-timeout SECONDS]
#                            [--server-arg ARG]... [--n4call BIN] [--mcp-n4 BIN] [--curl BIN]
#
# Why: on a fresh station every facade write slot is unlinked, so no write path can be checked, and a fixture linked
# by hand is never removed (types/dashboard.md § Facade contract & commissioning links; BUILD-LOOP.md § 6.b item 11).
# The suite has one shape: (a) record the start state; (b) make the fixture (one writable test point of each kind in a
# scratch folder, every cross-check partner of a writable too, and the links) by script; (c) run the checks; (d) in a
# trap (EXIT INT TERM HUP) roll the fixture back, newest batch first; (e) record the state again: it must equal (a).
#
# Default: DRY RUN. It prints the fixture plan (folder, points, slot values, links, write scope), the checks and the
# suite shape, and contacts nothing (no station, no credential file; it only makes the two binaries current).
# --show-calls adds the JSON-lines calls file the fixture would send. A real run needs ALL of: --run,
# --station NAME=URL, --env-file FILE and --i-own-this-station NAME with the same NAME.
#
# Lab-target guard: the kit has no station marker for "lab" or "test" (a URL says nothing), so the guard is an explicit
# statement, --i-own-this-station NAME, that NAME is a lab or test station whose state may be changed and rolled back;
# a missing or different NAME is refused (exit 4). Say so in the retro when a kit marker appears and should be read.
#
# Station route (reused, nothing new is spoken to a station): fixture and cleanup go through the mcp-n4 server driven
# by its bench client n4call: every write is a dry run, then a confirmation token, then the execution, with
# n4_rollback for the cleanup (mcp-n4-kit/README.md § Bench client). The server runs with --allow-writes and one
# --write-scope per scratch folder and per link target, nothing else; tier opt-ins (--allow-tier-b NAME), station homes
# and the like are the operator's, passed as --server-arg ARG (repeatable), never added here. Both binaries come from
# go/go-tool.sh `go_tool_bin` (go/bin/mcp-n4, go/bin/n4call, rebuilt when a Go source is newer; needs `go` on PATH)
# unless --n4call / --mcp-n4 names one; a dry run only notes a build that failed.
# The checks are HTTP requests to <station URL><api_base><path> by curl (no kit tool sends an arbitrary request yet);
# curl gets the user and password of --env-file (N4_PROBE_USER, N4_PROBE_PASSWORD, mode 0600) on its stdin config, never
# on a command line. The server reads its own credentials from <PREFIX>_USER and <PREFIX>_PASSWORD in the environment
# (--credential-env, default MCP_N4).
# Cleanup bound: every station call of the cleanup (each rollback and the end-state read) runs under timeout(1) with
# --cleanup-timeout SECONDS (default $LWC_CLEANUP_TIMEOUT, else 60; above 0, decimals allowed), so a hung station cannot
# block the trap. A call that times out is a failed rollback: the batch id it left behind is printed ("ROLLBACK FAILED
# ... remove it by hand"), the work dir is kept, exit 1. The fixture and the checks are not bounded by it (curl --max-time 20).
# Timing claims (a pulse release) are not checked here: measure them with n4-probe pulse, one observer, at most 4 Hz.
#
# Spec file (JSON; examples: tests/fixtures/live-write-check/spec-example.json):
#   module        label printed in the report (optional)
#   api_base      URL path in front of every check path (optional, default "")
#   scratch       {parent, name}: the folder the fixture lives in; created by the script, which refuses (via the
#                 server) a name that already exists
#   points        [{name, type, set?: [{slot, value, value_type}], requires_partners?: [point names]}]; each point is
#                 created in the scratch folder and must be the source of at least one link. requires_partners is
#                 refused unless every partner is a point with a link too: a write the module checks against another
#                 slot is refused limits-unknown when that partner is unlinked
#   links         [{from: point name, from_slot?: "out", to: slot path of a facade component, to_slot}]; made in
#                 ONE n4_create_link batch; every `to` joins the write scope
#   watch         [slot paths] read at the start and the end next to the scratch parent and every link target
#   ignore_keys   [JSON keys] left out of the start/end comparison besides elapsed_ms
#   checks        [{name, method, path, expect_status (int or [ints]), body?, headers?, auth? (false: no credentials),
#                 expect_jq? (a jq filter that must print true on the JSON reply), expect_contains?}]
#   races         [{name, requests: [{method, path, body?, headers?}, ... (2 or more, sent at once)], expect_statuses:
#                 [one status per request, in any order]}]: two writes on one equipment at once get exactly one 423
#                 busy; add a following check that the partner invariant holds
#   Slot paths are plain (/Folder/Name), never a station ORD.
#
# exit:  0 every check passed, the fixture was removed and the end state equals the start state
#        1 a check failed, the fixture could not be made or removed, or the end state differs
#        2 usage or spec error · 3 environment (jq, binary, credential file or variable missing or unsafe)
#        4 refused target (no --i-own-this-station) · 130/143/129 interrupted (the cleanup still ran). A run that
#        leaves anything behind keeps its work dir and prints it.
# Implementation: go/internal/livewrite (the logic, unit-tested; cmd/live-write-check). This script is the stable entry point: go/go-tool.sh
# `go_tool_bin` builds go/bin/live-write-check when it is missing or older than a Go source, then it execs it with these arguments; the Go
# command makes mcp-n4 and n4call current the same way. Needs `go` on PATH to build (exit 3 otherwise). jq, curl and diff stay external tools.
# This script is VCS-free by design — version control is never invoked (kit-links L2).
# Stays bash as a launcher only: the suite is already Go (go/internal/livewrite); what is left here is the stable
# entry point that builds and execs it (go_tool_bin), so there is nothing more to port.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/live-write-check.bats) links or copies this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'live-write-check: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" live-write-check)" || exit 3
LWC_GO_DIR="$GO_DIR" exec "$BIN" "$@"
