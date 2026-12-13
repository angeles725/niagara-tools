#!/usr/bin/env bats
# scaffold-module --type driver: the network type keeps message counters as slots (issue #1247, block 1480 K3).
# Shared setup (the Go binary, KIT, SC, OUT): tests/lib/scaffold-setup.bash.

load lib/scaffold-setup

@test "TC-DRV-CNT1: the emitted network has messagesSent, messagesTimedOut and lastTimeoutDevice, READONLY | TRANSIENT, and send() counts them" {
  # Named mutations: drop Flags.TRANSIENT from a slot -> the counter is saved with the station and this fails;
  # drop the catch in send() -> a timeout is never counted and this fails.
  run "$SC" AcmeLink "$OUT" --type driver --vendor Example
  [ "$status" -eq 0 ]
  N="$OUT/AcmeLink/AcmeLink/AcmeLink-rt/src/com/example/AcmeLink/BAcmeLinkNetwork.java"
  for slot in messagesSent messagesTimedOut lastTimeoutDevice; do
    run grep -A4 "name = \"$slot\"" "$N"
    [ "$status" -eq 0 ]
    [[ "$output" == *"flags = Flags.READONLY | Flags.TRANSIENT"* ]]
  done
  grep -q 'setMessagesSent(getMessagesSent() + 1)' "$N"
  grep -q 'catch (NCommTimeoutException e)' "$N"
  grep -q 'setMessagesTimedOut(getMessagesTimedOut() + 1)' "$N"
  grep -q 'setLastTimeoutDevice(' "$N"
  # plain increments: no log call and no explicit save in send()
  send="$(sed -n '/public Frame send(/,/^  }/p' "$N")"
  [[ "$send" != *"LOG"* && "$send" != *"log."* && "$send" != *"save"* ]]
  grep -q 'messagesSent=' "$OUT/AcmeLink/AcmeLink/AcmeLink-rt/module.lexicon"
}

@test "TC-DRV-CNT2: the emitted station test drives one timeout and reads the counters back" {
  run "$SC" AcmeLink "$OUT" --type driver --vendor Example
  [ "$status" -eq 0 ]
  T="$OUT/AcmeLink/AcmeLink/AcmeLink-rt/srcTest/test/com/example/AcmeLink/BAcmeLinkLoopbackTest.java"
  grep -q 'network.getMessagesTimedOut() > timedOutBefore' "$T"
  grep -q 'getLastTimeoutDevice()' "$T"
  grep -q 'messageCountersAreReadOnlyAndTransient' "$T"
}
