#!/usr/bin/env bats
# lint-job-submit-in-callback.bats — a BJob or BSimpleJob submitted from changed(), a ticket handler or a poll/ping callback
# WARNs (issue #1268): one job thread per event. An operator action (doRun) is clean and a `// job-submit-ok: <reason>` line
# above a submit silences it. The rule's golden cases live in go/internal/lint/rules/jobsubmitcallback; the fixtures are
# tests/fixtures/lint-job-submit-in-callback.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-job-submit-in-callback.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-job-submit-in-callback"
  T=': one job thread per event; submit from an operator action, or coalesce and use a worker, or put "// job-submit-ok: <reason>" on the line above (types/logic-authoring.md § BJob submission rule)'
}

_row() { # <file> <line> <Class.method> <callback>
  printf 'WARN  lint-job-submit-in-callback  %s:%s  %s() submits a job from %s%s' "$FX/$1" "$2" "$3" "$4" "$T"
}

@test "JSC-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-job-submit-in-callback.sh [--strict] <src-root>" ]
}

@test "JSC-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "JSC1: changed(), a ticket handler and a method a poll callback calls WARN (exit 0; exit 1 under --strict)" {
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row fires/A.java 6 A.changed 'a changed() callback')
$(_row fires/A.java 12 A.doRefresh 'a ticket handler (Clock.schedulePeriodically names refresh)')
$(_row fires/A.java 19 A.kick 'kick(), called from a poll/ping callback (readOk())')" ]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
}

@test "JSC2: a submit in an operator action, and a submit on an executor or the service, are clean" {
  # Mutation: JSC2 -- reading every .submit( WARNs an executor's or the service's submit, and dropping the callback test WARNs doRun
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "JSC3: a submit marked 'job-submit-ok: <reason>' above it is clean; a bare marker is not" {
  # Mutation: JSC3 -- accepting a marker with no reason, or one that is not directly above, silences the submit
  run "$L" "$FX/waived"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row waived/A.java 7 A.changed 'a changed() callback')" ]
}

@test "JSC4: a changed() with no Property parameter is no callback" {
  # Mutation: JSC4 -- dropping the Property-parameter test WARNs a changed() of another meaning
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf 'class A { void changed(Foo f) { new MyJob().submit(cx); } }\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" --strict "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "JSC-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-job-submit-in-callback  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
