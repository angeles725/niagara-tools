#!/usr/bin/env bats
# lint-job-result-cap.bats — a job that adds one child per result with no cap WARNs (issue #1328). The rule's golden cases live in
# go/internal/lint/rules/jobresultcap; the fixtures are tests/fixtures/lint-job-result-cap.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-job-result-cap.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-job-result-cap"
  T='keeps one child per result with no cap in the class: finished jobs of one type are swept only when another job is submitted, more than three exist and the oldest finished 10 minutes ago, so a large result set stays in the heap -- add a cap constant, a maxResults slot or a break on a count, or put "// job-cap-ok: <the bound>" on the line above (types/logic-authoring.md § Job results)'
}

_row() { # <file> <line> <call>
  printf 'WARN  lint-job-result-cap  %s:%s  result-uncapped: %s in a loop of the job A %s' "$FX/$1" "$2" "$3" "$T"
}

@test "JRC-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-job-result-cap.sh [--strict] <src-root>" ]
}

@test "JRC-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "JRC1: an add per result in a loop with no cap WARNs (exit 0; exit 1 under --strict)" {
  # Mutation: JRC1 -- dropping the loop walk leaves the uncapped add clean
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row fires/A.java 6 'add(SlotPath.escape(r.name()), ...)')" ]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
}

@test "JRC2: a cap constant with a break on a count, and a loop of a fixed number of children, are clean" {
  # Mutation: JRC2 -- not reading the cap constant, the break on a count or the numeric loop bound WARNs the clean fixture
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "JRC3: a marker with a reason directly above the add is clean; a bare marker is not" {
  # Mutation: JRC3 -- accepting a marker with no reason silences the second add
  run "$L" "$FX/waived"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row waived/A.java 11 'add(SlotPath.escape(r.name()), ...)')" ]
}

@test "JRC4: a maxResults slot is a cap, and a forEach( over a result list is a loop" {
  # Mutation: JRC4 -- reading only for/while loops misses the forEach( add
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf 'class A extends BJob { void run(Context cx) { rows.forEach(r -> add(r.name(), r)); } }\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [[ "$output" == "WARN  lint-job-result-cap  $BATS_TEST_TMPDIR/src/A.java:1  result-uncapped: add(r.name(), ...) in a loop of the job A "* ]]
  printf 'class A extends BJob { Property maxResults = newProperty(0, 500, null); void run(Context cx) { rows.forEach(r -> add(r.name(), r)); } }\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" --strict "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "JRC-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-job-result-cap  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
