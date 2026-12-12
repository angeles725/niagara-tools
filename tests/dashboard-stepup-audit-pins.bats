#!/usr/bin/env bats
# Pins for types/dashboard.md: step-up auth is not an electronic signature (what it does not record) and a
# bounded audit store rolls (capacity and export route stated in the design shard).
# [ev: issue #1210] [ev: corpus B1471 §1471.8 rows L8, L9]

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  CARD="$KIT/types/dashboard.md"
  STEPUP="$BATS_TEST_TMPDIR/stepup.txt"
  awk '/^## Critical-write step-up auth/{s=1;next} /^## /{s=0} s' "$CARD" > "$STEPUP"
}

@test "SU1: the step-up section lists what the pattern does not record" {
  [ -s "$STEPUP" ]
  for w in 'does not give' 'reason' 'full name' 'second signer' 'electronicSignature' 'not an electronic signature'; do
    grep -qF -- "$w" "$STEPUP" || { echo "missing: $w"; false; }
  done
}

@test "SU2: the step-up passage cites the e-signature doc lines and block 1471" {
  for w in 'docEsignature.txt:649' ':774' '150-162' '684-690' 'corpus B1471 §1471.5'; do
    grep -qF -- "$w" "$STEPUP" || { echo "missing: $w"; false; }
  done
}

@test "SU3: the step-up passage claims no compliance or non-compliance with a norm" {
  run grep -ciE 'non-?compliant|not compliant|is compliant|21 CFR' "$STEPUP"
  [ "$output" = "0" ]
}

@test "SU4: the audit-store paragraph says a bounded store rolls and asks for capacity and export route" {
  p="$BATS_TEST_TMPDIR/audit.txt"
  awk '/The audit trail of the in-station servlet is a history/{s=1} s&&/^## /{exit} s' "$CARD" > "$p"
  for w in 'rolls' '500 records' 'BHistoryConfig.java:386' ':415' 'corpus B410 §410.1' 'capacity' 'export route' 'design shard' 'who exports' 'how often'; do
    grep -qF -- "$w" "$p" || { echo "missing: $w"; false; }
  done
}

@test "SU5: the existing step-up rule and the history audit store are still stated" {
  # shellcheck disable=SC2016  # the backticks are the literal card text
  grep -qF 'bound to `(sessionId + user + target ORD + purpose)`' "$STEPUP"
  grep -qF 'a history is bounded by its own capacity' "$CARD"
}
