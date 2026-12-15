#!/usr/bin/env bats
# lint-unbounded-thread.bats — a `new Thread(` or an unbounded Executors factory in main sources WARNs (issue #1549). The rule's
# golden cases live in go/internal/lint/rules/unboundedthread; the fixtures are tests/fixtures/lint-unbounded-thread.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-unbounded-thread.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-unbounded-thread"
}

@test "UT-tool: the wrapper exists and is executable (a missing tool fails, never skips)" {
  [ -x "$L" ]
}

@test "UT-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-unbounded-thread.sh [--strict] <src-root>" ]
}

@test "UT-fixture: the MinimalPan -rt sources and the background-worker scaffold are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  run "$L" --strict "$KIT/templates/background-worker"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "UT1: a new Thread( WARNs (exit 0; exit 1 under --strict); a bounded executor and a reasoned marker are clean" {
  # Mutation: UT1 -- dropping the new-Thread test leaves the fires fixture clean
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [[ "$output" == "WARN  lint-unbounded-thread  $FX/fires/A.java:3  new Thread(...) starts a thread that nothing bounds"* ]]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "UT2: the three unbounded Executors factories WARN, newScheduledThreadPool and a factory object do not" {
  # Mutation: UT2 -- reading every Executors method WARNs the scheduled pool and the thread factory
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf 'class A {\n Object a = Executors.newCachedThreadPool();\n Object b = Executors.newFixedThreadPool(2);\n Object c = Executors.newSingleThreadExecutor();\n Object d = Executors.newScheduledThreadPool(1);\n Object e = Executors.defaultThreadFactory();\n}\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ "$(grep -c '^WARN  lint-unbounded-thread' <<<"$output")" -eq 3 ]
  [[ "$output" == *"A.java:2  Executors.newCachedThreadPool()"* ]]
  [[ "$output" == *"A.java:3  Executors.newFixedThreadPool()"* ]]
  [[ "$output" == *"A.java:4  Executors.newSingleThreadExecutor()"* ]]
}

@test "UT3: a marker with no reason does not waive the row" {
  # Mutation: UT3 -- accepting a marker with no reason silences the row
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf 'class A {\n // unbounded-thread-ok:\n Object a = new Thread(r);\n}\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" --strict "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 1 ]
  [[ "$output" == "WARN  lint-unbounded-thread  $BATS_TEST_TMPDIR/src/A.java:3  new Thread(...)"* ]]
}

@test "UT-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-unbounded-thread  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
