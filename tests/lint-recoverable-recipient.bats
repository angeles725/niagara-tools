#!/usr/bin/env bats
# lint-recoverable-recipient.bats — in a class that extends BRecoverableRecipient, `return false` inside a catch of
# sendAlarm WARNs (issue #1238): false means "failed, no retry needed" and the alarm is dropped at once; only a
# thrown exception queues it for a retry (alarm-rt BRecoverableRecipient.java:583-587, :434-436). With
# `--target-version` below 4.15.6 a recipient that neither says it gets one retry nor keeps its own queue WARNs too.
# The rule's golden cases live in go/internal/lint/rules/recoverablerecipient; the fixtures are
# tests/fixtures/lint-recoverable-recipient.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-recoverable-recipient.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-recoverable-recipient"
  U="usage: lint-recoverable-recipient.sh [--strict] [--target-version <x.y[.z]>] <src-root>"
  W='a recoverable recipient drops the alarm at once on false and queues a retry only when sendAlarm throws; rethrow the exception, or log it and set a failure slot first (types/driver-authoring.md § 7.5.1)'
}

_ret() { # <file> <line> <class>
  printf 'WARN  lint-recoverable-recipient  %s:%s  return false in a catch of %s.sendAlarm(): %s' "$FX/$1" "$2" "$3" "$W"
}

_tgt() { # <file> <line> <class> <version>
  printf 'WARN  lint-recoverable-recipient  %s:%s  %s extends BRecoverableRecipient and the module targets %s: the 4.14.0.162 source deletes the alarm file after each disk retry whatever handleAlarm did, so a failed persistent alarm gets one retry (read from the source, not run); keep a queue of your own, or say in a comment on the class that an alarm gets one retry (types/driver-authoring.md § 7.5.1)' "$FX/$1" "$2" "$3" "$4"
}

@test "RR-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "$U" ]
  run "$L" --target-version
  [ "$status" -eq 3 ]
  [ "$output" = $'lint-recoverable-recipient: --target-version requires a value\n'"$U" ]
}

@test "RR-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "RR1: a return false in a catch of sendAlarm WARNs at that line (exit 0; 1 under --strict); another method's catch is not a row" {
  # Mutation: RR1 -- dropping the catch-block test WARNs every return false of sendAlarm; widening the method test WARNs other()
  run "$L" "$FX/rows"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_ret rows/Mail.java 10 Mail)
$(_ret rows/Mail.java 20 Hook)" ]
  run "$L" --strict "$FX/rows"
  [ "$status" -eq 1 ]
}

@test "RR2: a rethrow, a return false outside a catch and a class that is not a recoverable recipient are clean" {
  # Mutation: RR2 -- dropping the extends test WARNs NotRecipient.sendAlarm
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "RR3: --target-version below 4.15.6 WARNs a recipient with no queue and no one-retry note; 4.15.6 and above, a note and a queue are clean" {
  # Mutation: RR3 -- ignoring the version gate WARNs the recipient with no --target-version too
  run "$L" --strict "$FX/target"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  run "$L" --target-version 4.14 "$FX/target"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_tgt target/Plain.java 4 Plain 4.14)" ]
  run "$L" --strict --target-version 4.14.0.162 "$FX/target"
  [ "$status" -eq 1 ]
  [ "$output" = "$(_tgt target/Plain.java 4 Plain 4.14.0.162)" ]
  for v in 4.15 4.15.6 4.15.6.20 5.0; do
    run "$L" --strict --target-version "$v" "$FX/target"
    [ "$status" -eq 0 ]
    [ -z "$output" ]
  done
  run "$L" --target-version 4.15.5 "$FX/target"
  [ "$output" = "$(_tgt target/Plain.java 4 Plain 4.15.5)" ]
}

@test "RR4: a --target-version that is not numeric dot parts is exit 3" {
  run "$L" --target-version four "$FX/target"
  [ "$status" -eq 3 ]
  [ "$output" = "lint-recoverable-recipient: --target-version four: want numeric parts like 4.14 or 4.15.6" ]
}

@test "RR5: test source (srcTest/, a part's test/ and build/) is not read" {
  # Mutation: RR5 -- dropping the srcTest/test/build prune WARNs the recipient in test source
  run "$L" --strict "$FX/testsrc"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "RR-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-recoverable-recipient  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
