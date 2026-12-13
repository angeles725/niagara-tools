#!/usr/bin/env bats
# lint-failed-read-default.bats — a number-returning read helper that returns 0.0 for a missing, null, fault, down or stale input WARNs (issue
# #1260). The rule's golden cases live in go/internal/lint/rules/failedreaddefault; the fixtures are tests/fixtures/lint-failed-read-default.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-failed-read-default.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-failed-read-default"
  T=': a control decision never treats a not-ok input as a number, and 0.0 is below every positive limit and above every negative one -- return NaN or Optional.empty() and decide at the caller (hold the last good value, go to the safe state, or skip the step and say why), or put "// failed-read-ok: <reason>" on the line above (types/logic.md § Tridium rt idioms, "Degrade honestly"; BStatus.java:287-294)'
}

@test "FRD-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-failed-read-default.sh [--strict] <src-root>" ]
}

@test "FRD-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "FRD1: return 0.0 for a null or faulted status WARNs (exit 0; exit 1 under --strict)" {
  # Mutation: FRD1 -- dropping the null and fault tests leaves the return clean
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-failed-read-default  $FX/fires/A.java:5  failed-read-default: return 0.0 in a branch for s == null || s.getStatus().isFault()$T" ]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
}

@test "FRD2: return Double.NaN, and 0.0 as the sum of an empty list, are clean" {
  # Mutation: FRD2 -- reading every zero return WARNs the sum of an empty list
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "FRD3: a marker with a reason above the return is an INFO row with the reason; a bare marker WARNs" {
  # Mutation: FRD3 -- accepting a marker with no reason silences the second return
  run "$L" "$FX/waived"
  [ "$status" -eq 0 ]
  [ "${lines[0]}" = "INFO  lint-failed-read-default  $FX/waived/A.java:6  failed-read-default waived: 0.0 is the documented \"unset\" value of this threshold, and unset turns the protection off on purpose" ]
  [ "${lines[1]}" = "WARN  lint-failed-read-default  $FX/waived/A.java:8  failed-read-default: return 0.0 in a branch for s.getStatus().isFault()$T" ]
  [ "${#lines[@]}" -eq 2 ]
}

@test "FRD-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-failed-read-default  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
