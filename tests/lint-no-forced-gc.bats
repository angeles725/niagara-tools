#!/usr/bin/env bats
# lint-no-forced-gc.bats — System.gc(), Runtime.getRuntime().gc() and Runtime.gc() in module main source WARN (issue
# #1326): a forced full collection pauses every JVM thread, the engine of a single-core controller included. A
# `// gc-ok: <reason>` comment on the line above silences one call. The rule's golden cases live in
# go/internal/lint/rules/noforcedgc; the fixtures are tests/fixtures/lint-no-forced-gc.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-no-forced-gc.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-no-forced-gc"
  W='forces a full collection that pauses every JVM thread, the engine of a single-core controller included: drop it, or put "// gc-ok: <reason>" on the line above (types/diagnostics.md § Forced garbage collection)'
}

_row() { # <file> <line> <form>
  printf 'WARN  lint-no-forced-gc  %s:%s  %s %s' "$FX/$1" "$2" "$3" "$W"
}

@test "NFG-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-no-forced-gc.sh [--strict] <src-root>" ]
}

@test "NFG-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "NFG1: each of the three forms WARNs, at its line (exit 0; exit 1 under --strict)" {
  # Mutation: NFG1 -- dropping the Runtime.gc() alternative (or the getRuntime() one) leaves that form clean
  run "$L" "$FX/forms"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row forms/A.java 3 'System.gc()')
$(_row forms/A.java 4 'Runtime.getRuntime().gc()')
$(_row forms/A.java 5 'Runtime.gc()')" ]
  run "$L" --strict "$FX/forms"
  [ "$status" -eq 1 ]
}

@test "NFG2: a call marked 'gc-ok: <reason>' on the line above is clean; a bare marker or a distant one is not" {
  # Mutation: NFG2 -- accepting a marker with no reason (or one that is not on the line above) silences the call
  run "$L" "$FX/marked"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row marked/A.java 6 'System.gc()')
$(_row marked/A.java 8 'Runtime.getRuntime().gc()')
$(_row marked/A.java 11 'Runtime.gc()')" ]
}

@test "NFG3: a call in a comment, a Javadoc, a string or a text block is clean" {
  # Mutation: NFG3 -- matching the raw line (no comment/literal blanking) WARNs the commented and string calls
  run "$L" --strict "$FX/notcode"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "NFG4: a call in test source (srcTest/, a part's test/ and build/) is clean" {
  # Mutation: NFG4 -- dropping the srcTest/test/build prune WARNs the calls in test source
  run "$L" --strict "$FX/testsrc"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "NFG-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-no-forced-gc  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
