#!/usr/bin/env bats
# kit-cite-resolve-corrected.bats — a live card that cites a corpus block holding a `> **Corrected by Bnnnn (date):**`
# note is a CORRECTED_BLOCK row (a strict finding) unless it also cites the correcting block (#1580). End to end
# through the toolbelt wrapper, against a scratch corpus.

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  R="$REPO/build-n4-module-kit/toolbelt/kit-cite-resolve.sh"
  D="$BATS_TEST_TMPDIR"
  mkdir -p "$D/research" "$D/modules" "$D/clients" "$D/memory" "$D/doc"
  printf '%s\n' '# Block 91 — old' '' 'Old claim.' '' '> **Corrected by B92 (2026-12-14):** superseded.' \
    > "$D/research/niagara-mental-model-bloque91.md"
  printf '%s\n' '# Block 92 — fix' > "$D/research/niagara-mental-model-bloque92.md"
  ROOTS=(--kit "$REPO/build-n4-module-kit" --research "$D/research" --modules "$D/modules" --clients "$D/clients" --memory "$D/memory")
}

@test "KCRC1: a cite of a corrected block is a CORRECTED_BLOCK row naming card line, blocks and date, exit 0 without --strict" {
  printf '%s\n' '# t' '' 'A claim [ev: corpus B91].' > "$D/doc/t.md"
  run bash "$R" "${ROOTS[@]}" "$D/doc/t.md"
  [ "$status" -eq 0 ]
  [[ "$output" == "$D/doc/t.md"$'\t3\tcorpus\tB91\t\tCORRECTED_BLOCK\tB91 corrected by B92 (2026-12-14), note at line 5 of '* ]]
  [[ "$output" == *"kit-cite-resolve: 1 pointers: CORRECTED_BLOCK 1"* ]]
}

@test "KCRC2: --strict turns it into a finding, exit 1" {
  printf '%s\n' '# t' '' 'A claim [ev: corpus B91].' > "$D/doc/t.md"
  run bash "$R" --strict "${ROOTS[@]}" "$D/doc/t.md"
  [ "$status" -eq 1 ]
  [[ "$output" == *"strict findings: LIVE 1, HISTORY 0"* ]]
}

@test "KCRC3: citing the correcting block on the card is clean under --strict, exit 0" {
  # Mutation: KCRC3-vacuous -- a card citing only B92 would also pass; the card cites both
  printf '%s\n' '# t' '' 'A claim [ev: corpus B91], fixed by [ev: corpus B92].' > "$D/doc/t.md"
  run bash "$R" --strict "${ROOTS[@]}" "$D/doc/t.md"
  [ "$status" -eq 0 ]
  [[ "$output" != *CORRECTED_BLOCK* ]]
  [[ "$output" == *"kit-cite-resolve: 2 pointers: RESOLVED 2"* ]]
}

@test "KCRC4: a missing research root is exit 3 naming the root, never a pass" {
  printf '%s\n' '# t' '' 'A claim [ev: corpus B91].' > "$D/doc/t.md"
  run bash "$R" --strict "${ROOTS[@]}" --research "$D/none" "$D/doc/t.md"
  [ "$status" -eq 3 ]
  [[ "$output" == *"cannot read research root $D/none"* ]]
}

@test "KCRC5: a command line with no card or an unknown flag is usage (exit 2), not the environment class (exit 3)" {
  run bash "$R" "${ROOTS[@]}"
  [ "$status" -eq 2 ]
  run bash "$R" --bogus "$D/doc/t.md"
  [ "$status" -eq 2 ]
}
