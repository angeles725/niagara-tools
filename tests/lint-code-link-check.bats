#!/usr/bin/env bats
# lint-code-link-check.bats — a link added in code (linkTo, new BLink) in a method that never calls checkLink WARNs (issue
# #1253): the station's LinkCheck runs only through checkLink, so an unchecked link is accepted where Workbench refuses it. A
# `// link-check-ok: <reason>` comment above the method silences one method; a -wb part is not read. The rule's golden cases
# live in go/internal/lint/rules/codelinkcheck; the fixtures are tests/fixtures/lint-code-link-check.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-code-link-check.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-code-link-check"
  T='a link added in code is not validated; call target.checkLink(source, sourceSlot, targetSlot, cx) and require isValid(), or put "// link-check-ok: <reason>" above the method (types/logic.md § Link lifecycle)'
}

_row() { # <file> <line> <Class.method> <linkTo(...)|new BLink(...)>
  printf 'WARN  lint-code-link-check  %s:%s  %s() adds a link in code with %s and never calls checkLink(...): %s' "$FX/$1" "$2" "$3" "$4" "$T"
}

@test "CLC-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-code-link-check.sh [--strict] <src-root>" ]
}

@test "CLC-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "CLC1: a method that links without checkLink WARNs, at the trigger (exit 0; exit 1 under --strict)" {
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row fires/A.java 5 A.wire 'linkTo(...)')
$(_row fires/A.java 8 A.raw 'new BLink(...)')" ]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
}

@test "CLC1-clean: the same method with checkLink(...) and an isValid() test is clean" {
  # Mutation: CLC1 -- dropping the checkLink( test WARNs a method that checks the link
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "CLC2: a -wb field editor that uses linkTo for widget events gives no row" {
  # Mutation: CLC2 -- dropping the -wb skip WARNs Workbench widget wiring
  run "$L" --strict "$FX/wb"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "CLC3: a method marked 'link-check-ok: <reason>' is clean; a bare marker is not" {
  # Mutation: CLC3 -- accepting a marker with no reason, or one that is not directly above the method, silences the method
  run "$L" "$FX/waived"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row waived/A.java 9 A.bare 'linkTo(...)')" ]
}

@test "CLC4: a linkTo of another arity and a call in a comment are no trigger" {
  # Mutation: CLC4 -- matching any linkTo( arity WARNs a linkTo of another meaning
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "CLC-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-code-link-check  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
