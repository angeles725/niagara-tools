#!/usr/bin/env bash
# verify-live.sh — read-only live verification of a deployed module, recorded as a receipt in the module's BUILD-STATE.
#
# Usage: verify-live.sh --module NAME --station NAME=URL [--module-xml FILE]... [--jar FILE]... [--spec FILE]
#                       [--version V] [--module-root DIR | --build-state FILE] [--no-receipt] [--log-window SPAN]
#                       [--credential-env PREFIX] [--insecure-tls --allow-insecure-tls-credentials NAME]
#                       [--timeout SECONDS] [--server-arg ARG]... [--n4call BIN] [--mcp-n4 BIN]
#
# Why: "deployed" is not "running". After ng-deploy nothing checked that the station loaded the module, that its types
# exist or that its services and components are there (issue #1573; BUILD-LOOP.md § 6.c post-deploy step).
# Checks, each a PASS, FAIL or SKIP row, all through the mcp-n4 read tools (n4_connect, n4_station_runtime, n4_spy_page,
# n4_read_slots, n4_navigate, n4_log_summary), driven by the bench client n4call:
#   connect     the session opens (the station's real name must be NAME)
#   module      every part of the module.xml the station loads (rt, ux; never wb or doc) is listed with the deployed
#               version; without a module.xml the module name is looked for (and --version, when given)
#   types       every <type> of the module.xml has a page in the station's type registry
#   components  every component of --spec exists, holds its slots and, when a type is given, is of it
#   log         no severe record of the module's log categories in the last --log-window (default 30m); a log that
#               cannot be read is a SKIP, not a failure
# It never writes to the station: the server runs WITHOUT --allow-writes or --write-scope, n4call without --execute, and
# only read tools are called (go/internal/verifylive tests count the fake station's writes: none).
#
# --module-xml FILE / --jar FILE   the built module.xml (or the jar that holds it), repeatable: the version and the types
# --spec FILE   JSON: {"components": [{"ord": "/Services/MyService", "type": "MyModule:MyService", "slots": ["enabled"]}],
#               "log_categories": ["myModule"]}; a logger belongs to a category when it equals it or starts with "<it>."
#               (default category: the module name)
#
# Receipt: `live_verify: <UTC ts> <station> ok|fail <summary>` goes into the module's build-state.v1 envelope, in
# --build-state FILE else <--module-root, default .>/BUILD-STATE.md: an existing live_verify line is replaced in place,
# else the line is added before the closing marker; no other byte changes. A file that is missing, holds no envelope of
# the module or holds two is a WARN ("receipt not written") and the exit code stays the checks'. --no-receipt writes none.
#
# Credentials and TLS (mcp-n4's rules): the server reads <PREFIX>_USER and <PREFIX>_PASSWORD (default MCP_N4) from the
# environment (--credential-env PREFIX); they are never taken from an argument and never printed. The station URL is
# https:// (http:// only with --server-arg --allow-http-for-tests). --insecure-tls (a certificate that is not verified)
# needs your own --allow-insecure-tls-credentials NAME for that station, the opt-in mcp-n4 asks the operator for.
#
# exit:  0 every check passed (a SKIP is not a failure)
#        1 a check failed
#        2 usage or input error (an option, the spec, a module.xml or jar that cannot be read)
#        3 no station (--station), no credentials in the environment, or n4call / mcp-n4 not available (no `go`)
#        4 the station could not be reached, or refused the session (the receipt is not written: no check ran)
# Implementation: go/internal/verifylive (the logic, unit-tested; cmd/verify-live). This script is the stable entry point:
# go/go-tool.sh `go_tool_bin` builds go/bin/verify-live when it is missing or older than a Go source, then it execs it;
# the Go command makes n4call and mcp-n4 current the same way (VERIFY_LIVE_GO_DIR). This script is VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/verify-live.bats) links or copies this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'verify-live: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" verify-live)" || exit 3
VERIFY_LIVE_GO_DIR="$GO_DIR" exec "$BIN" "$@"
