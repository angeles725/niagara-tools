#!/usr/bin/env bats
# lint-history-null-context.bats — request-serving code that edits, clears or reads a history through a null-Context
# connection, or acks an alarm with no class check, WARNs (issue #1209). The rule's golden cases live in
# go/internal/lint/rules/historynullcontext; the fixtures are tests/fixtures/lint-history-null-context.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-history-null-context.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-history-null-context"
  W=' or put "// history-ctx-ok: <reason>" on the line above (types/security.md § 1.4)'
}

_edit() { # <file> <line> <Class.method> <call>
  printf 'WARN  lint-history-null-context  %s:%s  history-edit: %s() opens a history connection with a null Context and calls %s(): the edit is not audited (a clear is recorded with no user) and the permission check grants everything; pass the user'"'"'s Context (the WebOp or cx) to getDbConnection%s' "$FX/$1" "$2" "$3" "$4" "$W"
}

_read() { # <file> <line> <call>
  printf 'WARN  lint-history-null-context  %s:%s  history-read: %s() in request-serving code with no hasOperatorRead() test before it: passing the user'"'"'s Context is not enough to filter a read (a connection checks it only for delete, clear and rename); resolve the history and test history.getPermissions(op).hasOperatorRead(), or read through getRelation(id, op)%s' "$FX/$1" "$2" "$3" "$W"
}

_ack() { # <file> <line>
  printf 'WARN  lint-history-null-context  %s:%s  ack-no-class-check: ackAlarm in request-serving code with no check( or getPermissions( on an alarm class before it: look up the record'"'"'s class (default class if none) and test operator write before the ack%s' "$FX/$1" "$2" "$W"
}

@test "HNC-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-history-null-context.sh [--strict] <src-root>" ]
}

@test "HNC-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "HNC1: getDbConnection(null) then clearAllRecords( WARNs; a read with a Context but no hasOperatorRead() WARNs; an ack with no class check WARNs" {
  # Mutation: HNC1 -- passing the user's Context to getDbConnection still WARNs the edit, or a null one is not read
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_edit fires/S.java 5 S.doPost clearAllRecords)
$(_read fires/S.java 12 timeQuery)
$(_ack fires/S.java 17)" ]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
}

@test "HNC2: the same edit and read with the user's Context and a tested history are clean" {
  # Mutation: HNC2 -- not looking for hasOperatorRead() WARNs a read of a history that was tested
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "HNC4: an ack after a check( on the alarm class is clean; one after nothing is a row" {
  # Mutation: HNC4 -- not looking for check( or getPermissions( WARNs an ack that tested the alarm class
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf 'class K extends BWebServlet {\n  void doA(WebOp op) {\n    if (!op.getUser().check(ac, BPermissions.operatorWrite)) return;\n    svc.ackAlarm(rec);\n  }\n  void doB(WebOp op) { svc.invoke(ackAlarm, rec, null); }\n}\n' > "$BATS_TEST_TMPDIR/src/K.java"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c WARN)" -eq 1 ]
  [[ "$output" == "WARN  lint-history-null-context  $BATS_TEST_TMPDIR/src/K.java:6  ack-no-class-check:"* ]]
}

@test "HNC3: code that serves no request and has no do<Action> is not read (the module's own seed)" {
  # Mutation: HNC3 -- reading a file that serves no request WARNs the module's own seed code
  mkdir -p "$BATS_TEST_TMPDIR/src"
  cp "$FX/clean/Seed.java" "$BATS_TEST_TMPDIR/src/"
  run "$L" --strict "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "HNC5: a row marked 'history-ctx-ok: <reason>' above it is clean; a bare marker is not" {
  # Mutation: HNC5 -- accepting a marker with no reason, or one that is not directly above, silences the row
  run "$L" "$FX/waived"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_ack waived/S.java 8)" ]
}

@test "HNC-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-history-null-context  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
