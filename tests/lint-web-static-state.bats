#!/usr/bin/env bats
# lint-web-static-state.bats — a static field of a web class that every request shares WARNs (issue #1561). The rule's golden cases live
# in go/internal/lint/rules/webstaticstate; the fixtures are tests/fixtures/lint-web-static-state.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-web-static-state.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-web-static-state"
  # the tail every row ends with
  T='; keep request state in locals or the WebOp, build a formatter per call (or use an immutable one), or put "// web-static-ok: <reason>" above the field (types/servlet-write.md § Concurrency)'
}

@test "WSS-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-web-static-state.sh [--strict] <src-root>" ]
}

@test "WSS-fixture: the kit's fixtures and templates are clean under --strict" {
  for r in "$KIT"/fixtures/MinimalPan "$KIT"/fixtures/MinimalDash "$KIT"/templates/dashboard-login "$KIT"/templates/ws-placement; do
    run "$L" --strict "$r"
    [ "$status" -eq 0 ] || { echo "$r: $output"; false; }
    [ -z "$output" ]
  done
}

@test "WSS1: a static counter and a static SimpleDateFormat and HashMap WARN (exit 0; exit 1 under --strict); safe statics are clean" {
  # Mutation: WSS1 -- dropping the final test WARNs a static final String constant, or misses a static counter
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-web-static-state  $FX/fires/A.java:2  static int hits of BPanelServlet is not final: every request thread of the web server reads and writes it, so one user's data can reach another's answer$T
WARN  lint-web-static-state  $FX/fires/A.java:3  static final SimpleDateFormat FMT of BPanelServlet holds a mutable object that is not thread-safe: concurrent requests race on it$T
WARN  lint-web-static-state  $FX/fires/A.java:4  static final Map<String, String> CACHE of BPanelServlet holds a mutable object that is not thread-safe: concurrent requests race on it$T" ]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "WSS2: a field of a subclass of a servlet base of the same root is read" {
  # Mutation: WSS2 -- not following a class of the same root misses a static field in a subclass of a local servlet base
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf 'class Base extends BWebServlet {}\n' > "$BATS_TEST_TMPDIR/src/Base.java"
  printf 'class Sub extends Base {\n  static int n;\n}\n' > "$BATS_TEST_TMPDIR/src/Sub.java"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [[ "$output" == "WARN  lint-web-static-state  $BATS_TEST_TMPDIR/src/Sub.java:2  static int n of Sub is not final:"* ]]
}

@test "WSS3: a static field of a class that is no web class is not a row" {
  # Mutation: WSS3 -- judging every class WARNs a static field of a plain helper
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf 'class Helper {\n  static int counter;\n  static final java.util.Map<String, String> M = new java.util.HashMap<>();\n}\n' > "$BATS_TEST_TMPDIR/src/Helper.java"
  run "$L" --strict "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "WSS4: a marker with a reason directly above the field waives it; a bare marker does not" {
  # Mutation: WSS4 -- accepting a marker with no reason, or one that is not directly above, silences the row
  run "$L" --strict "$FX/waived"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf 'class A extends BWebServlet {\n  // web-static-ok:\n  static int n;\n}\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" --strict "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 1 ]
}

@test "WSS-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-web-static-state  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
