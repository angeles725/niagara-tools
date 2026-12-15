#!/usr/bin/env bats
# verify-live.bats — toolbelt/verify-live.sh (#1573): the read-only live check of a deployed module, end to end through
# the launcher and the real verify-live binary, on the fake station of tests/fixtures/live-write-check (the one
# live-write-check.bats uses; its fake n4call keeps a station in $FAKE_DIR). No station, no server, no network.
# A missing tool is a FAILURE here, never a skip: a skipped check would pass for a check that never ran.

# why: SC2154 — `$stderr` is a bats-provided `run --separate-stderr` variable, not an unassigned reference.
# shellcheck disable=SC2154
bats_require_minimum_version 1.5.0

setup_file() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime via ROOT
  . "$ROOT/go/go-tool.sh"
  VL_BIN="$(go_tool_bin "$ROOT/go" verify-live)" || { echo "go_tool_bin verify-live failed: Go toolchain missing?" >&2; return 1; }
  export VL_BIN
}

setup() {
  for tool in jq bash; do
    command -v "$tool" >/dev/null || { echo "VL: $tool is not on PATH: the fake station needs it" >&2; return 1; }
  done
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  FX="$BATS_TEST_DIRNAME/fixtures/verify-live"
  LW="$BATS_TEST_DIRNAME/fixtures/live-write-check"
  # The launcher runs from a copy in a throwaway repository whose go/go-tool.sh is a stub: go_tool_bin prints the real
  # verify-live binary, and the fakes for n4call and mcp-n4, and logs what it was asked for.
  FR="$BATS_TEST_TMPDIR/repo" FAKEBIN="$BATS_TEST_TMPDIR/gobin" GOTOOL_LOG="$BATS_TEST_TMPDIR/gotool.log"
  mkdir -p "$FR/build-n4-module-kit/toolbelt" "$FR/go" "$FAKEBIN"
  cp "$KIT/toolbelt/verify-live.sh" "$FR/build-n4-module-kit/toolbelt/"
  T="$FR/build-n4-module-kit/toolbelt/verify-live.sh"
  ln -s "$VL_BIN" "$FAKEBIN/verify-live"; ln -s "$LW/fake-n4call.sh" "$FAKEBIN/n4call"; ln -s "$LW/fake-mcp-n4.sh" "$FAKEBIN/mcp-n4"
  # shellcheck disable=SC2016  # why: the stub's $ names must reach go-tool.sh unexpanded
  printf '%s\n' 'go_tool_bin() { printf "%s\n" "$2" >>"$GOTOOL_LOG"; [ -z "${GOTOOL_FAIL:-}" ] || [ "$2" = verify-live ] || return 3; printf "%s/%s\n" "$FAKEBIN" "$2"; }' >"$FR/go/go-tool.sh"
  export FAKEBIN GOTOOL_LOG
  export FAKE_DIR="$BATS_TEST_TMPDIR/fake"
  mkdir -p "$FAKE_DIR"
  printf 'MyModule-rt\tAcme\t1.2.0\nother-rt\tTridium\t4.14.0.162\n' >"$FAKE_DIR/modules"
  printf 'MyModule:MyService\nMyModule:MyPoint\n' >"$FAKE_DIR/types"
  printf 'station:|slot:/Services/MyService\tMyModule:MyService\tenabled,status,fault\n' >"$FAKE_DIR/components"
  printf 'myModule\t0\t3\nother\t5\t0\n' >"$FAKE_DIR/log"
  MROOT="$BATS_TEST_TMPDIR/module-root"; mkdir -p "$MROOT"; cp "$FX/BUILD-STATE.md" "$MROOT/BUILD-STATE.md"
  export MCP_N4_USER=srv-user MCP_N4_PASSWORD=srv-secret-pass
  ARGS=(--module MyModule --module-xml "$FX/module.xml" --spec "$FX/spec.json" --station Lab=https://lab.invalid --module-root "$MROOT")
}

# the fake station saw reads only: no executed write, no batch, and every call line is a "read ..." line
only_reads() {
  [ ! -e "$FAKE_DIR/seq" ] || return 1
  [ ! -s "$FAKE_DIR/batches.jsonl" ] || return 1
  [ -s "$FAKE_DIR/calls.log" ] && ! grep -qv '^read ' "$FAKE_DIR/calls.log" || return 1
  ! grep -qE -e '--allow-writes|--write-scope|--execute' "$FAKE_DIR/server.log"
}

receipt() { grep '^live_verify:' "$MROOT/BUILD-STATE.md" | sed -E 's/^(live_verify: )[0-9TZ:-]+ /\1<ts> /'; }

@test "VL1: a healthy station is exit 0, PASS rows, an ok receipt in the module's record, and no write" {
  run "$T" "${ARGS[@]}" --n4call "$LW/fake-n4call.sh" --mcp-n4 "$LW/fake-mcp-n4.sh"
  [ "$status" -eq 0 ]
  [[ "$output" == *"  PASS connect"* ]]
  [[ "$output" == *"  PASS module: MyModule-rt 1.2.0 is loaded"* ]]
  [[ "$output" == *"  PASS types: 2 of 2 resolve"* ]]
  [[ "$output" == *"  PASS components: /Services/MyService has its 2 slots and type MyModule:MyService"* ]]
  [[ "$output" == *"  PASS log: no severe record for myModule in the last 30m"* ]]
  [ "$(receipt)" = "live_verify: <ts> Lab ok 5 checks passed" ]
  only_reads
}

@test "VL2: the launcher asks go_tool_bin for verify-live and the Go command for n4call and mcp-n4" {
  run "$T" "${ARGS[@]}"
  [ "$status" -eq 0 ]
  [ "$(sort "$GOTOOL_LOG" | tr '\n' ' ')" = "mcp-n4 n4call verify-live " ]
}

@test "VL3: a module that is not loaded is exit 1 and a fail receipt" {
  printf 'other-rt\tTridium\t4.14.0.162\n' >"$FAKE_DIR/modules"
  run "$T" "${ARGS[@]}"
  [ "$status" -eq 1 ]
  [[ "$output" == *"  FAIL module: MyModule-rt is not loaded"* ]]
  [[ "$(receipt)" == "live_verify: <ts> Lab fail module: MyModule-rt is not loaded" ]]
  only_reads
}

@test "VL4: another loaded version is exit 1, naming both and the restart" {
  printf 'MyModule-rt\tAcme\t1.1.0\n' >"$FAKE_DIR/modules"
  run "$T" "${ARGS[@]}"
  [ "$status" -eq 1 ]
  [[ "$output" == *"MyModule-rt is loaded at 1.1.0, deployed 1.2.0 (the station loads module jars at boot: restart it)"* ]]
}

@test "VL5: a type that does not resolve is exit 1 and is named" {
  printf 'MyModule:MyService\n' >"$FAKE_DIR/types"
  run "$T" "${ARGS[@]}"
  [ "$status" -eq 1 ]
  [[ "$output" == *"  FAIL types: 1 of 2 resolve; missing: MyModule:MyPoint"* ]]
}

@test "VL6: a missing component, a missing slot and a component of another type are each exit 1" {
  : >"$FAKE_DIR/components"
  run "$T" "${ARGS[@]}" --no-receipt
  [ "$status" -eq 1 ]
  [[ "$output" == *"  FAIL components: /Services/MyService: component not found"* ]]
  printf 'station:|slot:/Services/MyService\tMyModule:MyService\tenabled\n' >"$FAKE_DIR/components"
  run "$T" "${ARGS[@]}" --no-receipt
  [ "$status" -eq 1 ]
  [[ "$output" == *"  FAIL components: /Services/MyService: slot status not found"* ]]
  printf 'station:|slot:/Services/MyService\tother:Thing\tenabled,status\n' >"$FAKE_DIR/components"
  run "$T" "${ARGS[@]}" --no-receipt
  [ "$status" -eq 1 ]
  [[ "$output" == *"  FAIL components: /Services/MyService: not of type MyModule:MyService"* ]]
}

@test "VL7: a severe log record of the module's category is exit 1; another logger's is not" {
  run "$T" "${ARGS[@]}" --no-receipt
  [ "$status" -eq 0 ]
  printf 'myModule.sub\t2\t0\nother\t5\t0\n' >"$FAKE_DIR/log"
  run "$T" "${ARGS[@]}"
  [ "$status" -eq 1 ]
  [[ "$output" == *"  FAIL log: 2 severe record(s) for myModule in the last 30m (logger myModule.sub)"* ]]
}

@test "VL8: a log that cannot be read is a SKIP, not a failure" {
  FAKE_NO_LOGSERVICE=1 run "$T" "${ARGS[@]}"
  [ "$status" -eq 0 ]
  [[ "$output" == *"  SKIP log: "* ]]
  [ "$(receipt)" = "live_verify: <ts> Lab ok 4 checks passed, 1 skipped" ]
}

@test "VL9: a station that refuses the session is exit 4, with no receipt" {
  FAKE_CONNECT_FAIL=1 run --separate-stderr "$T" "${ARGS[@]}"
  [ "$status" -eq 4 ]
  [[ "$stderr" == *"verify-live: connect to Lab failed: the station refused the login"* ]]
  [ -z "$(receipt)" ]
}

@test "VL10: no station and no credentials are exit 3, and the password is never printed" {
  run "$T" --module MyModule --module-xml "$FX/module.xml"
  [ "$status" -eq 3 ]
  [[ "$output" == *"no station: give --station NAME=URL"* ]]
  run env -u MCP_N4_PASSWORD "$T" "${ARGS[@]}"
  [ "$status" -eq 3 ]
  [[ "$output" == *"no credentials: export MCP_N4_USER and MCP_N4_PASSWORD"* ]]
  run "$T" "${ARGS[@]}"
  [[ "$output" != *"srv-secret-pass"* ]]
  [ ! -e "$FAKE_DIR/server.log" ] || ! grep -q 'srv-secret-pass' "$FAKE_DIR/server.log"
}

@test "VL11: a usage error is exit 2 and starts nothing" {
  run "$T" --module MyModule --bogus
  [ "$status" -eq 2 ]
  run "$T" --module MyModule --station Lab=http://lab.invalid
  [ "$status" -eq 2 ]
  run "$T" "${ARGS[@]}" --insecure-tls
  [ "$status" -eq 2 ]
  [[ "$output" == *"--insecure-tls needs --allow-insecure-tls-credentials Lab"* ]]
  [ ! -e "$FAKE_DIR/server.log" ]
}

@test "VL12: --insecure-tls with its opt-in reaches the server command line, and a run never starts it with writes" {
  run "$T" "${ARGS[@]}" --insecure-tls --allow-insecure-tls-credentials Lab
  [ "$status" -eq 0 ]
  grep -q -e '--insecure-tls Lab --allow-insecure-tls-credentials Lab' "$FAKE_DIR/server.log"
  only_reads
}

@test "VL13: a repeat replaces the live_verify line and changes no other byte of the record" {
  run "$T" "${ARGS[@]}"
  [ "$status" -eq 0 ]
  printf 'MyModule-rt\tAcme\t1.1.0\n' >"$FAKE_DIR/modules"
  run "$T" "${ARGS[@]}"
  [ "$status" -eq 1 ]
  [ "$(grep -c '^live_verify:' "$MROOT/BUILD-STATE.md")" -eq 1 ]
  diff <(grep -v '^live_verify:' "$MROOT/BUILD-STATE.md") "$FX/BUILD-STATE.md"
}
