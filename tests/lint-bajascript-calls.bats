#!/usr/bin/env bats
# lint-bajascript-calls.bats — a BajaScript call form that cannot work (Complex.set with a bare value) and the deprecated forms
# (ok:/fail:, baja.lex, getValueOf) WARN (issue #1261). The rule's golden cases live in go/internal/lint/rules/bajascriptcalls; the
# fixtures are tests/fixtures/lint-bajascript-calls.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-bajascript-calls.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-bajascript-calls"
  T=' (or put "// bajascript-ok: <reason>" on the line above; types/frontend-standard.md § BajaScript call forms)'
}

_row() { # <file> <line> <message>
  printf 'WARN  lint-bajascript-calls  %s:%s  %s%s' "$FX/$1" "$2" "$3" "$T"
}

@test "BSC-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-bajascript-calls.sh [--strict] <src-root>" ]
}

@test "BSC1: set(v) with a bare value WARNs the call form, with the error text it produces (exit 0; exit 1 under --strict)" {
  # Mutation: BSC1 -- reading every .set( with one argument WARNs a Map, an Immutable store and a variable that never came from baja
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [[ "$output" == *"$(_row fires/a.js 6 'set( with one argument that is not an object literal on p: baja Complex.set takes one object literal {slot, value} with a baja value; a bare value leaves slot and value undefined ("Cannot read properties of undefined (reading '"'getName'"')"), which is the call form, not the platform version')"* ]]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
}

@test "BSC2: a slot with a number or string literal value, an ok:/fail: callback, baja.lex( each WARN once" {
  # Mutation: BSC2 -- dropping the value-literal test WARNs a set({slot, value: baja.Double.make(v)}) call
  # Mutation: BSC3 -- reading ok: and fail: in any object literal WARNs a plain options object that no BajaScript call receives
  run "$L" "$FX/fires"
  [ "$(printf '%s\n' "$output" | grep -c WARN)" -eq 4 ]
  [[ "$output" == *"$(_row fires/a.js 7 'set( with a slot and a number literal as its value: the value must be a baja value, a JavaScript number is rejected ("Can only set BValue Types as Component Properties"); use baja.Double.make(v), baja.String.make(v) and the like')"* ]]
  [[ "$output" == *"$(_row fires/a.js 12 'invoke( with an ok: or fail: callback: both are deprecated, use the Promise the call returns (.then / .catch)')"* ]]
  [[ "$output" == *"$(_row fires/a.js 15 'baja.lex( is deprecated: use the lex module (module:nmodule/js/rc/lex/lex)')"* ]]
}

@test "BSC3: the promise form, a baja value and a Map's set are clean" {
    run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "BSC4: a file that does not name baja is not read (store.set(key))" {
  # Mutation: BSC4 -- reading a file that does not name baja WARNs a store.set(key) of another library
  mkdir -p "$BATS_TEST_TMPDIR/src"
  cp "$FX/clean/store.js" "$BATS_TEST_TMPDIR/src/"
  printf 'p.set(23.5);\nq.invoke({slot: "x", ok: f});\nq.getValueOf("x");\nfoo.lex("a");\n' >> "$BATS_TEST_TMPDIR/src/store.js"
  run "$L" --strict "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "BSC5: a call marked 'bajascript-ok: <reason>' above it is clean; a bare marker is not" {
  # Mutation: BSC5 -- accepting a marker with no reason, or one that is not directly above, silences the row
  run "$L" "$FX/waived"
  [ "$status" -eq 0 ]
  [[ "$output" == "WARN  lint-bajascript-calls  $FX/waived/a.js:6  set( with one argument that is not an object literal on p:"* ]]
  [ "$(printf '%s\n' "$output" | grep -c WARN)" -eq 1 ]
}

@test "BSC-empty: a root with no *.js has nothing to check: clean, exit 0 (report-module runs it on every -ux part)" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf '<html></html>\n' > "$BATS_TEST_TMPDIR/src/index.html"
  run "$L" --strict "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}
