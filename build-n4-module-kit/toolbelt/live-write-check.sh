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
# This script is VCS-free by design — version control is never invoked (kit-links L2).
set -u

PROG=live-write-check
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"

say() { printf '%s: %s\n' "$PROG" "$*"; }
err() { printf '%s: %s\n' "$PROG" "$*" >&2; }
die() { local code="$1"; shift; err "$*"; exit "$code"; }

usage() {
  cat <<'EOF'
usage: live-write-check.sh --spec FILE [--show-calls]
       live-write-check.sh --spec FILE --run --station NAME=URL --i-own-this-station NAME --env-file FILE
                           [--insecure-tls] [--state-dir DIR] [--credential-env PREFIX] [--cleanup-timeout SECONDS]
                           [--server-arg ARG]... [--n4call BIN] [--mcp-n4 BIN] [--curl BIN]
Without --run it prints the fixture plan and contacts nothing. See the header of this script for the spec format.
EOF
}

SPEC="" RUN=0 SHOW_CALLS=0 STATION_ARG="" OWN="" ENV_FILE="" INSECURE=0 STATE_DIR="" CRED_PREFIX="MCP_N4"
CLEANUP_TIMEOUT="${LWC_CLEANUP_TIMEOUT:-60}" BOUND=""
N4CALL="" MCP_N4="" CURL="curl" # the binaries: empty until a flag or go_tool_bin gives them (resolve_tools)
SERVER_ARGS=()
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
[ ! -f "$GO_DIR/go-tool.sh" ] || . "$GO_DIR/go-tool.sh"

while [ $# -gt 0 ]; do
  case "$1" in
    -h|--help) usage; exit 0 ;;
    --run) RUN=1 ;;
    --show-calls) SHOW_CALLS=1 ;;
    --insecure-tls) INSECURE=1 ;;
    --spec|--station|--i-own-this-station|--env-file|--state-dir|--credential-env|--cleanup-timeout|--server-arg|--n4call|--mcp-n4|--curl)
      [ $# -ge 2 ] || { usage >&2; die 2 "$1 needs a value"; }
      case "$1" in
        --spec) SPEC="$2" ;;
        --station) STATION_ARG="$2" ;;
        --i-own-this-station) OWN="$2" ;;
        --env-file) ENV_FILE="$2" ;;
        --state-dir) STATE_DIR="$2" ;;
        --credential-env) CRED_PREFIX="$2" ;;
        --cleanup-timeout) CLEANUP_TIMEOUT="$2" ;;
        --server-arg) SERVER_ARGS+=("$2") ;;
        --n4call) N4CALL="$2" ;;
        --mcp-n4) MCP_N4="$2" ;;
        --curl) CURL="$2" ;;
      esac
      shift ;;
    *) usage >&2; die 2 "unknown argument: $1" ;;
  esac
  shift
done

if ! { [[ "$CLEANUP_TIMEOUT" =~ ^[0-9]+(\.[0-9]+)?$ ]] && ! [[ "$CLEANUP_TIMEOUT" =~ ^0+(\.0+)?$ ]]; }; then
  die 2 "the cleanup timeout must be a number of seconds above 0 (--cleanup-timeout or LWC_CLEANUP_TIMEOUT), got: $CLEANUP_TIMEOUT"
fi
command -v jq >/dev/null 2>&1 || die 3 "jq is not on PATH (it reads the spec and builds the calls file)"
[ -n "$SPEC" ] || { usage >&2; die 2 "--spec FILE is required"; }
if ! { [ -f "$SPEC" ] && [ -r "$SPEC" ]; }; then die 2 "spec file not readable: $SPEC"; fi
jq -e 'type == "object"' "$SPEC" >/dev/null 2>&1 || die 2 "spec is not a JSON object: $SPEC"

# ---- spec validation: every problem is listed, then exit 2 ------------------------------------------------------
# shellcheck disable=SC2016  # the jq program: its $ names are jq variables
SPEC_ERRORS="$(jq -r '
  def isname: type == "string" and test("^[A-Za-z][A-Za-z0-9_]*$");
  def isslot: type == "string" and test("^/[^|:]*$") and (. | test("//") | not);
  def ismethod: type == "string" and (. as $m | ["GET","POST","PUT","DELETE","PATCH"] | index($m) != null);
  def isstatus: type == "number" and . == floor and . >= 100 and . <= 599;
  def reqerrs($w):
    [ (if (.method | ismethod | not) then "\($w): method must be GET, POST, PUT, DELETE or PATCH" else empty end),
      (if (.path | type != "string") or ((.path // "") | startswith("/") | not) then "\($w): path must start with /" else empty end),
      (if has("headers") and ((.headers | type != "object") or ([.headers[] | type != "string"] | any)) then "\($w): headers must be an object of strings" else empty end),
      (if has("body") and ((.body | type) as $t | ["object","array","string"] | index($t) == null) then "\($w): body must be an object, an array or a string" else empty end) ];
  (.points // []) as $pts | ([$pts[]? | .name]) as $pnames |
  ([(.links // [])[]? | .from?]) as $linked |
  [ (if (.scratch | type) != "object" or (.scratch.parent | isslot | not) or (.scratch.name | isname | not)
       then "scratch must be {parent: a slot path, name: a slot name}" else empty end),
    (if has("api_base") and ((.api_base | type != "string") or ((.api_base != "") and (.api_base | startswith("/") | not)))
       then "api_base must be \"\" or start with /" else empty end),
    (if ($pts | type != "array") or ($pts | length == 0) then "points must be a non-empty array" else empty end),
    ($pts[]? | select((.name | isname | not) or ((.type // "") | test("^[A-Za-z][A-Za-z0-9]*:[A-Za-z][A-Za-z0-9]*$") | not))
       | "point \(.name // "?"): needs a name and a type module:Type"),
    ($pnames | group_by(.)[] | select(length > 1) | "point \(.[0]): listed twice"),
    ($pts[]? | .name as $n | (.set // [])[]? | select(((.slot // "") | isname | not) or (.value == null) or ((.value_type // "") | test("^[A-Za-z][A-Za-z0-9]*:[A-Za-z][A-Za-z0-9]*$") | not))
       | "point \($n): each set needs slot, value and value_type module:Type"),
    ($pts[]? | select(.name | isname) | .name as $n | select(($linked | index($n)) == null)
       | "point \($n): no link starts at it, so no check can reach it (an unlinked slot reads unlinked)"),
    ($pts[]? | .name as $n | (.requires_partners // [])[]? as $p
       | select(($pnames | index($p)) == null or ($linked | index($p)) == null)
       | "point \($n): needs partner \($p), which the fixture does not make and link; the module would refuse the write limits-unknown"),
    (if (.links | type != "array") or (.links | length == 0) or (.links | length > 50) then "links must hold 1 to 50 entries" else empty end),
    ((.links // [])[]? | select(type != "object" or (.from | isname | not) or (.to | isslot | not) or (.to_slot | isname | not) or (has("from_slot") and (.from_slot | isname | not)))
       | "link needs from (a point name), to (a slot path) and to_slot (a slot name)"),
    ((.links // [])[]? | select(type == "object") | .from as $f | select(($pnames | index($f)) == null) | "link from \($f): not a point of this spec"),
    (if ((.checks // []) | length) + ((.races // []) | length) == 0 then "the spec has no checks and no races" else empty end),
    ((.checks // [])[]? | select(type != "object" or (.name | type != "string") or (.name == "")) | "every check needs a name"),
    ((.checks // [])[]? | select(type == "object") | . as $c | ($c | reqerrs("check " + ($c.name // "?")))[]),
    ((.checks // [])[]? | select(type == "object") | select((.expect_status | type) as $t | ($t == "number" and (.expect_status | isstatus | not)) or ($t == "array" and ((.expect_status | length == 0) or ([.expect_status[] | isstatus | not] | any))) or ($t != "number" and $t != "array"))
       | "check \(.name): expect_status must be a status or a non-empty list of statuses"),
    ((.checks // [])[]? | select(type == "object") | select((has("expect_jq") and (.expect_jq | type != "string")) or (has("expect_contains") and (.expect_contains | type != "string")) or (has("auth") and (.auth | type != "boolean")))
       | "check \(.name): expect_jq and expect_contains are strings, auth a boolean"),
    ((.races // [])[]? | select(type != "object" or (.name | type != "string") or (.name == "")) | "every race needs a name"),
    ((.races // [])[]? | select(type == "object") | . as $r | select(($r.requests | type != "array") or (($r.requests // []) | length < 2)) | "race \($r.name): needs 2 or more requests"),
    ((.races // [])[]? | select(type == "object" and (.requests | type == "array")) | . as $r | .requests[] | reqerrs("race " + ($r.name // "?"))[]),
    ((.races // [])[]? | select(type == "object" and (.requests | type == "array")) | select((.expect_statuses | type != "array") or ((.expect_statuses | length) != (.requests | length)) or ([.expect_statuses[] | isstatus | not] | any))
       | "race \(.name): expect_statuses needs one status per request"),
    (([(.checks // [])[]? | .name?] + [(.races // [])[]? | .name?]) | group_by(.)[] | select(length > 1) | "name \(.[0]) is used twice among checks and races"),
    ((.watch // [])[]? | select(isslot | not) | "watch entries are slot paths"),
    ((.ignore_keys // [])[]? | select(type != "string") | "ignore_keys are strings")
  ] | .[]' "$SPEC" 2>&1)"
if [ -n "$SPEC_ERRORS" ]; then
  err "spec refused ($SPEC):"; printf '  %s\n' "$SPEC_ERRORS" >&2; exit 2
fi

# ---- values derived from the spec ----------------------------------------------------------------------------------
MODULE="$(jq -r '.module // "unnamed"' "$SPEC")"
API_BASE="$(jq -r '.api_base // ""' "$SPEC")"
SCR_PARENT="$(jq -r '.scratch.parent' "$SPEC")"
SCR_NAME="$(jq -r '.scratch.name' "$SPEC")"
case "$SCR_PARENT" in /) SCR_PATH="/$SCR_NAME" ;; *) SCR_PATH="${SCR_PARENT%/}/$SCR_NAME" ;; esac
mapfile -t TARGETS < <(jq -r '[.links[].to] | unique[]' "$SPEC")
mapfile -t WATCH < <(jq -r --arg p "$SCR_PARENT" '([$p] + (.watch // []) + [.links[].to]) | unique[]' "$SPEC")
IGNORE_KEYS="$(jq -c '["elapsed_ms"] + (.ignore_keys // [])' "$SPEC")"

# ord <slot path> -> the station ORD the server takes
ord() { printf 'station:|slot:%s' "$1"; }

# calls_up: the JSON-lines file of the fixture (connect, folder, points, slot values, ONE link batch)
calls_up() { # station name
  jq -c --arg st "$1" --arg parent "$(ord "$SCR_PARENT")" --arg scr "$SCR_PATH" '
    def ord: "station:|slot:" + .;
    {tool: "n4_connect", args: {station: $st, expected_station: $st}},
    {tool: "n4_create_component", write: true, args: {parent_ord: $parent, name: .scratch.name, type: "baja:Folder"}},
    (.points[] | {tool: "n4_create_component", write: true, args: {parent_ord: ($scr | ord), name: .name, type: .type}}),
    (.points[] | select((.set // []) | length > 0) | .name as $n
      | {tool: "n4_set_slot", write: true, args: {writes: [.set[] | {ord: (($scr + "/" + $n) | ord), slot: .slot, value: (.value | tostring), value_type: .value_type}]}}),
    {tool: "n4_create_link", write: true, args: {links: [.links[] | {source_ord: (($scr + "/" + .from) | ord), source_slot: (.from_slot // "out"), target_ord: (.to | ord), target_slot: .to_slot}]}}
  ' "$SPEC"
}

# calls_snapshot: reads only — the state a run starts and ends in
calls_snapshot() { # station name
  local w
  jq -nc --arg st "$1" '{tool: "n4_connect", args: {station: $st, expected_station: $st}}'
  for w in "${WATCH[@]}"; do
    jq -nc --arg o "$(ord "$w")" '{tool: "n4_list_links", args: {ord: $o, depth: 2}}'
  done
  jq -nc --arg o "$(ord "$SCR_PARENT")" '{tool: "n4_navigate", args: {ord: $o, depth: 1}}'
}

# ---- the dry run: the default ----------------------------------------------------------------------------------------
print_plan() {
  say "DRY RUN: nothing is sent to any station, no binary runs, no credential file is read"
  say "module: $MODULE"
  if [ -n "$STATION_ARG" ]; then say "station: ${STATION_ARG%%=*} (not contacted)"; else say "station: none given (a real run needs --station NAME=URL)"; fi
  say "fixture (made by script, removed by script):"
  say "  folder  $SCR_PATH  (n4_create_component baja:Folder under $SCR_PARENT)"
  jq -r --arg scr "$SCR_PATH" '.points[] |
    "  point   \($scr)/\(.name)  \(.type)" + (if (.requires_partners // []) | length > 0 then "  (cross-check partners: " + (.requires_partners | join(", ")) + ")" else "" end),
    (.name as $n | (.set // [])[]? | "  set     \($n).\(.slot) = \(.value) (\(.value_type))")' "$SPEC" | sed "s/^/$PROG: /"
  say "  links (one n4_create_link batch of $(jq '.links | length' "$SPEC")):"
  jq -r --arg scr "$SCR_PATH" '.links[] | "    \($scr)/\(.from).\(.from_slot // "out") -> \(.to).\(.to_slot)"' "$SPEC" | sed "s/^/$PROG: /"
  say "write scope: $(ord "$SCR_PATH")$(printf ' %s' "${TARGETS[@]/#/station:|slot:}")"
  say "state read at the start and the end (n4_list_links depth 2 / n4_navigate depth 1): ${WATCH[*]}"
  say "checks:"
  jq -r '((.checks // [])[] | "  check   \(.name): \(.method) \(.path) expect \(.expect_status | tostring)"
      + (if .auth == false then " (no credentials)" else "" end)
      + (if .expect_jq then " and jq " + .expect_jq else "" end)),
    ((.races // [])[] | "  race    \(.name): " + ([.requests[] | "\(.method) \(.path)"] | join(" + ")) + " at once, statuses " + (.expect_statuses | sort | tostring))' "$SPEC" | sed "s/^/$PROG: /"
  say "shape: start state -> fixture up -> checks -> cleanup in a trap (EXIT INT TERM HUP: rollback newest first) -> end state must equal start state"
  say "to run for real: --run --station NAME=URL --i-own-this-station NAME --env-file FILE (only a lab or test station)"
  if [ "$SHOW_CALLS" -eq 1 ]; then
    say "fixture calls (n4call --execute; the rollback calls are built from the batch ids the run returns):"
    calls_up "NAME" | sed "s/^/  /"
  fi
}

# resolve_tools: a binary no flag names is made current by go_tool_bin; a real run that cannot get one is exit 3
resolve_tools() {
  local var tool path
  for var in N4CALL MCP_N4; do
    [ -z "${!var}" ] || continue; tool="${var,,}"; tool="${tool//_/-}"
    if declare -F go_tool_bin >/dev/null && path="$(go_tool_bin "$GO_DIR" "$tool")"; then printf -v "$var" '%s' "$path"; continue; fi
    [ "$RUN" -eq 0 ] || die 3 "$tool could not be made current (go/go-tool.sh go_tool_bin failed; see above)"
    err "note: $tool could not be made current (the plan below does not need it)"
  done
}

if [ "$RUN" -eq 0 ]; then
  resolve_tools
  print_plan
  exit 0
fi

# ---- a real run: refusals first, nothing touched until all of them pass ---------------------------------------------------
[ -n "$STATION_ARG" ] || die 2 "--run needs --station NAME=URL"
case "$STATION_ARG" in *=*) ;; *) die 2 "--station expects NAME=URL, got: $STATION_ARG" ;; esac
STATION="${STATION_ARG%%=*}"
URL="${STATION_ARG#*=}"; URL="${URL%/}"
[[ "$STATION" =~ ^[A-Za-z0-9_]+$ ]] || die 2 "station name must be letters, digits and underscores: $STATION"
[ -n "$URL" ] || die 2 "--station expects NAME=URL, got: $STATION_ARG"
if [ "$OWN" != "$STATION" ]; then
  if [ -z "$OWN" ]; then
    err "refused: $STATION is not confirmed as a lab or test station. The kit has no lab-target marker for stations, so a real run"
    err "needs --i-own-this-station $STATION, your statement that this station may be changed and rolled back."
  else
    err "refused: --i-own-this-station names $OWN but the station is $STATION. Nothing was touched."
  fi
  exit 4
fi
case "$URL" in
  https://*) ;;
  http://*) printf '%s\n' "${SERVER_ARGS[@]:-}" | grep -qx -- '--allow-http-for-tests' || die 2 "station URL must start with https:// (http:// only with --server-arg --allow-http-for-tests): $URL" ;;
  *) die 2 "station URL must start with https://: $URL" ;;
esac
[ -n "$ENV_FILE" ] || die 2 "--run needs --env-file FILE (N4_PROBE_USER and N4_PROBE_PASSWORD for the API checks)"
if ! { [ -f "$ENV_FILE" ] && [ -r "$ENV_FILE" ]; }; then die 3 "env file not readable: $ENV_FILE"; fi
mode="$(stat -c %a "$ENV_FILE" 2>/dev/null)" || die 3 "cannot stat the env file: $ENV_FILE"
[ $((8#$mode & 8#077)) -eq 0 ] || die 3 "env file $ENV_FILE has mode $mode; it holds a password, so make it 0600 (chmod 600)"
env_value() { # file key -> the value of KEY=VALUE (last wins; one pair of quotes removed)
  sed -n -E "s/^[[:space:]]*(export[[:space:]]+)?$2=(.*)\$/\2/p" "$1" | tail -n1 | sed -E "s/^'(.*)'\$/\1/; s/^\"(.*)\"\$/\1/"
}
HTTP_USER="$(env_value "$ENV_FILE" N4_PROBE_USER)"
HTTP_PASS="$(env_value "$ENV_FILE" N4_PROBE_PASSWORD)"
if ! { [ -n "$HTTP_USER" ] && [ -n "$HTTP_PASS" ]; }; then die 3 "env file $ENV_FILE has no N4_PROBE_USER and N4_PROBE_PASSWORD"; fi
u="${CRED_PREFIX}_USER" p="${CRED_PREFIX}_PASSWORD"
if ! { [ -n "${!u:-}" ] && [ -n "${!p:-}" ]; }; then die 3 "the server's credentials are not set: export $u and $p (the mcp-n4 server reads them from the environment)"; fi
resolve_tools
for bin in "$N4CALL" "$MCP_N4"; do [ -x "$bin" ] || die 3 "$bin is not an executable (--n4call, --mcp-n4)"; done
command -v "$CURL" >/dev/null 2>&1 || die 3 "$CURL is not on PATH"

SERVER=("$MCP_N4" --allow-writes --write-scope "$(ord "$SCR_PATH")")
for t in "${TARGETS[@]}"; do SERVER+=(--write-scope "$(ord "$t")"); done
SERVER+=(--station "$STATION=$URL")
[ -z "$STATE_DIR" ] || SERVER+=(--state-dir "$STATE_DIR")
[ "$INSECURE" -eq 0 ] || SERVER+=(--insecure-tls "$STATION")
[ "$CRED_PREFIX" = "MCP_N4" ] || SERVER+=(--credential-env "$CRED_PREFIX")
[ "${#SERVER_ARGS[@]}" -eq 0 ] || SERVER+=("${SERVER_ARGS[@]}")

WORK="$(mktemp -d "${TMPDIR:-/tmp}/$PROG.XXXXXX")" || die 3 "cannot make a work dir"
UP_OUT="$WORK/up.out" BATCHES="$WORK/batches.tsv" STATUS=0 FIXTURE_STARTED=0 CLEANED=0 RACE_PIDS=()

# n4call <calls file> <out file> [n4call flags...]: the server is the operator's command line, after --
# While BOUND is set (the cleanup sets it) the call runs under timeout(1): exit 124 is a timeout, 137 one that needed a KILL.
n4call() {
  local calls="$1" out="$2"; shift 2
  local -a bound=()
  [ -z "$BOUND" ] || bound=(timeout -k 5 "$BOUND")
  "${bound[@]}" "$N4CALL" --calls "$calls" "$@" -- "${SERVER[@]}" >"$out" 2>>"$WORK/n4call.err"
}

# snapshot <label>: the normalized, session-free read of the watched state, in $WORK/<label>.state
snapshot() {
  local label="$1"
  calls_snapshot "$STATION" >"$WORK/$label.calls"
  if ! n4call "$WORK/$label.calls" "$WORK/$label.out"; then
    err "the $label-state read failed (see $WORK/n4call.err)"; return 1
  fi
  # shellcheck disable=SC2016  # the jq program: its $ names are jq variables
  jq -S -c --argjson drop "$IGNORE_KEYS" '
    select(.tool != "n4_connect")
    | {tool, error, result: (.result | walk(if type == "object" then with_entries(select(.key as $k | $drop | index($k) | not)) else . end))}
  ' "$WORK/$label.out" >"$WORK/$label.state"
}

# ---- the cleanup: runs on success, failure and interruption -------------------------------------------------------------
# shellcheck disable=SC2329  # run by the EXIT trap below
cleanup() {
  local rc=$? tool id n=0 bad=0 rbrc
  trap '' INT TERM HUP; trap - EXIT
  [ "$CLEANED" -eq 0 ] || exit "$rc"
  CLEANED=1 BOUND="$CLEANUP_TIMEOUT"
  if [ "${#RACE_PIDS[@]}" -gt 0 ]; then kill "${RACE_PIDS[@]}" 2>/dev/null; wait "${RACE_PIDS[@]}" 2>/dev/null; fi
  if [ "$FIXTURE_STARTED" -eq 1 ]; then
    say "cleanup: rolling the fixture back, newest batch first"
    if [ -s "$UP_OUT" ]; then
      jq -r 'select(.phase == "execute" and (.result | type == "object") and (.result.batch_id // "") != "") | [.tool, .result.batch_id] | @tsv' "$UP_OUT" >"$BATCHES" 2>/dev/null
    fi
    if [ -s "$BATCHES" ]; then
      while IFS=$'\t' read -r tool id; do
        n=$((n + 1))
        jq -nc --arg st "$STATION" --arg b "$id" '{tool: "n4_connect", args: {station: $st, expected_station: $st}},
          {tool: "n4_rollback", write: true, execute: true, args: {batch_id: $b}}' >"$WORK/rb.$n.calls"
        n4call "$WORK/rb.$n.calls" "$WORK/rb.$n.out" --execute --allow-destructive; rbrc=$?
        if [ "$rbrc" -eq 0 ] && jq -e 'select(.tool == "n4_rollback" and .phase == "execute") | .error == false' "$WORK/rb.$n.out" >/dev/null 2>&1; then
          say "  rolled back $tool batch $id"
        else
          bad=1
          if [ "$rbrc" -eq 124 ] || [ "$rbrc" -eq 137 ]; then err "  the rollback of batch $id timed out after ${CLEANUP_TIMEOUT}s (--cleanup-timeout)"; fi
          err "  ROLLBACK FAILED for $tool batch $id: remove it by hand (n4_rollback batch_id=$id)"
        fi
      done < <(tac "$BATCHES")
    else
      say "  no batch was executed: nothing to roll back"
    fi
    if [ -s "$WORK/start.state" ]; then
      if snapshot end && diff -u "$WORK/start.state" "$WORK/end.state" >"$WORK/state.diff"; then
        say "end state equals start state"
      else
        bad=1; err "END STATE DIFFERS FROM START STATE (or could not be read); diff:"; [ ! -f "$WORK/state.diff" ] || sed 's/^/    /' "$WORK/state.diff" >&2
      fi
    fi
  fi
  [ "$bad" -eq 0 ] || { [ "$rc" -ne 0 ] || rc=1; }
  if [ "$bad" -eq 0 ] && [ "$rc" -eq 0 ]; then rm -rf "$WORK"
  else err "work dir kept: $WORK (batches.tsv lists the batch ids; n4call.err the server errors)"; fi
  exit "$rc"
}
trap cleanup EXIT; trap 'exit 130' INT; trap 'exit 143' TERM; trap 'exit 129' HUP

# ---- checks ------------------------------------------------------------------------------------------------------------------------
# cfg_escape: a value inside a curl config file string (backslash and double quote escaped)
cfg_escape() { local s="$1"; s="${s//\\/\\\\}"; s="${s//\"/\\\"}"; printf '%s' "$s"; }

# http_call <method> <path> <body> <headers json> <auth 1|0> <outfile> -> prints the status code ("000" on transport failure)
http_call() {
  local method="$1" path="$2" body="$3" hdrs="$4" auth="$5" out="$6" h code rc
  local -a args=(-sS --max-time 20 -o "$out" -w '%{http_code}' -X "$method")
  [ "$INSECURE" -eq 0 ] || args+=(-k)
  while IFS= read -r h; do [ -z "$h" ] || args+=(-H "$h"); done < <(printf '%s' "$hdrs" | jq -r 'to_entries[] | "\(.key): \(.value)"')
  [ -z "$body" ] || args+=(-H 'Content-Type: application/json' --data-raw "$body")
  if [ "$auth" = 1 ]; then
    code="$(printf 'user = "%s:%s"\n' "$(cfg_escape "$HTTP_USER")" "$(cfg_escape "$HTTP_PASS")" | "$CURL" "${args[@]}" -K - "$URL$API_BASE$path" 2>>"$WORK/curl.err")"; rc=$?
  else
    code="$("$CURL" "${args[@]}" "$URL$API_BASE$path" </dev/null 2>>"$WORK/curl.err")"; rc=$?
  fi
  if [ "$rc" -eq 0 ] && [[ "$code" =~ ^[0-9]{3}$ ]]; then printf '%s' "$code"; else printf '000'; fi
}

PASS=0 FAIL=0
verdict() { # name ok(1|0) detail
  if [ "$2" = 1 ]; then PASS=$((PASS + 1)); say "  PASS $1"; else FAIL=$((FAIL + 1)); say "  FAIL $1: $3"; fi
}

run_check() { # one check object (JSON)
  local c="$1" name method path body hdrs auth want ejq econt status out="$WORK/check.body"
  name="$(jq -r .name <<<"$c")"; method="$(jq -r .method <<<"$c")"; path="$(jq -r .path <<<"$c")"
  body="$(jq -r 'if has("body") then (.body | if type == "string" then . else tojson end) else empty end' <<<"$c")"
  hdrs="$(jq -c '.headers // {}' <<<"$c")"; auth="$(jq -r 'if .auth == false then 0 else 1 end' <<<"$c")"
  want="$(jq -c '.expect_status | if type == "array" then . else [.] end' <<<"$c")"
  ejq="$(jq -r '.expect_jq // empty' <<<"$c")"; econt="$(jq -r '.expect_contains // empty' <<<"$c")"
  : >"$out"
  status="$(http_call "$method" "$path" "$body" "$hdrs" "$auth" "$out")"
  if ! jq -e --arg s "${status:-0}" 'index($s | tonumber) != null' <<<"$want" >/dev/null 2>&1; then
    verdict "$name" 0 "status $status, wanted $want"; return
  fi
  if [ -n "$ejq" ] && ! [ "$(jq -r "$ejq" "$out" 2>/dev/null)" = true ]; then
    verdict "$name" 0 "the reply does not satisfy jq: $ejq"; return
  fi
  if [ -n "$econt" ] && ! grep -qF -- "$econt" "$out"; then
    verdict "$name" 0 "the reply does not contain: $econt"; return
  fi
  verdict "$name" 1 ""
}

run_race() { # one race object (JSON): all requests are sent at once, the statuses compared as a set
  local r="$1" name n k got want
  name="$(jq -r .name <<<"$r")"; n="$(jq '.requests | length' <<<"$r")"; RACE_PIDS=()
  for ((k = 0; k < n; k++)); do
    (
      rq="$(jq -c ".requests[$k]" <<<"$r")"
      b="$(jq -r 'if has("body") then (.body | if type == "string" then . else tojson end) else empty end' <<<"$rq")"
      http_call "$(jq -r .method <<<"$rq")" "$(jq -r .path <<<"$rq")" "$b" "$(jq -c '.headers // {}' <<<"$rq")" 1 "$WORK/race.$k.body" >"$WORK/race.$k.status"
    ) &
    RACE_PIDS+=("$!")
  done
  wait "${RACE_PIDS[@]}"; RACE_PIDS=()
  got="$(for ((k = 0; k < n; k++)); do cat "$WORK/race.$k.status"; echo; done | sed '/^$/d' | jq -sc 'map(tonumber? // 0) | sort')"
  want="$(jq -c '.expect_statuses | sort' <<<"$r")"
  if [ "$got" = "$want" ]; then verdict "$name" 1 ""; else verdict "$name" 0 "statuses $got, wanted $want"; fi
}

# ---- the run -----------------------------------------------------------------------------------------------------------------------------
say "module $MODULE on station $STATION (confirmed with --i-own-this-station): start state, fixture, checks, cleanup"
if ! snapshot start; then STATUS=1; exit "$STATUS"; fi
say "start state recorded ($(wc -l <"$WORK/start.state") reads)"

FIXTURE_STARTED=1
calls_up "$STATION" >"$WORK/up.calls"
if ! n4call "$WORK/up.calls" "$UP_OUT" --execute; then
  err "the fixture could not be made (see $WORK/n4call.err); rolling back what was made"; STATUS=1; exit "$STATUS"
fi
if ! jq -se '[.[] | select(.phase == "execute")] | length > 0 and all(.result.verdict == "verified")' "$UP_OUT" >/dev/null 2>&1; then
  err "a fixture write did not read back verified; rolling back"; STATUS=1; exit "$STATUS"
fi
say "fixture made: $(jq -s '[.[] | select(.phase == "execute")] | length' "$UP_OUT") batches"

say "checks:"
while IFS= read -r c; do run_check "$c"; done < <(jq -c '(.checks // [])[]' "$SPEC")
while IFS= read -r r; do run_race "$r"; done < <(jq -c '(.races // [])[]' "$SPEC")
say "$((PASS + FAIL)) checks: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ] || STATUS=1
exit "$STATUS"
