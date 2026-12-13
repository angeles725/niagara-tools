#!/usr/bin/env bats
# Pins for types/schedule-editing.md: the note exists, is routed, is linked from the two cards that touch a
# schedule write, states what the save does and does not do, and names what was not run.
# [ev: issue #1340] [ev: corpus B1490 §1490.7.2]

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  NOTE="$KIT/types/schedule-editing.md"
}

@test "SE1: the note exists and the skill decision table routes to it" {
  [ -f "$NOTE" ]
  # shellcheck disable=SC2016  # the literal text "$KIT/types/" is what SKILL.md holds
  grep -qF '$KIT/types/schedule-editing.md' "$KIT/skill/SKILL.md"
}

@test "SE2: dashboard.md and security.md link to the note" {
  grep -qF 'schedule-editing.md' "$KIT/types/dashboard.md"
  grep -qF 'schedule-editing.md' "$KIT/types/security.md"
}

@test "SE3: the note states the save shape, the skip list and the 4.14 / 4.15 split" {
  for w in getSnapshot stationSideAuditableCopyFrom outSource nextTrigger lastTrigger lastModified unrestricted \
           effectiveValue cleanupExpiredEvents METADATA '4.15.6.20' '4.15.5' 'HTML5 save' 'component set' Workbench; do
    grep -qF -- "$w" "$NOTE" || { echo "missing: $w"; false; }
  done
}

@test "SE4: the note carries the corpus block, the INFER marker and names every gap of the block as not run" {
  grep -qF '[ev: corpus B1490 §1490.3.3]' "$NOTE"
  grep -qF '[INFER]' "$NOTE"
  for g in 1 2 3 4 5 6 7 8 9 10 11 12; do
    grep -qE "B1490-G${g}([^0-9]|$)" "$NOTE" || { echo "gap G$g not named"; false; }
  done
  grep -qF 'not run' "$NOTE"
}

@test "SE5: the seven rules of a schedule write are numbered" {
  for n in 1 2 3 4 5 6 7; do grep -qE "^$n\. \*\*" "$NOTE" || { echo "rule $n missing"; false; }; done
}

@test "SE6: no client or customer name in the note" {
  run grep -niE 'honeywell|chihua(hua)|cliente' "$NOTE"
  [ "$status" -eq 1 ]
}
