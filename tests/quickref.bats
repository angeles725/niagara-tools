#!/usr/bin/env bats
# quickref — the one-page card per module kind (build-n4-module-kit/quickref/) is generated from BUILD-LOOP.md, the
# lint headers, the types/ guides and the scaffold output; `quickref --check` fails when a committed card is stale
# (issue #1575). The suite in go/internal/quickref covers the generation; this drives the built command end to end.

setup_file() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  export QR_BIN="$BATS_FILE_TMPDIR/quickref"
  (cd "$REPO/go" && go build -o "$QR_BIN" ./cmd/quickref)
}

setup() { REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"; }

@test "QR1: the committed cards are current: --check exits 0 and names the card count" {
  run "$QR_BIN" --check "$REPO/build-n4-module-kit"
  [ "$status" -eq 0 ]
  [[ "$output" == *"the 6 cards under"*"are current"* ]]
}

@test "QR2: a hand-edited card is stale: --check exits 1 naming it and the fix, and rewrites nothing" {
  kit="$BATS_TEST_TMPDIR/kit"
  mkdir "$kit"
  for n in toolbelt fixtures templates types BUILD-LOOP.md; do ln -s "$REPO/build-n4-module-kit/$n" "$kit/$n"; done
  cp -R "$REPO/build-n4-module-kit/quickref" "$kit/quickref"
  echo "a hand edit" >> "$kit/quickref/driver.md"
  cp "$kit/quickref/driver.md" "$BATS_TEST_TMPDIR/edited.md"
  run "$QR_BIN" --check "$kit"
  [ "$status" -eq 1 ]
  [[ "$output" == *"quickref/driver.md is stale"* ]]
  [[ "$output" == *"go run ./cmd/quickref"* ]]
  cmp "$kit/quickref/driver.md" "$BATS_TEST_TMPDIR/edited.md"
}
