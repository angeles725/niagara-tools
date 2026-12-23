#!/usr/bin/env bats
# live-write-check.bats — toolbelt/live-write-check.sh: the dry-run plan, the argument and lab-target refusals and the
# cleanup of a run that fails or is interrupted. No station and no server: fixtures/live-write-check/fake-n4call.sh
# stands in for go/bin/n4call (it keeps a fake station in $FAKE_DIR) and fake-curl.sh for curl.

bats_require_minimum_version 1.5.0 # run ! (LWC30)

load helpers/wait

setup_file() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime via ROOT
  . "$ROOT/go/go-tool.sh"
  LWC_BIN="$(go_tool_bin "$ROOT/go" live-write-check)"
  export LWC_BIN
}

# the tools go_tool_bin was asked for besides the launcher's own: n4call and mcp-n4, sorted, on one line
asked() { grep -vx 'live-write-check' "$GOTOOL_LOG" 2>/dev/null | sort | tr '\n' ' '; }

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  FX="$BATS_TEST_DIRNAME/fixtures/live-write-check"
  # The script runs from a copy in a throwaway repository whose go/go-tool.sh is a stub (#1501): go_tool_bin logs the
  # tool it is asked for and prints a fake binary, or fails with GOTOOL_FAIL set. live-write-check itself is the real
  # binary (setup_file); n4call and mcp-n4 are the fakes. The launcher asks for itself first, so GOTOOL_FAIL never fails
  # the launcher: the stub lets that one request through.
  FR="$BATS_TEST_TMPDIR/repo" FAKEBIN="$BATS_TEST_TMPDIR/gobin" GOTOOL_LOG="$BATS_TEST_TMPDIR/gotool.log"
  mkdir -p "$FR/build-n4-module-kit/toolbelt" "$FR/go" "$FAKEBIN"
  cp "$KIT/toolbelt/live-write-check.sh" "$FR/build-n4-module-kit/toolbelt/"
  T="$FR/build-n4-module-kit/toolbelt/live-write-check.sh"
  ln -s "$FX/fake-n4call.sh" "$FAKEBIN/n4call"; ln -s "$FX/fake-mcp-n4.sh" "$FAKEBIN/mcp-n4"; ln -s "$LWC_BIN" "$FAKEBIN/live-write-check"
  # shellcheck disable=SC2016  # why: the stub's $ names must reach go-tool.sh unexpanded
  printf '%s\n' 'go_tool_bin() { printf "%s\n" "$2" >>"$GOTOOL_LOG"; [ -z "${GOTOOL_FAIL:-}" ] || [ "$2" = live-write-check ] || return 3; printf "%s/%s\n" "$FAKEBIN" "$2"; }' >"$FR/go/go-tool.sh"
  export FAKEBIN GOTOOL_LOG
  export FAKE_DIR="$BATS_TEST_TMPDIR/fake" TMPDIR="$BATS_TEST_TMPDIR/tmp"
  mkdir -p "$FAKE_DIR" "$TMPDIR"
  # the fake station: the equipment the links go to, and the folder the fixture goes into
  printf '%s\n' 'station:|slot:/Drivers' 'station:|slot:/Facade' 'station:|slot:/Facade/Ahu1' 'station:|slot:/Facade/Vav1' >"$FAKE_DIR/tree"
  cp "$FAKE_DIR/tree" "$FAKE_DIR/tree.start"
  : >"$FAKE_DIR/links"
  ENVF="$BATS_TEST_TMPDIR/probe.env"
  printf 'N4_PROBE_USER=lwc-user\nN4_PROBE_PASSWORD=lwc-secret-pass\n' >"$ENVF"; chmod 600 "$ENVF"
  export MCP_N4_USER=srv-user MCP_N4_PASSWORD=srv-secret-pass
  printf 'GET\t/api/sp\t200\t{"v":1}\n' >"$FAKE_DIR/curl.map" # the reply spec-small.json's read check wants
  RUNARGS=(--run --station Lab=https://lab.invalid --i-own-this-station Lab --env-file "$ENVF"
           --n4call "$FX/fake-n4call.sh" --mcp-n4 "$FX/fake-mcp-n4.sh" --curl "$FX/fake-curl.sh")
}

# the fake station is back where it started: no component added, no link left
tree_unchanged() {
  diff -q "$FAKE_DIR/tree.start" "$FAKE_DIR/tree" >/dev/null || return 1
  [ ! -s "$FAKE_DIR/links" ]
}

# ---- dry run: the default ------------------------------------------------------------------------------------

@test "LWC1: the default is a dry run that prints the fixture plan and touches nothing" {
  run "$T" --spec "$FX/spec-example.json" --n4call /nonexistent/n4call --mcp-n4 /nonexistent/mcp-n4 --curl /nonexistent/curl
  [ "$status" -eq 0 ]
  [[ "$output" == *"DRY RUN: nothing is sent to any station"* ]]
  [[ "$output" == *"folder  /Drivers/LiveWriteCheck"* ]]
  [[ "$output" == *"point   /Drivers/LiveWriteCheck/vavSetpoint  control:NumericWritable  (cross-check partners: vavLow, vavHigh)"* ]]
  [[ "$output" == *"set     ahuPulse.minActiveTime = 0 (baja:RelTime)"* ]]
  [[ "$output" == *"links (one n4_create_link batch of 5)"* ]]
  [[ "$output" == *"/Drivers/LiveWriteCheck/vavLow.out -> /Facade/Vav1.limitLow"* ]]
  [[ "$output" == *"write scope: station:|slot:/Drivers/LiveWriteCheck station:|slot:/Facade/Ahu1 station:|slot:/Facade/Vav1"* ]]
  [[ "$output" == *"check   ahu setpoint write: POST /api/ahu/setpoint expect 200"* ]]
  [[ "$output" == *"check   refused without credentials: POST /api/ahu/setpoint expect 401 (no credentials)"* ]]
  [[ "$output" == *"race    two writes at once, one busy"* ]]
  [[ "$output" == *"shape: start state -> fixture up -> checks -> cleanup in a trap"* ]]
  [ ! -e "$FAKE_DIR/calls.log" ]
  [ ! -e "$FAKE_DIR/server.log" ]
  [ -z "$(ls -A "$TMPDIR")" ]
}

@test "LWC2: a dry run that names a station does not contact it or ask for credentials" {
  unset MCP_N4_USER MCP_N4_PASSWORD
  run "$T" --spec "$FX/spec-example.json" --station Lab=https://lab.invalid --env-file /nonexistent.env --n4call "$FX/fake-n4call.sh"
  [ "$status" -eq 0 ]
  [[ "$output" == *"station: Lab (not contacted)"* ]]
  [ ! -e "$FAKE_DIR/server.log" ]
}

@test "LWC3: --show-calls prints the fixture calls: folder, points, one link batch with the partners" {
  run "$T" --spec "$FX/spec-example.json" --show-calls
  [ "$status" -eq 0 ]
  calls="$(printf '%s\n' "$output" | grep '^  {')"
  [ "$(printf '%s\n' "$calls" | grep -c '"tool":"n4_create_component"')" -eq 6 ]
  [ "$(printf '%s\n' "$calls" | grep -c '"tool":"n4_create_link"')" -eq 1 ]
  [[ "$calls" == *'"target_slot":"limitLow"'*'"target_slot":"limitHigh"'* ]]
  [[ "$calls" == *'"tool":"n4_set_slot"'*'"value_type":"baja:RelTime"'* ]]
  # nothing destructive is ever part of the fixture
  [[ "$calls" != *n4_rollback* ]]
}

@test "LWC4: --help prints the usage and exits 0" {
  run "$T" --help
  [ "$status" -eq 0 ]
  [[ "$output" == "usage: live-write-check.sh --spec FILE"* ]]
}

# ---- argument and spec refusals ----------------------------------------------------------------------------

@test "LWC5: no --spec is exit 2 with the usage" {
  run "$T"
  [ "$status" -eq 2 ]
  [[ "$output" == *"--spec FILE is required"* ]]
}

@test "LWC6: an unknown argument, and an option without a value, are exit 2" {
  run "$T" --spec "$FX/spec-small.json" --frobnicate
  [ "$status" -eq 2 ]
  [[ "$output" == *"unknown argument: --frobnicate"* ]]
  run "$T" --spec
  [ "$status" -eq 2 ]
  [[ "$output" == *"--spec needs a value"* ]]
}

@test "LWC7: an unreadable spec, and a spec that is not an object, are exit 2" {
  run "$T" --spec "$BATS_TEST_TMPDIR/missing.json"
  [ "$status" -eq 2 ]
  [[ "$output" == *"spec file not readable"* ]]
  printf '[1]\n' >"$BATS_TEST_TMPDIR/array.json"
  run "$T" --spec "$BATS_TEST_TMPDIR/array.json"
  [ "$status" -eq 2 ]
  [[ "$output" == *"spec is not a JSON object"* ]]
}

@test "LWC8: a writable whose cross-check partner is not made and linked is refused limits-unknown, exit 2" {
  run "$T" --spec "$FX/spec-no-partner.json"
  [ "$status" -eq 2 ]
  [[ "$output" == *"point vavSetpoint: needs partner vavHigh"* ]]
  [[ "$output" == *"limits-unknown"* ]]
}

@test "LWC9: a point no link starts at is refused, exit 2" {
  run "$T" --spec "$FX/spec-unlinked.json"
  [ "$status" -eq 2 ]
  [[ "$output" == *"point b: no link starts at it"* ]]
}

@test "LWC10: a station ORD where a slot path belongs, and a spec with no checks, are both listed, exit 2" {
  jq '.scratch.parent = "station:|slot:/Drivers" | .checks = [] | .races = []' "$FX/spec-small.json" >"$BATS_TEST_TMPDIR/bad.json"
  run "$T" --spec "$BATS_TEST_TMPDIR/bad.json"
  [ "$status" -eq 2 ]
  [[ "$output" == *"scratch must be {parent: a slot path, name: a slot name}"* ]]
  [[ "$output" == *"the spec has no checks and no races"* ]]
}

@test "LWC11: --run without --station, with a malformed one, or with an http URL is exit 2 and touches nothing" {
  run "$T" --spec "$FX/spec-small.json" --run
  [ "$status" -eq 2 ]
  [[ "$output" == *"--run needs --station NAME=URL"* ]]
  run "$T" --spec "$FX/spec-small.json" --run --station Lab
  [ "$status" -eq 2 ]
  [[ "$output" == *"--station expects NAME=URL"* ]]
  run "$T" --spec "$FX/spec-small.json" --run --station Lab=http://lab.invalid --i-own-this-station Lab
  [ "$status" -eq 2 ]
  [[ "$output" == *"must start with https://"* ]]
  [ ! -e "$FAKE_DIR/server.log" ]
}

@test "LWC12: --run without --env-file is exit 2" {
  run "$T" --spec "$FX/spec-small.json" --run --station Lab=https://lab.invalid --i-own-this-station Lab
  [ "$status" -eq 2 ]
  [[ "$output" == *"--run needs --env-file FILE"* ]]
}

# ---- the lab-target refusal -----------------------------------------------------------------------------------

@test "LWC13: a real run without --i-own-this-station is refused, exit 4, and says the kit has no lab marker" {
  run "$T" --spec "$FX/spec-small.json" --run --station Lab=https://lab.invalid --env-file "$ENVF" \
    --n4call "$FX/fake-n4call.sh" --mcp-n4 "$FX/fake-mcp-n4.sh" --curl "$FX/fake-curl.sh"
  [ "$status" -eq 4 ]
  [[ "$output" == *"refused: Lab is not confirmed as a lab or test station"* ]]
  [[ "$output" == *"no lab-target marker"* ]]
  [[ "$output" == *"--i-own-this-station Lab"* ]]
  [ ! -e "$FAKE_DIR/server.log" ]
  [ ! -e "$FAKE_DIR/calls.log" ]
  tree_unchanged
}

@test "LWC14: --i-own-this-station naming another station is refused, exit 4, nothing touched" {
  run "$T" --spec "$FX/spec-small.json" --run --station Lab=https://lab.invalid --i-own-this-station Plant --env-file "$ENVF" \
    --n4call "$FX/fake-n4call.sh" --mcp-n4 "$FX/fake-mcp-n4.sh" --curl "$FX/fake-curl.sh"
  [ "$status" -eq 4 ]
  [[ "$output" == *"--i-own-this-station names Plant but the station is Lab"* ]]
  [ ! -e "$FAKE_DIR/server.log" ]
  tree_unchanged
}

# ---- environment refusals -------------------------------------------------------------------------------------

@test "LWC15: an env file readable by group or others is refused, exit 3, before any station call" {
  chmod 644 "$ENVF"
  run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}"
  [ "$status" -eq 3 ]
  [[ "$output" == *"has mode 644"* ]]
  [[ "$output" != *lwc-secret-pass* ]]
  [ ! -e "$FAKE_DIR/server.log" ]
}

@test "LWC16: missing server credentials, or a missing binary, is exit 3 before any station call" {
  unset MCP_N4_PASSWORD
  run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}"
  [ "$status" -eq 3 ]
  [[ "$output" == *"export MCP_N4_USER and MCP_N4_PASSWORD"* ]]
  export MCP_N4_PASSWORD=srv-secret-pass
  run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}" --n4call /nonexistent/n4call
  [ "$status" -eq 3 ]
  [[ "$output" == *"/nonexistent/n4call is not an executable"* ]]
  [ ! -e "$FAKE_DIR/server.log" ]
}

# ---- a run ---------------------------------------------------------------------------------------------------------

@test "LWC17: a passing run makes the fixture, checks, rolls back newest first and ends where it started" {
  printf 'GET\t/api/sp\t200\t{"v":1}\n' >"$FAKE_DIR/curl.map"
  run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS write"* ]]
  [[ "$output" == *"PASS read"* ]]
  [[ "$output" == *"2 checks: 2 passed, 0 failed"* ]]
  [[ "$output" == *"end state equals start state"* ]]
  tree_unchanged
  # the folder, the point, the link batch (B1..B3), then the rollbacks newest first (B3, B2, B1)
  run grep -E '^execute' "$FAKE_DIR/calls.log"
  [ "$output" = "$(printf '%s\n' 'execute n4_create_component B1' 'execute n4_create_component B2' 'execute n4_create_link B3' \
    'execute n4_rollback B4 of B3' 'execute n4_rollback B5 of B2' 'execute n4_rollback B6 of B1')" ]
  [ -z "$(ls -A "$TMPDIR")" ]
}

@test "LWC18: the server gets writes and the scratch folder and link targets as its scope, and no tier opt-in of ours" {
  run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}" --server-arg --allow-tier-b --server-arg Lab --state-dir "$BATS_TEST_TMPDIR/st"
  [ "$status" -eq 0 ]
  head -1 "$FAKE_DIR/server.log" | grep -q -- '-- .*fake-mcp-n4.sh --allow-writes --write-scope station:|slot:/Drivers/LiveWriteCheck --write-scope station:|slot:/Facade/Ahu1 --station Lab=https://lab.invalid --state-dir .*/st --allow-tier-b Lab$'
  : >"$FAKE_DIR/server.log"
  run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}"
  [ "$status" -eq 0 ]
  run grep -c 'allow-tier' "$FAKE_DIR/server.log"
  [ "$output" -eq 0 ]
}

@test "LWC19: credentials reach curl on its config stdin, never on a command line, and are never printed" {
  run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}"
  [ "$status" -eq 0 ]
  [[ "$output" != *lwc-secret-pass* ]]
  run grep -c 'lwc-secret-pass\|lwc-user' "$FAKE_DIR/curl.argv"
  [ "$output" -eq 0 ]
  [ "$(cat "$FAKE_DIR/curl.stdin")" = 'user = "lwc-user:lwc-secret-pass"' ]
  grep -q '^POST https://lab.invalid/api/sp$' "$FAKE_DIR/curl.log"
}

@test "LWC20: a failing check is exit 1, is named, and the fixture is still removed" {
  printf 'POST\t/api/sp\t500\t{}\n' >>"$FAKE_DIR/curl.map"
  run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL write: status 500, wanted [200]"* ]]
  [[ "$output" == *"2 checks: 1 passed, 1 failed"* ]]
  [[ "$output" == *"end state equals start state"* ]]
  tree_unchanged
  [[ "$output" == *"work dir kept: "* ]]
}

@test "LWC21: expect_jq and expect_contains decide a check, and auth false sends no credentials" {
  printf 'GET\t/api/sp\t200\t{"v":2}\n' >"$FAKE_DIR/curl.map"
  run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL read: the reply does not satisfy jq: .v == 1"* ]]
  tree_unchanged
  jq '.checks = [{"name": "no creds", "method": "GET", "path": "/api/sp", "auth": false, "expect_status": 401, "expect_contains": "unauthorized"}]' \
    "$FX/spec-small.json" >"$BATS_TEST_TMPDIR/noauth.json"
  rm -f "$FAKE_DIR/curl.argv" "$FAKE_DIR/curl.stdin"
  : >"$FAKE_DIR/curl.map"
  run "$T" --spec "$BATS_TEST_TMPDIR/noauth.json" "${RUNARGS[@]}"
  [ "$status" -eq 0 ]
  [[ "$output" == *"PASS no creds"* ]]
  [ ! -e "$FAKE_DIR/curl.stdin" ]
}

@test "LWC22: a race passes only when the statuses are exactly the expected set (one 423 busy)" {
  printf 'POST\t/dash/api/vav/setpoint\tRACE\t{}\n' >>"$FAKE_DIR/curl.map"
  run "$T" --spec "$FX/spec-example.json" "${RUNARGS[@]}"
  # bats shows this only when the test fails: the statuses, the requests and the errors that #1840 lacks
  printf 'exit %s\n%s\n' "$status" "$output"
  cat "$FAKE_DIR/curl.log" "$TMPDIR"/*/*.err 2>/dev/null || true
  [[ "$output" == *"PASS two writes at once, one busy"* ]]
  tree_unchanged
  rm -rf "$FAKE_DIR/race.lock" "$FAKE_DIR/race.lost"
  printf 'POST\t/dash/api/vav/setpoint\t200\t{}\n' >"$FAKE_DIR/curl.map"
  run "$T" --spec "$FX/spec-example.json" "${RUNARGS[@]}"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL two writes at once, one busy: statuses [200,200], wanted [200,423]"* ]]
  tree_unchanged
}

# ---- cleanup on failure and interruption -------------------------------------------------------------------------

@test "LWC23: a fixture write that fails midway is exit 1 and the part that was made is rolled back" {
  FAKE_FAIL_TOOL=n4_create_link run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}"
  [ "$status" -eq 1 ]
  [[ "$output" == *"the fixture could not be made"* ]]
  [[ "$output" == *"rolled back n4_create_component batch B2"* ]]
  [[ "$output" == *"rolled back n4_create_component batch B1"* ]]
  [[ "$output" == *"end state equals start state"* ]]
  tree_unchanged
  [ ! -e "$FAKE_DIR/curl.log" ]
}

@test "LWC24: a write that does not read back verified stops the run before any check and rolls everything back" {
  FAKE_VERDICT=mismatch run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}"
  [ "$status" -eq 1 ]
  [[ "$output" == *"did not read back verified"* ]]
  [[ "$output" == *"end state equals start state"* ]]
  tree_unchanged
  [ ! -e "$FAKE_DIR/curl.log" ]
}

@test "LWC25: a rollback that changes nothing is caught by the end-state comparison, exit 1, work dir kept" {
  FAKE_NO_ROLLBACK=1 run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}"
  [ "$status" -eq 1 ]
  [[ "$output" == *"END STATE DIFFERS FROM START STATE"* ]]
  [[ "$output" == *"LiveWriteCheck"* ]]
  [[ "$output" == *"work dir kept: "* ]]
  # the kept work dir holds the batch ids a human needs for n4_rollback
  kept=("$TMPDIR"/live-write-check.*)
  [ "${#kept[@]}" -eq 1 ]
  [ -s "${kept[0]}/batches.tsv" ]
}

@test "LWC26: a rollback the station refuses is named with its batch id, exit 1, and the others still run" {
  FAKE_REFUSE_ROLLBACK=B3 run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}"
  [ "$status" -eq 1 ]
  [[ "$output" == *"ROLLBACK FAILED for n4_create_link batch B3: remove it by hand (n4_rollback batch_id=B3)"* ]]
  [[ "$output" == *"rolled back n4_create_component batch B2"* ]]
  [[ "$output" == *"rolled back n4_create_component batch B1"* ]]
  [[ "$output" == *"END STATE DIFFERS"* ]]
}

@test "LWC27: SIGTERM during a check still rolls the fixture back, exit 143" {
  # shellcheck disable=SC2030,SC2031  # the sleep is for this test's script only; bats runs each test in its own subshell
  export FAKE_CURL_SLEEP=3
  "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}" >"$BATS_TEST_TMPDIR/term.out" 2>&1 &
  pid=$!
  wait_for_file 10 "$FAKE_DIR/curl.started"
  kill -TERM "$pid"
  rc=0; wait "$pid" || rc=$?
  [ "$rc" -eq 143 ]
  grep -q 'cleanup: rolling the fixture back' "$BATS_TEST_TMPDIR/term.out"
  grep -q 'end state equals start state' "$BATS_TEST_TMPDIR/term.out"
  tree_unchanged
  run grep -c 'execute n4_rollback' "$FAKE_DIR/calls.log"
  [ "$output" -eq 3 ]
}

@test "LWC28: SIGINT during a check is exit 130 with the same cleanup" {
  # shellcheck disable=SC2030,SC2031  # the sleep is for this test's script only; bats runs each test in its own subshell
  export FAKE_CURL_SLEEP=3
  # a background job of a non-interactive shell starts with SIGINT ignored; env puts the default back for the script
  env --default-signal=INT "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}" >"$BATS_TEST_TMPDIR/int.out" 2>&1 &
  pid=$!
  wait_for_file 10 "$FAKE_DIR/curl.started"
  kill -INT "$pid"
  rc=0; wait "$pid" || rc=$?
  [ "$rc" -eq 130 ]
  grep -q 'end state equals start state' "$BATS_TEST_TMPDIR/int.out"
  tree_unchanged
}

@test "LWC29: only the rollback runs carry --allow-destructive; reads and the fixture run do not" {
  run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}"
  [ "$status" -eq 0 ]
  # start-state read, fixture run, three rollbacks, end-state read
  [ "$(grep -c '^n4call -- ' "$FAKE_DIR/server.log")" -eq 2 ]
  [ "$(grep -c '^n4call --execute -- ' "$FAKE_DIR/server.log")" -eq 1 ]
  [ "$(grep -c '^n4call --execute --allow-destructive -- ' "$FAKE_DIR/server.log")" -eq 3 ]
}

@test "LWC30: a hung rollback is cut off at --cleanup-timeout, named with its batch id, exit 1, work dir kept" {
  start=$SECONDS
  FAKE_HANG_ROLLBACK=1 run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}" --cleanup-timeout 0.5
  [ $((SECONDS - start)) -lt 20 ]
  [ "$status" -eq 1 ]
  [[ "$output" == *"the rollback of batch B3 timed out after 0.5s (--cleanup-timeout)"* ]]
  [[ "$output" == *"ROLLBACK FAILED for n4_create_link batch B3: remove it by hand (n4_rollback batch_id=B3)"* ]]
  [[ "$output" == *"ROLLBACK FAILED for n4_create_component batch B1: remove it by hand (n4_rollback batch_id=B1)"* ]]
  [[ "$output" == *"END STATE DIFFERS FROM START STATE"* ]]
  [[ "$output" == *"work dir kept: "* ]]
  run ! tree_unchanged
}

@test "LWC31: LWC_CLEANUP_TIMEOUT sets the bound; a value that is not a number above 0 is exit 2 before any station call" {
  start=$SECONDS
  LWC_CLEANUP_TIMEOUT=0.5 FAKE_HANG_ROLLBACK=1 run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}"
  [ $((SECONDS - start)) -lt 20 ]
  [ "$status" -eq 1 ]
  [[ "$output" == *"timed out after 0.5s"* ]]
  : >"$FAKE_DIR/server.log"
  for bad in 0 0.0 abc -3; do
    run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}" --cleanup-timeout "$bad"
    [ "$status" -eq 2 ]
    [[ "$output" == *"the cleanup timeout must be a number of seconds above 0"* ]]
  done
  [ ! -s "$FAKE_DIR/server.log" ]
}

@test "LWC32: a rollback that answers inside the bound is unchanged: exit 0 and the default bound is not hit" {
  run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]}" --cleanup-timeout 30
  [ "$status" -eq 0 ]
  [[ "$output" != *"timed out"* ]]
  [[ "$output" == *"end state equals start state"* ]]
  tree_unchanged
}

# ---- the binaries: made current through go_tool_bin (#1501) ----------------------------------------------------------

@test "LWC33: a dry run with no --n4call or --mcp-n4 makes both binaries current through go_tool_bin" {
  # Mutation: LWC33 -- reading go/bin/<tool> as it is runs a stale mcp-n4 or n4call against the station.
  run "$T" --spec "$FX/spec-small.json"
  [ "$status" -eq 0 ]
  [[ "$output" == *"DRY RUN: nothing is sent to any station"* ]]
  [ "$(asked)" = "mcp-n4 n4call " ]
}

@test "LWC34: a binary a flag names is used as given: go_tool_bin is asked only for the other" {
  run "$T" --spec "$FX/spec-small.json" --n4call /nonexistent/n4call
  [ "$status" -eq 0 ]
  [ "$(asked)" = "mcp-n4 " ]
  rm -f "$GOTOOL_LOG"
  run "$T" --spec "$FX/spec-small.json" --n4call /nonexistent/n4call --mcp-n4 /nonexistent/mcp-n4
  [ "$status" -eq 0 ]
  [ "$(asked)" = "" ]
}

@test "LWC35: a real run with no binary flags runs the binaries go_tool_bin printed" {
  run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]:0:7}" --curl "$FX/fake-curl.sh"
  [ "$status" -eq 0 ]
  [[ "$output" == *"end state equals start state"* ]]
  [ "$(asked)" = "mcp-n4 n4call " ]
  tree_unchanged
}

@test "LWC36: binaries that cannot be made current: a dry run still prints the plan, a real run is exit 3 before any station call" {
  GOTOOL_FAIL=1 run --separate-stderr "$T" --spec "$FX/spec-small.json"
  [ "$status" -eq 0 ]
  [[ "$output" == *"DRY RUN: nothing is sent to any station"* ]]
  # shellcheck disable=SC2154  # bats sets $stderr under --separate-stderr
  [[ "$stderr" == *"n4call could not be made current"* ]]
  GOTOOL_FAIL=1 run "$T" --spec "$FX/spec-small.json" "${RUNARGS[@]:0:7}" --curl "$FX/fake-curl.sh"
  [ "$status" -eq 3 ]
  [[ "$output" == *"n4call could not be made current"* ]]
  [ ! -e "$FAKE_DIR/server.log" ]
  tree_unchanged
}
