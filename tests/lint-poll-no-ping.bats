#!/usr/bin/env bats
# lint-poll-no-ping.bats — a driver whose proxy extension (or pollable class) calls readFail( in a timeout branch while no
# class of the module calls pingFail( or ping() outside doPing WARNs (issue #1246): in the driver framework a failed poll
# is not a failed ping, readFail marks the point and nothing else, so a dead device stays up and every request of every cycle
# pays the full timeout on the network's single poll thread. The rule's golden cases live in
# go/internal/lint/rules/pollnoping; the fixtures are tests/fixtures/lint-poll-no-ping.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-poll-no-ping.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-poll-no-ping"
  W=": no class of this module calls pingFail() or ping() outside doPing(), so a dead device stays up, keeps being polled and costs the full timeout on every request of every cycle; call device.ping() or pingFail(cause) on a timeout and fail the points only after N consecutive timeouts (types/driver-authoring.md § 5)"
}

_row() { # <file> <line> <where>
  printf 'WARN  lint-poll-no-ping  %s:%s  readFail() %s%s' "$FX/$1" "$2" "$3" "$W"
}

@test "PNP-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-poll-no-ping.sh [--strict] <src-root>" ]
}

@test "PNP-fixture: the MinimalPan -rt sources (no proxy extension) are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "PNP1: a proxy extension that calls readFail in a timeout catch, a null-response branch or an else of a non-null test WARNs when no class pings (exit 0; 1 under --strict)" {
  # Mutation: PNP1 -- treating any readFail as a timeout branch WARNs fine() and other(); dropping the null-branch case clears poll2 and poll3
  run "$L" "$FX/warn"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row warn/BAcmeProxyExt.java 9 'in the catch of a timeout or I/O exception')
$(_row warn/BAcmeProxyExt.java 14 'in the branch for a null response')
$(_row warn/BAcmeProxyExt.java 23 'in the branch for a null response')" ]
  run "$L" --strict "$FX/warn"
  [ "$status" -eq 1 ]
}

@test "PNP2: a pingFail( in doPing does not clear the module; a pingFail( or ping() anywhere else does (the rule is per module)" {
  # Mutation: PNP2 -- counting a pingFail inside doPing as a ping clears the warn fixture; counting only pingFail misses ping()
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  run "$L" --strict "$FX/clean-ping"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "PNP3: a module with no proxy extension and no pollable class gives no row; a pollable class that catches a multi-type timeout WARNs" {
  # Mutation: PNP3 -- dropping the class test (BProxyExt, BIPollable) WARNs Helper.poll
  run "$L" --strict "$FX/noproxy"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  run "$L" "$FX/pollable"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row pollable/BAcmePoll.java 7 'in the catch of a timeout or I/O exception')" ]
}

@test "PNP4: test source (srcTest/, a part's test/ and build/) is not read" {
  # Mutation: PNP4 -- dropping the srcTest/test/build prune WARNs the proxy extension in test source
  run "$L" --strict "$FX/testsrc"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "PNP-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-poll-no-ping  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
