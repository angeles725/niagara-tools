#!/usr/bin/env bats
# lint-history-id-from-name.bats — a BHistoryId built from a component's name WARNs (issue #1302). The rule's golden cases live in
# go/internal/lint/rules/historyidfromname; the fixtures are tests/fixtures/lint-history-id-from-name.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-history-id-from-name.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-history-id-from-name"
  T='an id built from a name changes with the name, and the id is the contract between stations (imports and exports key on it): store the id in a BHistoryId property, or put "// history-id-name-ok: <reason>" on the line above (types/logic-authoring.md § History identity)'
}

@test "HIN-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-history-id-from-name.sh [--strict] <src-root>" ]
}

@test "HIN-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "HIN1: an id built from getName() in a class with no BHistoryId property WARNs (exit 0; exit 1 under --strict)" {
  # Mutation: HIN1 -- dropping the name test or the concatenation test loses the row
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-history-id-from-name  $FX/fires/A.java:5  id-from-name: BHistoryId.make(\"/\" + Sys.getStation().getStationName() + \"/\" + point.getName()) builds the history id from a name; $T" ]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
}

@test "HIN2: the same call in a class that stores the id in a BHistoryId property is clean" {
  # Mutation: HIN2 -- not reading the BHistoryId property WARNs the class that stores the id
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "HIN3: a marker with a reason directly above the call is clean; a bare marker is not" {
  # Mutation: HIN3 -- accepting a marker with no reason silences the second call
  run "$L" "$FX/waived"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-history-id-from-name  $FX/waived/A.java:8  id-from-name: BHistoryId.make(\"/s/\" + point.getName()) builds the history id from a name; $T" ]
}

@test "HIN-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-history-id-from-name  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
