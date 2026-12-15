#!/usr/bin/env bats
# quickref — the one-page card per module kind (build-n4-module-kit/quickref/) is generated from BUILD-LOOP.md, the
# lint headers, the types/ guides and the scaffold output; `toolbelt/gen-quickref.sh --check` lists the committed cards
# that are stale (issue #1575). The drift is advisory, so no suite fails on it: ci-local WARNs. The suite in
# go/internal/quickref covers the generation; this drives the launcher end to end.

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  GEN="$REPO/build-n4-module-kit/toolbelt/gen-quickref.sh"
}

# a kit root whose sources link to the real kit and whose quickref/ is a copy the test may edit
fake_kit() {
  kit="$BATS_TEST_TMPDIR/kit"
  mkdir "$kit"
  for n in toolbelt fixtures templates types BUILD-LOOP.md; do ln -s "$REPO/build-n4-module-kit/$n" "$kit/$n"; done
  cp -R "$REPO/build-n4-module-kit/quickref" "$kit/quickref"
}

@test "QR1: the launcher checks its own kit without failing on drift; a regenerated kit is current" {
  # The drift is advisory (header): a guide change that leaves a card stale must not fail this suite, so the
  # real kit may answer 0 (current) or 1 (stale, naming the fix); anything else is a launcher fault.
  run "$GEN" --check
  [ "$status" -eq 0 ] || [ "$status" -eq 1 ]
  [[ "$output" == *"are current"* || "$output" == *"is stale"* ]]
  fake_kit
  run "$GEN" "$kit"
  [ "$status" -eq 0 ]
  run "$GEN" --check "$kit"
  [ "$status" -eq 0 ]
  [[ "$output" == *"the 9 cards under"*"are current"* ]]
}

@test "QR2: a hand-edited card is stale: --check exits 1 naming it and the fix, and rewrites nothing" {
  fake_kit
  echo "a hand edit" >> "$kit/quickref/driver.md"
  cp "$kit/quickref/driver.md" "$BATS_TEST_TMPDIR/edited.md"
  run "$GEN" --check "$kit"
  [ "$status" -eq 1 ]
  [[ "$output" == *"quickref/driver.md is stale"* ]]
  [[ "$output" == *"regenerate: bash build-n4-module-kit/toolbelt/gen-quickref.sh"* ]]
  cmp "$kit/quickref/driver.md" "$BATS_TEST_TMPDIR/edited.md"
}

@test "QR3: without --check the launcher regenerates a stale card, and the check passes again" {
  fake_kit
  echo "a hand edit" >> "$kit/quickref/driver.md"
  run "$GEN" "$kit"
  [ "$status" -eq 0 ]
  run "$GEN" --check "$kit"
  [ "$status" -eq 0 ]
}

@test "QR4: an unknown option or a second root is usage (exit 2); a kit with no BUILD-LOOP.md is environment (exit 3)" {
  run "$GEN" --bogus
  [ "$status" -eq 2 ]
  run "$GEN" "$BATS_TEST_TMPDIR" "$BATS_TEST_TMPDIR"
  [ "$status" -eq 2 ]
  run "$GEN" "$BATS_TEST_TMPDIR"
  [ "$status" -eq 3 ]
}
