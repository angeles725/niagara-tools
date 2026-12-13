#!/usr/bin/env bats
# lint-dynamic-slot-store.bats — dynamic slots used as a data store WARN (issue #1254): an add( whose name comes from data and is not
# escaped, and a saved slot added per event. The rule's golden cases live in go/internal/lint/rules/dynamicslotstore; the fixtures
# are tests/fixtures/lint-dynamic-slot-store.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-dynamic-slot-store.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-dynamic-slot-store"
  T=' (or put "// slot-store-ok: <reason>" on the line above; types/logic-authoring.md § Dynamic slot names)'
}

_r1() { # <file> <line> <call>
  printf 'WARN  lint-dynamic-slot-store  %s:%s  unescaped-name: %s takes a slot name that is not a string literal and not wrapped in SlotPath.escape(...): a slot name from data must be escaped (a space, a non-ASCII letter or a leading digit throws IllegalNameException)%s' "$FX/$1" "$2" "$3" "$T"
}

_r2() { # <file> <line> <call> <where> <how>
  printf 'WARN  lint-dynamic-slot-store  %s:%s  add-in-callback: %s in %s, %s, adds a saved slot per event with no Flags.TRANSIENT and no remove( in the class: one saved slot per event grows for ever; keep data in a history or a file, or add as transient and remove%s' "$FX/$1" "$2" "$3" "$4" "$5" "$T"
}

@test "DSS-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-dynamic-slot-store.sh [--strict] <src-root>" ]
}

@test "DSS-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "DSS1: an unescaped name WARNs; an add in changed() and one through a helper of a message callback WARN (exit 0; exit 1 under --strict)" {
  # Mutation: DSS1 -- dropping the callback walk (same-class helpers included) leaves the adds in changed() and in a message helper clean
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_r1 fires/A.java 5 'add(deviceName, ...)')
$(_r2 fires/A.java 9 'add(SlotPath.escape(readingId()), ...)' 'A.changed()' 'a changed() callback')
$(_r2 fires/A.java 17 'add(SlotPath.escape(id), ...)' 'A.record()' 'a method that onMessage() calls (a message callback)')" ]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
}

@test "DSS2: an escaped name, a literal, null, a collection's add, a transient add and a class with remove( are clean" {
  # Mutation: DSS2 -- not looking for SlotPath.escape(, TRANSIENT, remove( or a collection receiver WARNs the clean fixture
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "DSS3: an escaped add in a method no callback calls is clean" {
  # Mutation: DSS3 -- reading every method as a callback WARNs an escaped add in a method that no callback calls
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf 'class A extends BComponent { void load(String id) { add(SlotPath.escape(id), v); } }\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" --strict "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "DSS4: a row marked 'slot-store-ok: <reason>' above it is clean; a bare marker is not" {
  # Mutation: DSS4 -- accepting a marker with no reason, or one that is not directly above, silences the add
  run "$L" "$FX/waived"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_r1 waived/A.java 8 'add(deviceName, ...)')" ]
}

@test "DSS-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-dynamic-slot-store  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
