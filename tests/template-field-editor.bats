#!/usr/bin/env bats

@test "FE1: field editor reads and validates a local draft" {
  # Direct execution avoids counting an empty file as a passing test.
  run node --test-reporter=tap "$BATS_TEST_DIRNAME/fixtures/field-editor/field-editor.test.cjs"
  if [ "$status" -ne 0 ]; then
    printf '%s\n' "$output" >&2
    return 1
  fi
  [[ $output =~ '# pass '[1-9][0-9]* ]]
  [[ $output == *'# skipped 0'* ]]
  [[ $output == *'# todo 0'* ]]
}
