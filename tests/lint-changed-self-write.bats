#!/usr/bin/env bats
# lint-changed-self-write.bats — a changed() branch that writes back the property it tests, with no comparison against the
# current value, WARNs (issue #1269): changed() runs on the stack of the set, so the write calls it again until the stack
# overflows. The rule's golden cases live in go/internal/lint/rules/changedselfwrite; the fixtures are
# tests/fixtures/lint-changed-self-write.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-changed-self-write.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-changed-self-write"
  T=': changed() runs on the stack of the set that wrote it, so an unguarded write that reaches this branch again calls changed() until the stack overflows (an Error: catch (Exception) does not stop it); compare with the current value first, or put "// self-write-ok: <reason>" on the line above (types/logic.md § changed() self-write)'
}

_row() { # <file> <line> <branch prop> <written prop> <call> <getter> [extra]
  printf 'WARN  lint-changed-self-write  %s:%s  A.changed() branch for %s writes %s through %s with no comparison against %s() before it%s%s' "$FX/$1" "$2" "$3" "$4" "$5" "$6" "${7:-}" "$T"
}

@test "CSW-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-changed-self-write.sh [--strict] <src-root>" ]
}

@test "CSW-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "CSW1: an unguarded self-write, one through a helper and two branches that write each other WARN (exit 0; exit 1 under --strict)" {
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row fires/A.java 6 setpoint setpoint 'setSetpoint()' getSetpoint)
$(_row fires/A.java 9 limit limit 'relimit() -> set(limit, ...)' getLimit)
$(_row fires/A.java 12 lo hi 'setHi()' getHi '; the branch for hi writes lo back')
$(_row fires/A.java 14 hi lo 'setLo()' getLo '; the branch for lo writes hi back')" ]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
}

@test "CSW2: a write guarded by a comparison with the current value, and a write of another property, are clean" {
  # Mutation: CSW2 -- dropping the guard test WARNs a clamp that compares with the current value first
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "CSW3: a write marked 'self-write-ok: <reason>' above it is clean; a bare marker is not" {
  # Mutation: CSW3 -- accepting a marker with no reason, or one that is not directly above, silences the write
  run "$L" "$FX/waived"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row waived/A.java 9 setpoint setpoint 'setSetpoint()' getSetpoint)" ]
}

@test "CSW4: a changed() with no Property parameter is no callback" {
  # Mutation: CSW4 -- dropping the Property-parameter test reads a changed() of another meaning
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf 'class A { void changed(Foo f) { if (f == a) { setA(1); } } }\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" --strict "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "CSW-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-changed-self-write  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
