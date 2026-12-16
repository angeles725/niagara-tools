#!/usr/bin/env bats
# One shared servlet seam, synthetic requests only. Missing JUnit or javac is a failure.
bats_require_minimum_version 1.5.0
load helpers/prebuild

setup_file() {
  local root
  root="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  go_tool_bin_once "$root/go" run-pure-test
}

@test "RI1: one servlet keeps concurrent responses isolated and the harness catches a swapped answer" {
  local kit="$BATS_TEST_DIRNAME/../build-n4-module-kit"
  unset NIAGARA_HOME
  run --separate-stderr bash "$kit/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all \
    "$kit/templates/request-isolation/ModuleA-rt"
  [ "$status" -eq 0 ]
  [[ "$output" == *'OK (2 tests)'* ]]
  [[ "${stderr?run --separate-stderr must set stderr}" == *'run-pure-test: 1 classes, 2 tests, 0 failures'* ]]
}
