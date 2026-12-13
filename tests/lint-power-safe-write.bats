#!/usr/bin/env bats
# lint-power-safe-write.bats — a module write of a station file with no temp file, no sync or no atomic move WARNs (issue #1324).
# The rule's golden cases live in go/internal/lint/rules/powersafewrite; the fixtures are tests/fixtures/lint-power-safe-write.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-power-safe-write.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-power-safe-write"
  T=': a power cut during the write leaves a half-written file and the old copy is gone once the stream is open, and the recovery service records no module file -- write <name>.tmp, sync it (getFD().sync() or FileChannel.force), then move it over the target, put "// power-safe-ok: <reason>" on the line above, or declare persistence: <where> in MODULE-MAP.md (types/logic.md § Atomic file replace)'
}

@test "PSW-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-power-safe-write.sh [--strict] <src-root>" ]
}

@test "PSW-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "PSW1: an in-place write of a station file WARNs, naming the missing steps (exit 0; exit 1 under --strict)" {
  # Mutation: PSW1 -- dropping the write walk leaves the in-place write clean
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-power-safe-write  $FX/fires/A.java:6  in-place-write: new FileOutputStream( writes a station file with no temp file, no sync and no atomic move in the class$T" ]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
}

@test "PSW2: a write through a temp file, synced and moved over the target, is clean" {
  # Mutation: PSW2 -- treating a temp file alone as safe passes a write that is never synced or moved
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "PSW3: a persistence: line in MODULE-MAP.md above the source silences the write" {
  # Mutation: PSW3 -- ignoring the persistence: line WARNs a module that declares where it persists
  run "$L" --strict "$FX/declared/Mod/Mod-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "PSW4: a marker with a reason directly above the write is clean; a bare marker is not" {
  # Mutation: PSW4 -- accepting a marker with no reason silences the second write
  run "$L" "$FX/waived"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-power-safe-write  $FX/waived/A.java:9  in-place-write: new FileOutputStream( writes a station file with no temp file, no sync and no atomic move in the class$T" ]
}

@test "PSW-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-power-safe-write  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
