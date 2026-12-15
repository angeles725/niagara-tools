#!/usr/bin/env bats
# scaffold-module --type dashboard: the poll store ends a lost session once (issue #1362; types/dashboard.md § Poll loop
# reliability). The node spec ships with the module; every case here runs it on a fresh scaffold (SKIP without node).
# Shared setup (the Go binary, KIT, SC, OUT): tests/lib/scaffold-setup.bash.

load lib/scaffold-setup

# session_scaffold: scaffold ColdBox (vendor Acme) as a dashboard; UX, RC and SPEC name its -ux paths.
session_scaffold() {
  run "$SC" ColdBox "$OUT/dash" --type dashboard --vendor Acme
  [ "$status" -eq 0 ]
  UX="$OUT/dash/ColdBox/ColdBox/ColdBox-ux"
  RC="$UX/src/rc"
  SPEC="$UX/srcTest/rc/spec/ColdBoxSessionSpec.js"
  command -v node >/dev/null 2>&1 || { echo "no node on PATH (the CI bats job installs node)"; false; }
}

@test "TC-SES1: a fresh dashboard ships a session spec that passes: a login HTML answer stops the poller after one failure, with one message and one go-to-login" {
  session_scaffold
  run node "$SPEC"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == "session: 5 case(s) OK" ]]
}

@test "TC-SES2: the spec fails when the store keeps polling after the session ended (named mutation: endSession does not halt the loop)" {
  session_scaffold
  sed -i 's/^      halt();$//' "$RC/js/store.js"
  run node "$SPEC"
  [ "$status" -eq 1 ]
  [[ "$output" == *"a read is still scheduled after the session ended"* ]]
}

@test "TC-SES3: the spec fails when endSession is not a latch (named mutation: no ended test)" {
  session_scaffold
  sed -i '0,/if (ended) { return; }/s///' "$RC/js/store.js"
  run node "$SPEC"
  [ "$status" -eq 1 ]
  [[ "$output" == *"endSession is not a latch"* ]]
}

@test "TC-SES4: the spec fails when the fetch helper reads login HTML as data (named mutation: no redirected / text/html test)" {
  session_scaffold
  sed -i '/session-ended\|sessionEnded()/{/function/!d}' "$RC/js/services/api.js"
  run node "$SPEC"
  [ "$status" -eq 1 ]
  [[ "$output" == *"login HTML"* ]]
}

@test "TC-SES5: the module map lists the session spec, and lint-module-map, rc-scan and lint-spa-poll-no-recovery stay clean on the fresh dashboard" {
  session_scaffold
  mkdir -p "$OUT/dash/ColdBox/.git"
  run "$KIT/toolbelt/lint-module-map.sh" "$OUT/dash/ColdBox/ColdBox"
  [ "$status" -eq 0 ] && [ -z "$output" ] || { echo "$output"; false; }
  grep -q 'ColdBoxSessionSpec.js' "$OUT/dash/ColdBox/ColdBox/MODULE-MAP.md"
  run "$KIT/toolbelt/rc-scan.sh" "$UX"
  [ "$status" -eq 0 ] && [ -z "$output" ] || { echo "$output"; false; }
  run "$KIT/toolbelt/lint-spa-poll-no-recovery.sh" "$UX" --strict
  [ "$status" -eq 0 ] || { echo "$output"; false; }
}
