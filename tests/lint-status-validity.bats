#!/usr/bin/env bats
# lint-status-validity.bats — a hand-written validity test that leaves out down and stale (isFault || isNull), and
# getStatus().isOk() used to decide whether a value counts, WARN (issue #1259). The rule's golden cases live in
# go/internal/lint/rules/statusvalidity; the fixtures are tests/fixtures/lint-status-validity.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-status-validity.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-status-validity"
  W=' or put "// status-ok: <reason>" on the line above (types/logic.md § status validity)'
}

_r1() { # <file> <line> <receiver>
  printf 'WARN  lint-status-validity  %s:%s  condition tests isFault() and isNull() of %s but none of isDown(), isStale() or isDisabled(): a down, stale or disabled value passes as live; use !getStatus().isValid(),%s' "$FX/$1" "$2" "$3" "$W"
}

_r2() { # <file> <line> <receiver> <how>
  printf 'WARN  lint-status-validity  %s:%s  isOk() of %s decides whether a value counts (%s): isOk() is bits == 0, so an alarm or an overridden value makes it false and a good value is dropped; gate on isValid(),%s' "$FX/$1" "$2" "$3" "$4" "$W"
}

@test "SV-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-status-validity.sh [--strict] <src-root>" ]
}

@test "SV-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SV1: isFault() || isNull() of one status WARNs, isOk() assigned to ok or tested in an if that skips WARNs (exit 0; exit 1 under --strict)" {
  # Mutation: SV1 -- reading isFault() and isNull() of different receivers WARNs two unrelated tests
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_r1 fires/A.java 5 'sn.getStatus()')
$(_r2 fires/A.java 9 'tr.getStatus()' 'assigned to ok')
$(_r2 fires/A.java 14 'tr.getStatus()' 'an if that skips')
$(_r2 fires/A.java 15 st 'an if that skips')" ]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
}

@test "SV2: !isValid(), the complete test, unrelated tests, a log call and an assertion are clean" {
  # Mutation: SV2 -- not looking for isDown(), isStale() or isDisabled() WARNs the complete hand-written test
  # Mutation: SV3 -- reading every isOk() WARNs a log call and a receiver that is no status
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SV3: an isOk() on a receiver that is neither a getStatus() chain nor a BStatus is not read" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf 'class A { void f(Thing t) { boolean ok = t.isOk(); if (!t.isOk()) return; } }\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" --strict "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SV4: a row marked 'status-ok: <reason>' above it is clean; a bare marker is not" {
  # Mutation: SV4 -- accepting a marker with no reason, or one that is not directly above, silences the row
  run "$L" "$FX/waived"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_r1 waived/A.java 11 'sn.getStatus()')" ]
}

@test "SV5: an -rt part is read; a -wb or -se part and srcTest/ are not" {
  # Mutation: SV5 -- reading srcTest/ and the -wb and -se parts WARNs a test assertion and workbench code
  run "$L" "$FX/parts"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_r1 parts/M-rt/src/B.java 2 s)" ]
  mkdir -p "$BATS_TEST_TMPDIR/src/srcTest"
  printf 'class T { void t() { boolean ok = c.getStatus().isOk(); if (!ok) return; } }\n' > "$BATS_TEST_TMPDIR/src/srcTest/T.java"
  printf 'class A { }\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" --strict "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SV-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-status-validity  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
