#!/usr/bin/env bats
# lint-read-unsubscribed.bats — a readUnsubscribed that polls or sends and never unregisters WARNs (issue #1558). The rule's golden
# cases live in go/internal/lint/rules/readunsubscribed; the fixtures are tests/fixtures/lint-read-unsubscribed.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-read-unsubscribed.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-read-unsubscribed"
}

@test "RU-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-read-unsubscribed.sh [--strict] <src-root>" ]
}

@test "RU-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "RU1: a send in readUnsubscribed with no unregister WARNs (exit 0; exit 1 under --strict); an unsubscribe is clean" {
  # Mutation: RU1 -- dropping the unregister test WARNs the clean fixture
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [[ "$output" == "WARN  lint-read-unsubscribed  $FX/fires/A.java:3  send() call in readUnsubscribed and no unregister"* ]]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "RU2: a poll made by a helper of the class is read" {
  # Mutation: RU2 -- not following the helpers misses the poll
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf 'class A {\n void readUnsubscribed(Context cx) { again(); }\n void again() { doPoll(); }\n}\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [[ "$output" == "WARN  lint-read-unsubscribed  $BATS_TEST_TMPDIR/src/A.java:2  doPoll() call in readUnsubscribed"* ]]
}

@test "RU3: a marker with a reason directly above the call waives it; a bare marker does not" {
  # Mutation: RU3 -- accepting a marker with no reason silences the second file
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf 'class A {\n void readUnsubscribed(Context cx) {\n  // read-unsubscribed-ok: one last read latches the value\n  doPoll();\n }\n}\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" --strict "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  printf 'class A {\n void readUnsubscribed(Context cx) {\n  // read-unsubscribed-ok:\n  doPoll();\n }\n}\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" --strict "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 1 ]
}

@test "RU-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-read-unsubscribed  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
