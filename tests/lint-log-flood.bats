#!/usr/bin/env bats
# lint-log-flood.bats — a log call at INFO or above that runs on every call of changed(), a periodic tick or a
# per-message handler WARNs unless a state-change guard stands around it (issue #1205). The rule's golden cases live in
# go/internal/lint/rules/logflood.

bats_require_minimum_version 1.5.0

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  LINT="$KIT/toolbelt/lint-log-flood.sh"
  SRC="$BATS_TEST_TMPDIR/Mod-rt/src/com/x"; mkdir -p "$SRC"
}

# cls <name> <member line>...: a Niagara class with the given members, at $SRC/<name>/X.java (members start at line 4).
cls() {
  local d="$SRC/$1"; shift; mkdir -p "$d"
  { printf '@NiagaraType\npublic class X extends BComponent\n{\n'; printf '%s\n' "$@"; printf '}\n'; } > "$d/X.java"
}

@test "LF-usage: no argument exits 3 with the usage line on stderr" {
  run --separate-stderr "$LINT"
  [ "$status" -eq 3 ]
  # shellcheck disable=SC2154  # $stderr is set by bats run --separate-stderr
  [ "$stderr" = "usage: lint-log-flood.sh [--strict] <src-root>..." ]
}

@test "LF-help: -h prints the header and exits 0, never a code line" {
  run "$LINT" -h
  [ "$status" -eq 0 ]
  [[ "$output" == "lint-log-flood.sh — WARNs a log call"* ]]
  [ "$(printf '%s\n' "$output" | grep -cE '^(set -u|BIN=|exec |here=|GO_DIR=|case )')" -eq 0 ]
}

@test "LF1: an INFO call in changed() WARNs on its line; under a state-change guard it does not" {
  # Mutation: LF1 -- treating every log call as a flood WARNs a call under a state-change guard
  cls Bad '  public void changed(Property p, Context cx)' '  {' '    LOG.info("changed " + p);' '  }'
  run "$LINT" "$SRC/Bad"
  [ "$status" -eq 0 ]
  [[ "$output" == "WARN  lint-log-flood  $SRC/Bad/X.java:6  changed() logs at INFO or above on every call (LOG.info) with no state-change guard"* ]]
  [ "$(printf '%s\n' "$output" | wc -l)" -eq 1 ]
  run "$LINT" --strict "$SRC/Bad"
  [ "$status" -eq 1 ]
  cls Good '  public void changed(Property p, Context cx)' '  {' '    if (state != lastState) { LOG.info("state " + state); lastState = state; }' '  }'
  run "$LINT" --strict "$SRC/Good"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "LF2: a FINE call and a log call in started() (runs once) do not WARN" {
  # Mutation: LF2 -- reading started() or a FINE call as hot WARNs a call that runs once or is below the kept level
  cls Quiet '  public void changed(Property p, Context cx) { LOG.fine("x"); LOG.log(Level.FINE, "y"); }' \
    '  public void started() { LOG.info("started"); }'
  run "$LINT" --strict "$SRC/Quiet"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "LF3: log text in a comment or a string literal is not a call" {
  # Mutation: LF3 -- reading comment or string text flags a quoted log call
  cls Quoted '  public void changed(Property p, Context cx)' '  {' '    // LOG.info("x");' '    String s = "LOG.info(\"x\")";' '  }'
  run "$LINT" --strict "$SRC/Quoted"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "LF-fixture: the MinimalPan and MinimalDriver -rt sources are clean under --strict" {
  run "$LINT" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src" "$KIT/fixtures/MinimalDriver/MinimalDriver/MinimalDriver-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "LF-empty: a root with no *.java is an ERROR, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/empty"
  run "$LINT" "$BATS_TEST_TMPDIR/empty"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-log-flood  $BATS_TEST_TMPDIR/empty  no *.java sources found (wrong path or empty source tree)" ]
}
