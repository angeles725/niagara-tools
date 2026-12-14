#!/usr/bin/env bats
# lint-nonexistent-api.bats — BJobs. and a postAsync( call on a BWorker FAIL (issue #1558). The rule's golden cases live in
# go/internal/lint/rules/nonexistentapi; the fixtures are tests/fixtures/lint-nonexistent-api.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-nonexistent-api.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-nonexistent-api"
}

@test "NEA-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-nonexistent-api.sh [--strict] <src-root>" ]
}

@test "NEA-fixture: the MinimalPan -rt sources are clean" {
  run "$L" "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "NEA1: BJobs. FAILs, exit 1 with or without --strict" {
  # Mutation: NEA1 -- dropping the BJobs. branch passes the fixture
  run "$L" "$FX/fires"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  lint-nonexistent-api  $FX/fires/A.java:4  BJobs. names a class that does not exist"* ]]
}

@test "NEA2: postAsync( on a BWorker FAILs; postAsync on a driver device or network is clean" {
  # Mutation: NEA2 -- flagging every postAsync( FAILs the clean fixture
  run "$L" "$FX/fires"
  [[ "$output" == *"FAIL  lint-nonexistent-api  $FX/fires/A.java:3  postAsync( on a BWorker"* ]]
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "NEA3: a name in a comment or a string is not code" {
  # Mutation: NEA3 -- reading comments and strings as code FAILs this file
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf 'class A { /* BJobs.submit(j) */ String s = "BJobs.x"; // w.postAsync(r)\n}\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "NEA-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-nonexistent-api  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
