#!/usr/bin/env bats
# lint-tag-rule-condition.bats — a tag rule with no condition, a costly condition or an Or of too many terms WARNs (issue #1325).
# The rule's golden cases live in go/internal/lint/rules/tagrulecondition; the fixtures are tests/fixtures/lint-tag-rule-condition.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-tag-rule-condition.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-tag-rule-condition"
  W='or put "tag-rule-ok: <reason>" in a comment on the line above (types/logic.md § Ship a tag dictionary)'
  NC='the condition property defaults to BNever, so the rule implies nothing (BTagRule.java:51); set one, for example an IsType test'
}

@test "TRC-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-tag-rule-condition.sh [--strict] [--max-or <n>] <src-root>" ]
}

@test "TRC-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "TRC1: a default rule WARNs and a plain HasAncestor rule WARNs naming the scoped alternative (exit 0; exit 1 under --strict)" {
  # Mutation: TRC1 -- dropping the no-condition row or the unscoped-walk row loses a line
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [[ "${lines[0]}" == "WARN  lint-tag-rule-condition  $FX/fires/rules.palette:3  no-condition: <p n=\"bare\" t=\"td:TagRule\"> has no condition child: $NC; $W" ]]
  [[ "${lines[1]}" == "WARN  lint-tag-rule-condition  $FX/fires/rules.palette:5  unscoped-walk: <p n=\"condition\" t=\"td:HasAncestor\"> in a rule that is not scoped "*"use a scoped rule, which tests its scope first (BScopedTagRule.java:49-51); $W" ]]
  [ "${#lines[@]}" -eq 2 ]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
}

@test "TRC2: an IsType rule and a scoped HasAncestor rule are clean" {
  # Mutation: TRC2 -- treating a ScopedTagRule like a TagRule WARNs its HasAncestor condition
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "TRC3: an Or of more than --max-or terms WARNs; the flag moves the limit" {
  # Mutation: TRC3 -- ignoring --max-or changes the or-terms rows
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf '<g>\n<p n="r" t="td:ScopedTagRule"><p n="condition" t="td:Or"><p n="a" t="td:IsType"/><p n="b" t="td:IsType"/><p n="c" t="td:IsType"/></p></p>\n</g>\n' > "$BATS_TEST_TMPDIR/src/r.palette"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  run "$L" --max-or 2 "$BATS_TEST_TMPDIR/src"
  [[ "$output" == "WARN  lint-tag-rule-condition  $BATS_TEST_TMPDIR/src/r.palette:2  or-terms: <p n=\"condition\" t=\"td:Or\"> has 3 terms, more than the limit of 2 (--max-or <n>): "* ]]
}

@test "TRC4: a marker with a reason directly above the element is clean; a bare marker is not" {
  # Mutation: TRC4 -- accepting a marker with no reason silences the second rule
  run "$L" "$FX/waived"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-tag-rule-condition  $FX/waived/rules.palette:6  no-condition: <p n=\"bare2\" t=\"td:TagRule\"> has no condition child: $NC; $W" ]
}

@test "TRC-K20: a root with none of the scanned files is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-tag-rule-condition  $BATS_TEST_TMPDIR/src  no *.java, *.xml or *.palette to scan (K20: wrong path or empty scaffold)" ]
}
