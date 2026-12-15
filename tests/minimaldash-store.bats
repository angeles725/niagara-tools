#!/usr/bin/env bats
# The MinimalDash fixture's poll obeys the kit's own poll rules (#1563): self-scheduled setTimeout, one read in
# flight, paused while the page is hidden (types/dashboard.md Poll loop reliability; frontend-standard.md § 5).
# The scaffold copies this tree, so a scaffolded dashboard starts compliant.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  STORE="$KIT/fixtures/MinimalDash/MinimalDash/MinimalDash-ux/src/rc/js/store.js"
}

@test "SP1: the fixture store self-schedules, never overlaps, pauses while hidden (fake clock + document)" {
  command -v node >/dev/null   # node is a kit prerequisite (PREREQS.md); a host without it fails here, never skips
  run node "$BATS_TEST_DIRNAME/fixtures/minimaldash-store/poll-behavior.js" "$STORE"
  [ "$status" -eq 0 ]
  [[ "$output" != *"FAIL"* ]]
  [[ "$output" == *"setInterval is never used: ok"* ]]
}

@test "SP2: rc-scan finds no setinterval-async row in the fixture, and the store has no setInterval call" {
  run "$KIT/toolbelt/rc-scan.sh" "$KIT/fixtures/MinimalDash" --strict
  [ "$status" -eq 0 ]
  [[ "$output" != *"setinterval-async"* ]]
  run grep -n 'setInterval(' "$STORE"
  [ "$status" -eq 1 ]
}
