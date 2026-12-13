#!/usr/bin/env bats
# ws-placement-template.bats — the pure tests of templates/ws-placement run through toolbelt/run-pure-test.sh: WsGridTest (the grid) and
# WsRelayoutTest (the collision-checked relayout of existing nodes, issue #1353). Skipped locally when JUnit is not in ~/.gradle; in CI a
# missing pre-fetch is a failure, as in run-pure-test.bats.

setup_file() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime via ROOT
  . "$ROOT/go/go-tool.sh"
  go_tool_bin "$ROOT/go" run-pure-test >/dev/null
}

setup() {
  unset NIAGARA_HOME
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  if ! find "$HOME/.gradle" -name 'junit-4.13.2.jar' 2>/dev/null | grep -q .; then
    if [ -n "${CI:-}" ]; then
      echo "CI: junit-4.13.2.jar not in ~/.gradle — ci.yml pre-fetch step is required" >&2
      false
    else
      skip "junit-4.13.2 not in ~/.gradle cache (run one gradle build to fetch it)"
    fi
  fi
}

@test "WR1: WsGridTest passes on the template" {
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" "$KIT/templates/ws-placement" com.angeles.wsplacement.WsGridTest
  [ "$status" -eq 0 ]
  [[ "$output" == *"OK ("* ]]
}

@test "WR2: WsRelayoutTest passes on the template: no overlap, a hand-placed block stays, a second run moves 0, foreign nodes only occupy" {
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" "$KIT/templates/ws-placement" com.angeles.wsplacement.WsRelayoutTest
  [ "$status" -eq 0 ]
  [[ "$output" == *"OK (9 tests)"* ]]
}

@test "WR3: the template sources have no WARN under lint-ws-placement --strict" {
  run "$KIT/toolbelt/lint-ws-placement.sh" --strict "$KIT/templates/ws-placement"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}
