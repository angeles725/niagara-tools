#!/usr/bin/env bats
# lint-setter-action.bats — an action used as a setter, and a boolean command property that code sets back to false, WARN (issue #1267). The
# rule's golden cases live in go/internal/lint/rules/setteraction; the fixtures are tests/fixtures/lint-setter-action.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-setter-action.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-setter-action"
  TA=' is one slot assignment: a set of a value already stored changes nothing (no changed(), no link, no audit row), and a state sent as an action leaves nothing to save, link or show -- make it a property (OPERATOR, with facets), or put "// setter-action-ok: <reason>" on the line above (types/actions.md § Property, action or topic)'
  TB=': a command property treated as a pulse is two writes, two change events and two audit rows, and it can be saved or linked as true -- make it an action (CONFIRM_REQUIRED where it applies), or put "// setter-action-ok: <reason>" on the line above (types/actions.md § Property, action or topic)'
}

@test "SA-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-setter-action.sh [--strict] <src-root>" ]
}

@test "SA-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SA1: setThreshold with a one-assignment handler WARNs (a); the same class sets go back to false (b); exit 1 under --strict" {
  # Mutation: SA1 -- reading a handler of two or more statements as a setter WARNs the reset action
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [ "${lines[0]}" = "WARN  lint-setter-action  $FX/fires/BSetter.java:7  setter-action: action \"setThreshold\", handler doSetThreshold()$TA" ]
  [ "${lines[1]}" = "WARN  lint-setter-action  $FX/fires/BSetter.java:17  pulse-property: changed() sets go back to false with setGo(false)$TB" ]
  [ "${#lines[@]}" -eq 2 ]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
}

@test "SA3: a reset action that clears counters, and a branch that sets another property, are clean" {
  # Mutation: SA3 -- reading a set to true, or a set of another property, as a pulse WARNs the clean branch
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SA2: a HIDDEN setter action is clean" {
  # Mutation: SA2 -- dropping the HIDDEN test WARNs a hidden setter action
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf '@NiagaraAction(name = "setA", parameterType = "BDouble", flags = Flags.HIDDEN)\nclass A extends BComponent {\n  public void doSetA(BDouble v) { setA(v.getDouble()); }\n}\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" --strict "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SA4: a marker with a reason above the handler is clean; a bare marker is not" {
  # Mutation: SA4 -- accepting a marker with no reason silences the second row
  run "$L" "$FX/waived"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-setter-action  $FX/waived/BWaived.java:11  setter-action: action \"setB\", handler doSetB()$TA" ]
}

@test "SA-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-setter-action  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
