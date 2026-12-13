#!/usr/bin/env bats
# lint-async-audit.bats — a visible ASYNC action in a class whose post() override does not queue the Context WARNs
# (issue #1208): on the default post() the queued run has a null Context, so the framework writes no audit record. The
# rule's golden cases live in go/internal/lint/rules/asyncaudit.

bats_require_minimum_version 1.5.0

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  LINT="$KIT/toolbelt/lint-async-audit.sh"
  SRC="$BATS_TEST_TMPDIR/Mod-rt/src/com/x"; mkdir -p "$SRC"
}

# cls <name> <annotation line>... -- <member line>...: a Niagara class at $SRC/<name>/X.java (annotations start at line 2).
cls() {
  local d="$SRC/$1" f; shift; mkdir -p "$d"; f="$d/X.java"
  { printf '@NiagaraType\n'
    while [ "$#" -gt 0 ] && [ "$1" != "--" ]; do printf '%s\n' "$1"; shift; done
    shift
    printf 'public class X extends BComponent\n{\n'; printf '%s\n' "$@"; printf '}\n'; } > "$f"
}

@test "AA-usage: no argument exits 3 with the usage line on stderr" {
  run --separate-stderr "$LINT"
  [ "$status" -eq 3 ]
  # shellcheck disable=SC2154  # $stderr is set by bats run --separate-stderr
  [ "$stderr" = "usage: lint-async-audit.sh [--strict] <src-root>..." ]
}

@test "AA-help: -h prints the header and exits 0, never a code line" {
  run "$LINT" -h
  [ "$status" -eq 0 ]
  [[ "$output" == "lint-async-audit.sh — WARNs a visible ASYNC action"* ]]
  [ "$(printf '%s\n' "$output" | grep -cE '^(set -u|BIN=|exec |here=|GO_DIR=|case )')" -eq 0 ]
}

@test "AA1: a visible ASYNC action on the default post() WARNs on its line; the same action with HIDDEN does not" {
  # Mutation: AA1 -- judging a HIDDEN action WARNs an internal timer callback
  cls Vis '@NiagaraAction(name = "start", flags = Flags.ASYNC | Flags.OPERATOR)' -- '  public void doStart() { go(); }'
  run "$LINT" "$SRC/Vis"
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | wc -l)" -eq 1 ]
  [[ "$output" == "WARN  lint-async-audit  $SRC/Vis/X.java:2  ASYNC action \"start\" is visible and the class has no post() override that queues new Invocation(this, action, arg, cx)"* ]]
  run "$LINT" --strict "$SRC/Vis"
  [ "$status" -eq 1 ]
  cls Hid '@NiagaraAction(name = "tick", flags = Flags.HIDDEN | Flags.ASYNC | Flags.NO_AUDIT)' -- '  public void doTick() { go(); }'
  run "$LINT" --strict "$SRC/Hid"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "AA2: a post() override that queues new Invocation(this, action, arg, cx) is the sanctioned pattern" {
  # Mutation: AA2 -- ignoring a post() override that queues the Context WARNs the sanctioned pattern
  cls Keep '@NiagaraAction(name = "start", flags = Flags.ASYNC)' -- '  public void doStart() { go(); }' \
    '  public IFuture post(Action action, BValue arg, Context cx)' '  {' '    pool.execute(new Invocation(this, action, arg, cx));' '    return null;' '  }'
  run "$LINT" --strict "$SRC/Keep"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "AA3: a post() override that queues an Invocation without the Context still WARNs" {
  # Mutation: AA3 -- accepting an Invocation that does not end in the Context parameter clears a queued run that keeps no Context
  cls NoCx '@NiagaraAction(name = "start", flags = Flags.ASYNC)' -- '  public void doStart() { go(); }' \
    '  public IFuture post(Action action, BValue arg, Context cx)' '  {' '    pool.execute(new Invocation(this, action, arg, null));' '    return null;' '  }'
  run "$LINT" "$SRC/NoCx"
  [ "$status" -eq 0 ]
  [[ "$output" == "WARN  lint-async-audit  $SRC/NoCx/X.java:2  ASYNC action \"start\" is visible"* ]]
}

@test "AA4: a handler that writes its own record through the auditor clears the row" {
  # Mutation: AA4 -- ignoring the handler's own getAuditor() record WARNs an action that writes its own record
  cls Own '@NiagaraAction(name = "start", flags = Flags.ASYNC)' -- '  public void doStart(Context cx)' '  {' \
    '    Sys.getAuditor().audit(new AuditEvent("invoke", "start", "start", "", "", cx.getUser().getName()));' '  }'
  run "$LINT" --strict "$SRC/Own"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "AA-fixture: the MinimalPan and MinimalDriver -rt sources are clean under --strict" {
  run "$LINT" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src" "$KIT/fixtures/MinimalDriver/MinimalDriver/MinimalDriver-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "AA-empty: a root with no *.java is an ERROR, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/empty"
  run "$LINT" "$BATS_TEST_TMPDIR/empty"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-async-audit  $BATS_TEST_TMPDIR/empty  no *.java sources found (wrong path or empty source tree)" ]
}
