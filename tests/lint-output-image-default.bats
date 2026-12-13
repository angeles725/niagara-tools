#!/usr/bin/env bats
# lint-output-image-default.bats — an output image that starts at a constant and is sent whole from a timer or a thread WARNs (issue #1249).
# The rule's golden cases live in go/internal/lint/rules/outputimagedefault; the fixtures are tests/fixtures/lint-output-image-default.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-output-image-default.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-output-image-default"
  T=': after a restart a channel nobody wrote yet goes out as OFF or 0 V, and a device command is made without any command (the stock NRIO driver does it, BNrio16Module.java:906-907, :718-735) -- seed the image from the device or mark each channel unknown, never zero, and test the mark before the send, or put "// output-image-ok: <reason>" on the line above (types/driver-authoring.md § 4)'
}

@test "OID-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-output-image-default.sh [--strict] <src-root>" ]
}

@test "OID-fixture: the MinimalDriver -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalDriver/MinimalDriver/MinimalDriver-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "OID1: a constant-initialised image sent whole from a ticket handler WARNs (exit 0; exit 1 under --strict)" {
  # Mutation: OID1 -- dropping the callback pass leaves a periodic send of a zero image clean
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-output-image-default  $FX/fires/BOutModule.java:5  output-image-default: field image is initialised to a constant and sent whole at line 16, from a ticket handler (Clock.schedulePeriodically names flush), with no per-channel written mark tested before the send$T" ]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
}

@test "OID2: the same class with a written[] mask tested before the send is clean" {
  # Mutation: OID2 -- ignoring the written-mark test WARNs the image that tests a written[] mask
  run "$L" --strict "$FX/marked"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "OID3: an image seeded from the device at start, and a class with no periodic send, are clean" {
  # Mutation: OID3 -- ignoring an assignment of the field WARNs the image that is seeded at start
  run "$L" --strict "$FX/seeded"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  run "$L" --strict "$FX/noperiodic"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "OID4: a marker with a reason above the field is clean; a bare marker is not" {
  # Mutation: OID4 -- accepting a marker with no reason silences the second field
  run "$L" "$FX/waived"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-output-image-default  $FX/waived/BOutModule.java:8  output-image-default: field b is initialised to a constant and sent whole at line 18, from a ticket handler (Clock.schedulePeriodically names flush), with no per-channel written mark tested before the send$T" ]
}

@test "OID-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-output-image-default  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
