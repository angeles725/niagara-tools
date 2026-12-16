#!/usr/bin/env bats

@test "VW1: visible widget releases subscriptions and preserves edits" {
  # Direct execution avoids counting an empty file as a passing test.
  run node --test-reporter=tap "$BATS_TEST_DIRNAME/fixtures/visible-widget/visible-widget.test.cjs"
  if [ "$status" -ne 0 ]; then
    printf '%s\n' "$output" >&2
    return 1
  fi
  [[ $output =~ '# pass '[1-9][0-9]* ]]
  [[ $output == *'# skipped 0'* ]]
  [[ $output == *'# todo 0'* ]]
}
