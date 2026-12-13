#!/usr/bin/env bats
# lint-spa-poll-rate.bats — a browser poll under the floor interval in a file where no visibilitychange handler pauses
# it WARNs (issue #1207): 60 requests per minute per open tab at 1 s, and all HTTP shares 30 Jetty workers. The rule's
# golden cases live in go/internal/lint/rules/spapollrate.

bats_require_minimum_version 1.5.0

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  LINT="$KIT/toolbelt/lint-spa-poll-rate.sh"
  RC="$BATS_TEST_TMPDIR/Mod-ux/src/rc"; mkdir -p "$RC"
}

@test "SPRT-usage: no argument exits 3 with the usage line on stderr" {
  run --separate-stderr "$LINT"
  [ "$status" -eq 3 ]
  # shellcheck disable=SC2154  # $stderr is set by bats run --separate-stderr
  [ "$stderr" = "usage: lint-spa-poll-rate.sh [--strict] [--min-interval-ms <n>] <ux-src-root>" ]
}

@test "SPRT-help: -h prints the header and exits 0, never a code line" {
  run "$LINT" -h
  [ "$status" -eq 0 ]
  [[ "$output" == "lint-spa-poll-rate.sh — WARNs a browser poll"* ]]
  [ "$(printf '%s\n' "$output" | grep -cE '^(set -u|BIN=|exec |here=|GO_DIR=|case )')" -eq 0 ]
}

@test "SPRT1: setInterval(fn, 1000) with no visibilitychange handler WARNs with the rate per tab; 5000 does not" {
  # Mutation: SPRT1 -- judging a poll at or over the floor WARNs a slow poll
  printf 'function refresh() {}\nsetInterval(refresh, 1000);\nsetInterval(refresh, 5000);\n' > "$RC/a.js"
  run "$LINT" "$RC"
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | wc -l)" -eq 1 ]
  [[ "$output" == "WARN  lint-spa-poll-rate  $RC/a.js:2  setInterval(…, 1000) polls every 1000 ms (60 requests per minute per open tab, floor 2000 ms)"* ]]
  run "$LINT" --strict "$RC"
  [ "$status" -eq 1 ]
}

@test "SPRT2: the same poll with a visibilitychange handler that clears the interval does not WARN" {
  # Mutation: SPRT2 -- ignoring the visibilitychange handler WARNs a poll the page pauses
  printf 'function refresh() {}\nconst t = setInterval(refresh, 1000);\ndocument.addEventListener("visibilitychange", function () {\n  if (document.hidden) { clearInterval(t); } else { refresh(); }\n});\n' > "$RC/a.js"
  run "$LINT" --strict "$RC"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SPRT3: an interval that is not a number or a const is reported as not readable, never a pass" {
  # Mutation: SPRT3 -- passing a delay that cannot be read leaves a computed interval unjudged
  printf 'function refresh() {}\nsetInterval(refresh, cfg.ms);\n' > "$RC/a.js"
  run "$LINT" "$RC"
  [ "$status" -eq 0 ]
  [[ "$output" == "WARN  lint-spa-poll-rate  $RC/a.js:2  setInterval(…, cfg.ms): interval not readable"* ]]
}

@test "SPRT4: poll text in a comment or a string literal is not a call; --min-interval-ms moves the floor" {
  # Mutation: SPRT4 -- reading comment or string text flags a quoted setInterval
  printf '// setInterval(refresh, 100);\nconst s = "setInterval(refresh, 100)";\nsetInterval(refresh, 1500);\n' > "$RC/a.js"
  run "$LINT" --strict --min-interval-ms 1000 "$RC"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  run "$LINT" "$RC"
  [ "$status" -eq 0 ]
  [[ "$output" == "WARN  lint-spa-poll-rate  $RC/a.js:3  setInterval(…, 1500) polls every 1500 ms (40 requests per minute per open tab, floor 2000 ms)"* ]]
}

@test "SPRT-fixture: the MinimalDash -ux sources are clean under --strict" {
  run "$LINT" --strict "$KIT/fixtures/MinimalDash/MinimalDash/MinimalDash-ux/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SPRT-empty: a root with no *.html or *.js is an ERROR, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/empty"
  run "$LINT" "$BATS_TEST_TMPDIR/empty"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-spa-poll-rate  $BATS_TEST_TMPDIR/empty  no files to scan (K20: wrong path or empty scaffold)" ]
}
