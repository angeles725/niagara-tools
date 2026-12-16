#!/usr/bin/env bats
# ws-placement-template.bats — the pure tests of templates/ws-placement run through toolbelt/run-pure-test.sh: WsGridTest (the grid) and
# WsRelayoutTest (the collision-checked relayout of existing nodes, issue #1353). Skipped locally when JUnit is not in ~/.gradle; in CI a
# missing pre-fetch is a failure, as in run-pure-test.bats.

load helpers/prebuild

setup_file() {
  ROOT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime via ROOT
  . "$ROOT/go/go-tool.sh"
  go_tool_bin_once "$ROOT/go" run-pure-test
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

@test "WR1: WsGridTest passes on its one source, templates/kit-common (#1548 item 8)" {
  [ ! -e "$KIT/templates/ws-placement/src/com/angeles/wsplacement/WsGrid.java" ] || { echo "a second WsGrid copy"; false; }
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" \
    "$KIT/templates/kit-common/kitCommon/kitCommon-rt" com.example.kitCommon.model.WsGridTest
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

@test "WR4: WsRelayoutRunTest passes on the template: set-only moves keep the links, a second run moves 0, a failed move is a warning" {
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" "$KIT/templates/ws-placement" com.angeles.wsplacement.WsRelayoutRunTest
  [ "$status" -eq 0 ]
  [[ "$output" == *"OK (5 tests)"* ]]
}

@test "WR5: the Baja adapter and the station test of the template compile against an installation (skipped without WS_TEMPLATE_N4_HOME)" {
  home="${WS_TEMPLATE_N4_HOME:-}"
  [ -n "$home" ] && [ -f "$home/modules/baja.jar" ] || skip "WS_TEMPLATE_N4_HOME is not set to an installation"
  nre="$(find "$home" -maxdepth 3 -name nre.jar | head -n 1)"
  testng="$(find "$HOME/.gradle" -name 'testng-*.jar' 2>/dev/null | head -n 1)"
  [ -n "$nre" ] && [ -n "$testng" ] || skip "nre.jar or a testng jar was not found"
  T="$KIT/templates/ws-placement"
  # JDK 8 requires an existing destination directory for -d.
  mkdir -p "$BATS_TEST_TMPDIR/out"
  run javac -encoding UTF-8 -proc:none -d "$BATS_TEST_TMPDIR/out" \
    -cp "$home/modules/baja.jar:$home/modules/test-wb.jar:$nre:$testng" \
    "$KIT/templates/kit-common/kitCommon/kitCommon-rt/src/com/example/kitCommon/model/WsGrid.java" \
    "$T"/src/com/angeles/wsplacement/*.java "$T/station-test/BWsRelayoutLinkTest.java" \
    "$KIT/templates/station-test/srcTest/test/com/example/ModuleA/BModuleAStationTestBase.java"
  [ "$status" -eq 0 ]
}
