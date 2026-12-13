#!/usr/bin/env bats
# lint-history-literal-name.bats — a history extension whose historyName is a literal WARNs (issue #1302), in Java, XML, bog and
# palette files. The rule's golden cases live in go/internal/lint/rules/historyliteralname; the fixtures are
# tests/fixtures/lint-history-literal-name.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-history-literal-name.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-history-literal-name"
  T='a literal historyName makes every copy collide: the second copy is enabled, faults "Duplicate history id" and records nothing; use %parent.name% or a name built from tokens, or put "history-name-ok: <reason>" in a comment on the line above (types/logic-authoring.md § History identity)'
}

@test "HLN-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-history-literal-name.sh [--strict] <src-root>" ]
}

@test "HLN-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "HLN1: BFormat.make(\"Boiler\") and a palette line with a literal historyName WARN (exit 0; exit 1 under --strict)" {
  # Mutation: HLN1 -- dropping the % test or the palette pass loses a row
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-history-literal-name  $FX/fires/A.java:6  literal-name: setHistoryName(BFormat.make(\"Boiler\")) sets the literal historyName \"Boiler\"; $T
WARN  lint-history-literal-name  $FX/fires/pal.palette:3  literal-name: <p name=\"historyName\"> holds the literal \"Boiler\"; $T" ]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
}

@test "HLN2: %parent.name% and %parent.parent.name%_%parent.name% are clean in Java and in a palette" {
  # Mutation: HLN2 -- warning on any historyName WARNs the token patterns
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "HLN3: a marker with a reason directly above the line is clean; a bare marker is not" {
  # Mutation: HLN3 -- accepting a marker with no reason silences the second call
  run "$L" "$FX/waived"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-history-literal-name  $FX/waived/A.java:8  literal-name: setHistoryName(BFormat.make(\"Pump\")) sets the literal historyName \"Pump\"; $T" ]
}

@test "HLN-K20: a root with none of the scanned files is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-history-literal-name  $BATS_TEST_TMPDIR/src  no *.java, *.xml, *.bog or *.palette to scan (K20: wrong path or empty scaffold)" ]
}
