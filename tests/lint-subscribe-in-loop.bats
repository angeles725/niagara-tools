#!/usr/bin/env bats
# lint-subscribe-in-loop.bats — a subscribe( call inside a loop with no cap on its iterations WARNs (issue #1207): each
# BOX session is a broker with its own subscribers, so the load grows with the data and the users. The rule's golden
# cases live in go/internal/lint/rules/subscribeloop.

bats_require_minimum_version 1.5.0

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  LINT="$KIT/toolbelt/lint-subscribe-in-loop.sh"
  SRC="$BATS_TEST_TMPDIR/Mod-rt/src/com/x"; mkdir -p "$SRC"
}

# cls <name> <member line>...: a class with the given members, at $SRC/<name>/X.java (members start at line 4).
cls() {
  local d="$SRC/$1"; shift; mkdir -p "$d"
  { printf 'package com.x;\npublic class X extends BComponent\n{\n'; printf '%s\n' "$@"; printf '}\n'; } > "$d/X.java"
}

@test "SIL-usage: no argument exits 3 with the usage line on stderr" {
  run --separate-stderr "$LINT"
  [ "$status" -eq 3 ]
  # shellcheck disable=SC2154  # $stderr is set by bats run --separate-stderr
  [ "$stderr" = "usage: lint-subscribe-in-loop.sh [--strict] <src-root>..." ]
}

@test "SIL-help: -h prints the header and exits 0, never a code line" {
  run "$LINT" -h
  [ "$status" -eq 0 ]
  [[ "$output" == "lint-subscribe-in-loop.sh — WARNs a subscribe( call"* ]]
  [ "$(printf '%s\n' "$output" | grep -cE '^(set -u|BIN=|exec |here=|GO_DIR=|case )')" -eq 0 ]
}

@test "SIL1: subscribe( in a for over a query result WARNs on its line; a single call outside a loop does not" {
  # Mutation: SIL1 -- judging a call outside a loop WARNs a single subscribe(
  cls Loop '  void watch(BITable result)' '  {' '    for (BComponent c : result.getChildren()) sub.subscribe(c);' '    sub.subscribe(one);' '  }'
  run "$LINT" "$SRC/Loop"
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | wc -l)" -eq 1 ]
  [[ "$output" == "WARN  lint-subscribe-in-loop  $SRC/Loop/X.java:6  subscribe( inside a loop with no cap on the number of iterations"* ]]
  run "$LINT" --strict "$SRC/Loop"
  [ "$status" -eq 1 ]
}

@test "SIL2: the same loop with a counted cap, a literal or a limit() in its header does not WARN" {
  # Mutation: SIL2 -- ignoring the cap WARNs a loop bounded by a constant or a checked limit
  cls Cap '  void watch(List<BComponent> all)' '  {' '    for (int i = 0; i < MAX_WATCHED; i++) sub.subscribe(all.get(i));' \
    '    for (int i = 0; i < 8; i++) sub.subscribe(all.get(i));' '    all.stream().limit(MAX_WATCHED).forEach(c -> sub.subscribe(c));' \
    '    int n = 0;' '    for (BComponent c : all) { if (n >= MAX_WATCHED) break; sub.subscribe(c); n++; }' '  }'
  run "$LINT" --strict "$SRC/Cap"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SIL3: a // subscribe-bound: <reason> comment on the line above states the bound" {
  # Mutation: SIL3 -- ignoring the subscribe-bound comment WARNs a loop whose bound is stated
  cls Stated '  void watch(BITable result)' '  {' '    // subscribe-bound: the page shows at most 25 rows' \
    '    for (BComponent c : result.getChildren()) sub.subscribe(c);' '  }'
  run "$LINT" --strict "$SRC/Stated"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SIL4: subscribe text in a comment or a string literal is not a call" {
  # Mutation: SIL4 -- reading comment or string text flags a quoted subscribe(
  cls Quoted '  void watch(BITable result)' '  {' '    for (BComponent c : result.getChildren())' '    {' '      // sub.subscribe(c);' \
    '      String s = "sub.subscribe(c)";' '    }' '  }'
  run "$LINT" --strict "$SRC/Quoted"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SIL-fixture: the MinimalPan and MinimalDriver -rt sources are clean under --strict" {
  run "$LINT" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src" "$KIT/fixtures/MinimalDriver/MinimalDriver/MinimalDriver-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SIL-empty: a root with no *.java is an ERROR, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/empty"
  run "$LINT" "$BATS_TEST_TMPDIR/empty"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-subscribe-in-loop  $BATS_TEST_TMPDIR/empty  no *.java sources found (wrong path or empty source tree)" ]
}
