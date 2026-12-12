#!/usr/bin/env bats
# lint-edge-seed.bats — a boolean field that is the memory of an edge test (`x && !lastX`, `!x && lastX`, `x != lastX`)
# in changed(), onExecute(), execute() or a method they call, with no started(), descendantsStarted() or atSteadyState()
# assigning it, WARNs (issue #1243): the field starts false on every run, so with the input already
# true the first execution sees an edge that never happened. Tridium's counter, one-shot and latch do this
# (kitControl BCounter.java:294-297, :352-359, :409-412). The rule's golden cases live in
# go/internal/lint/rules/edgeseed; the fixtures are tests/fixtures/lint-edge-seed.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-edge-seed.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-edge-seed"
  MID=' and no started(), descendantsStarted() or atSteadyState() assigns it: '
  FIX='; seed the field at start or state in the design that the edge is wanted (types/logic.md § LC11)'
}

_row() { # <file> <line> <field> <kind> <method> <effect>
  printf 'WARN  lint-edge-seed  %s:%s  %s is the memory of %s test in %s()%s%s%s' "$FX/$1" "$2" "$3" "$4" "$5" "$MID" "$6" "$FIX"
}

@test "ES-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-edge-seed.sh [--strict] <src-root>" ]
}

@test "ES-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "ES1: the counter shape (field, edge test, empty started()) WARNs at the edge test (exit 0; 1 under --strict)" {
  # Mutation: ES1 -- dropping the 'a rising-edge' alternative (x && !F) leaves the counter shape clean
  run "$L" "$FX/counter"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row counter/Counter.java 9 lastIn 'a rising-edge' changed 'after a restart with the input true this fires once')" ]
  run "$L" --strict "$FX/counter"
  [ "$status" -eq 1 ]
}

@test "ES2: the falling-edge and the != forms, a this. field, and a test in a method that onExecute() calls WARN; a method nothing calls does not" {
  # Mutation: ES2 -- reading only the entry methods (not their callees) misses Helper.step(); reading every method WARNs unused()
  run "$L" "$FX/edge"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row edge/Forms.java 5 last1 'a falling-edge' changed 'after a restart with the input true the first falling edge is missed')
$(_row edge/Forms.java 7 last2 'an edge' changed 'after a restart with the input true this fires once')
$(_row edge/Forms.java 9 last4 'a rising-edge' changed 'after a restart with the input true this fires once')
$(_row edge/Helper.java 6 lastNow 'a rising-edge' step 'after a restart with the input true this fires once')" ]
}

@test "ES3: a field seeded in started(), atSteadyState() or descendantsStarted(), a numeric memory, a slot, a never-assigned field, another method and a comment are clean" {
  # Mutation: ES3 -- ignoring the seed methods WARNs Seeded, Steady and Desc; matching comments WARNs Quoted
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "ES4: a waiver with a reason above the field is an ADVISORY row that prints it and never fails; a bare marker waives nothing" {
  # Mutation: ES4 -- accepting a marker with no reason waives Bare; counting the ADVISORY row toward --strict fails the run
  run "$L" "$FX/waived"
  [ "$status" -eq 0 ]
  [ "$output" = "ADVISORY  lint-edge-seed  $FX/waived/Waived.java:5  waived (the edge on a restart is wanted: the command is re-sent): lastIn is the memory of a rising-edge test in changed() (types/logic.md § LC11)
$(_row waived/Waived.java 14 lastIn 'a rising-edge' changed 'after a restart with the input true this fires once')" ]
}

@test "ES5: test source (srcTest/, a part's test/ and build/) is not read" {
  # Mutation: ES5 -- dropping the srcTest/test/build prune WARNs the component in test source
  run "$L" --strict "$FX/testsrc"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "ES-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-edge-seed  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
