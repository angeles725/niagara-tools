#!/usr/bin/env bats
# lint-alarm-recipient-swallow.bats — an empty or comment-only catch inside handleAlarm, sendAlarm or doRouteAlarm of a
# custom alarm recipient FAILs (issue #1238): the stock Station recipient ends handleAlarm in an empty catch
# (alarm-rt com/tridium/alarm/BStationRecipient.java:68-78) and an alarm is lost with no trace. The rule's golden
# cases live in go/internal/lint/rules/alarmrecipientswallow; the fixtures are tests/fixtures/lint-alarm-recipient-swallow.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-alarm-recipient-swallow.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-alarm-recipient-swallow"
  W='a delivery failure is swallowed with no log line and no failure slot; log it and record it in a slot such as lastFailureCause (types/driver-authoring.md § 7.5.1)'
}

_row() { # <file> <line> <class> <method>
  printf 'FAIL  lint-alarm-recipient-swallow  %s:%s  empty catch block in %s.%s(): %s' "$FX/$1" "$2" "$3" "$4" "$W"
}

@test "ARS-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-alarm-recipient-swallow.sh [--strict] <src-root>" ]
}

@test "ARS-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "ARS1: an empty or comment-only catch in handleAlarm, sendAlarm or doRouteAlarm FAILs at the catch, exit 1" {
  # Mutation: ARS1 -- dropping the comment-only case (stripped text is not blank-tested) leaves `catch { /* ignore */ }` clean
  run "$L" "$FX/swallow"
  [ "$status" -eq 1 ]
  [ "$output" = "$(_row swallow/Device.java 8 Device sendAlarm)
$(_row swallow/Device.java 13 Device doRouteAlarm)
$(_row swallow/Device.java 20 Mail sendAlarm)
$(_row swallow/Webhook.java 8 Webhook handleAlarm)
$(_row swallow/Webhook.java 15 Child handleAlarm)" ]
}

@test "ARS2: a catch that logs and sets a failure slot is clean; an empty catch in another method or another class is clean" {
  # Mutation: ARS2 -- widening the method test to every method of the class WARNs cleanup(); dropping the extends test WARNs Other
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "ARS3: test source (srcTest/, a part's test/ and build/) is not read" {
  # Mutation: ARS3 -- dropping the srcTest/test/build prune FAILs the recipient in test source
  run "$L" "$FX/testsrc"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "ARS-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-alarm-recipient-swallow  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
