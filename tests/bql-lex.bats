#!/usr/bin/env bats
# bql-lex.bats — the launcher of bql-lex (issue #1556). The unit cases (extraction, exit codes, one JVM) live in
# go/internal/bqllex; here a stub java and javac prove the launcher end to end where CI has no Niagara install, and one
# case runs the install's real BqlTokenizer when a install is configured.
#
# Install-dependent case: gated as ws-placement-template.bats WR5 is, on WS_TEMPLATE_N4_HOME (NIAGARA_HOME also counts).
# No install is the allowlisted skip (tests/bats-skip-allowlist.txt); an install with no JDK is a FAIL, never a skip.

setup() {
  T="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit/toolbelt/bql-lex.sh"
  export XDG_CACHE_HOME="$BATS_TEST_TMPDIR/cache"
  M="$BATS_TEST_TMPDIR/module"
  mkdir -p "$M"
  printf '%s\n' 'class A {' '  Object a = BOrd.make("station:|slot:/|bql:select name from baja:Component");' \
    '  Object b = BOrd.make("bql:select name from baja:Component where n = '"'"'x");' '}' > "$M/A.java"
}

# A stub install (three empty jars) with a stub javac and java first on PATH: java answers FAIL for a query holding
# an apostrophe it cannot pair, OK for any other.
stub_jvm() {
  H="$BATS_TEST_TMPDIR/niagara"
  mkdir -p "$H/modules" "$H/bin/ext" "$BATS_TEST_TMPDIR/bin"
  : > "$H/modules/bql-rt.jar"; : > "$H/modules/baja.jar"; : > "$H/bin/ext/nre.jar"
  # shellcheck disable=SC2016  # the stubs are script bodies: their $ expands when THEY run
  printf '%s\n' '#!/bin/sh' 'while [ $# -gt 0 ]; do [ "$1" = -d ] && d="$2"; shift; done' ': > "$d/BqlLexHelper.class"' \
    > "$BATS_TEST_TMPDIR/bin/javac"
  # shellcheck disable=SC2016
  printf '%s\n' '#!/bin/sh' 'while read -r l; do q="$(printf %s "$l" | base64 -d)"' \
    'case "$q" in *"= '"'"'x") printf "FAIL\t(55): invalid.string.unterminated {'"'"'}\n" ;; *) echo OK ;; esac' 'done' \
    > "$BATS_TEST_TMPDIR/bin/java"
  chmod +x "$BATS_TEST_TMPDIR/bin/javac" "$BATS_TEST_TMPDIR/bin/java"
  export PATH="$BATS_TEST_TMPDIR/bin:$PATH"
  unset JAVA_HOME  # JAVA_HOME/bin wins over PATH, and these cases run the stubs
}

@test "BL1: one OK or FAIL row per query with file:line, exit 1 on a FAIL (stub java)" {
  stub_jvm
  run "$T" --niagara-home "$H" "$M"
  [ "$status" -eq 1 ]
  [ "${lines[0]}" = "OK    $M/A.java:2  select name from baja:Component" ]
  [[ "${lines[1]}" == "FAIL  $M/A.java:3  (55): invalid.string.unterminated {'}: select name from baja:Component where n = 'x" ]]
  [ "${lines[2]}" = "SUMMARY  bql-lex  queries=2 ok=1 fail=1 skipped=0" ]
}

@test "BL2: a query given as an argument, all OK, exits 0 (stub java)" {
  stub_jvm
  NIAGARA_HOME="$H" run "$T" --query "select name from baja:Component"
  [ "$status" -eq 0 ]
  [ "${lines[0]}" = "OK    <arg>:1  select name from baja:Component" ]
}

@test "BL3: no install is exit 3, never a pass" {
  stub_jvm
  run env -u NIAGARA_HOME "$T" --query "select a from b:C"
  [ "$status" -eq 3 ]
  [[ "$output" == *"no Niagara install: pass --niagara-home <dir> or set NIAGARA_HOME"* ]]
  run "$T" --niagara-home "$BATS_TEST_TMPDIR/empty" --query "select a from b:C"
  [ "$status" -eq 3 ]
  [[ "$output" == *"modules/bql-rt.jar"* ]]
}

@test "BL4: no query and no path is a usage error, exit 2" {
  run "$T"
  [ "$status" -eq 2 ]
  [[ "$output" == *"usage: bql-lex"* ]]
}

@test "BL5: the install's real BqlTokenizer passes a good query and fails an unterminated string (skipped without WS_TEMPLATE_N4_HOME)" {
  home="${WS_TEMPLATE_N4_HOME:-${NIAGARA_HOME:-}}"
  [ -n "$home" ] && [ -f "$home/modules/bql-rt.jar" ] || skip "WS_TEMPLATE_N4_HOME is not set to an installation"
  command -v javac >/dev/null || { echo "an install is configured but there is no javac on PATH" >&2; return 1; }
  run "$T" --niagara-home "$home" "$M"
  [ "$status" -eq 1 ]
  [ "${lines[0]}" = "OK    $M/A.java:2  select name from baja:Component" ]
  [[ "${lines[1]}" == "FAIL  $M/A.java:3  "*"invalid.string.unterminated"* ]]
  [ "${lines[2]}" = "SUMMARY  bql-lex  queries=2 ok=1 fail=1 skipped=0" ]
}

@test "BL6: a from name with no module prefix and a query that ends too early are FAIL rows, one per query (stub java)" {
  stub_jvm
  NIAGARA_HOME="$H" run "$T" --query "select * from NoPrefix where x =" --query "select * from a:B where x ="
  [ "$status" -eq 1 ]
  [ "${lines[0]}" = "FAIL  <arg>:1  from NoPrefix: not a BQL extent: write module:Type (e.g. control:NumericPoint), a history path /station/history, openAlarms or ackPendingAlarms: select * from NoPrefix where x =" ]
  [ "${lines[1]}" = 'FAIL  <arg>:2  incomplete query: nothing follows "=": select * from a:B where x =' ]
  [ "${lines[2]}" = "SUMMARY  bql-lex  queries=2 ok=0 fail=2 skipped=0" ]
}
