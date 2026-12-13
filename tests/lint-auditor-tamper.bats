#!/usr/bin/env bats
# lint-auditor-tamper.bats — a reference to Sys.setAuditor, Nre.auditor or Nre.setSecurityAuditor in main source FAILs
# (issue #1209). The rule's golden cases live in go/internal/lint/rules/auditortamper; the fixtures are
# tests/fixtures/lint-auditor-tamper.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-auditor-tamper.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-auditor-tamper"
}

@test "AT-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-auditor-tamper.sh [--strict] <src-root>" ]
}

@test "AT-fixture: the MinimalPan -rt sources are clean" {
  run "$L" "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "AT1: a reference to each of the three names FAILs at its line, exit 1 with or without --strict" {
  run "$L" "$FX/fires"
  [ "$status" -eq 1 ]
  [ "$(printf '%s\n' "$output" | grep -c '^FAIL  lint-auditor-tamper  ')" -eq 3 ]
  [[ "$output" == *"$FX/fires/A.java:5  Sys.setAuditor( removes or replaces the station auditor"* ]]
  [[ "$output" == *"$FX/fires/A.java:6  Nre.auditor is the station auditor itself, a public static field"* ]]
  [[ "$output" == *"$FX/fires/A.java:7  Nre.setSecurityAuditor( replaces the security auditor"* ]]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
}

@test "AT2: a string or a comment that merely contains the name, another receiver and getAuditor are clean" {
  # Mutation: AT1 -- reading comments and strings as code FAILs a Javadoc that names the setter
  # Mutation: AT2 -- dropping Nre.auditor or Nre.setSecurityAuditor from the names passes a module that removes the security auditor
  run "$L" "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "AT3: srcTest/ and a part's test/ are not read (a test may seed its own auditor)" {
  # Mutation: AT3 -- reading srcTest/ and a part's test/ FAILs a test that seeds its own auditor
  mkdir -p "$BATS_TEST_TMPDIR/src/srcTest" "$BATS_TEST_TMPDIR/src/M-rt/test"
  printf 'class A { }\n' > "$BATS_TEST_TMPDIR/src/A.java"
  printf 'class T { void f() { Sys.setAuditor(a); } }\n' > "$BATS_TEST_TMPDIR/src/srcTest/T.java"
  printf 'class U { void f() { Nre.auditor = a; } }\n' > "$BATS_TEST_TMPDIR/src/M-rt/test/U.java"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "AT-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-auditor-tamper  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
