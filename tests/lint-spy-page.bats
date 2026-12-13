#!/usr/bin/env bats
# lint-spy-page.bats — a spy page registered and never removed, one that uses the CSRF helpers, and one that changes state WARN (issue #1290).
# The rule's golden cases live in go/internal/lint/rules/spypage; the fixtures are tests/fixtures/lint-spy-page.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-spy-page.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-spy-page"
  W=', or put "// spy-page-ok: <reason>" on the line above (types/observability.md § 2)'
}

@test "SP-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-spy-page.sh [--strict] <src-root>" ]
}

@test "SP-fixture: the MinimalPan and MinimalDriver -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
  run "$L" --strict "$KIT/fixtures/MinimalDriver/MinimalDriver/MinimalDriver-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SP1: the kit recipe as written (add in started(), no remove) WARNs row 1; with remove(\"myMod\") in stopped() it is clean" {
  # Mutation: SP1 -- dropping the remove search WARNs the page that is removed in stopped(), or a helper it calls
  run "$L" "$FX/recipe"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-spy-page  $FX/recipe/BMyNetwork.java:8  spy-root-no-remove: Spy.ROOT.add(\"myMod\", ...) has no Spy.ROOT.remove(\"myMod\") in stopped() or serviceStopped(): SpyDir.add appends the name to the index list each time, so a component that stops and starts leaves a duplicate row and a page object that outlives it (SpyDir.java:40-56) -- remove the page in stopped()$W" ]
  run "$L" --strict "$FX/recipe"
  [ "$status" -eq 1 ]
  run "$L" --strict "$FX/removed"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SP2: a write that calls addCsrfToken WARNs row 2" {
  # Mutation: SP2 -- reading only the add call misses the CSRF helpers
  run "$L" "$FX/csrf"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-spy-page  $FX/csrf/MyModuleSpy.java:7  spy-csrf-helper: addCsrfToken( builds the 4.14 GET-link gate; in 4.15.6.20 addCsrfToken throws UnsupportedOperationException and the page fails when it is written (SpyWriter.java:169, :174, :200) -- a spy page shows state, and a change is a component action$W" ]
}

@test "SP3: spy(SpyWriter) that calls super.spy(out) and then setFoo(...) WARNs row 3; the same call outside a spy method is clean" {
  # Mutation: SP3 -- reading every method, not only the spy methods, WARNs a setter called outside one
  run "$L" "$FX/mutation"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-spy-page  $FX/mutation/BComp.java:9  spy-mutation: setFoo( inside spy(SpyWriter) of BComp: a spy page never changes state; it is written on the Jetty request thread for a super user, with no operator permission check and no audit record of a component action -- show the state here and make the change a component action$W" ]
  run "$L" --strict "$FX/outside"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "SP4: a marker with a reason above the add is clean; a bare marker is not" {
  # Mutation: SP4 -- accepting a marker with no reason silences the second row
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf 'class A extends BComponent {\n  void started() {\n    // spy-page-ok: a singleton service, the page lives for the whole VM\n    Spy.ROOT.add("a", p);\n    // spy-page-ok:\n    Spy.ROOT.add("b", p);\n  }\n}\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ "${#lines[@]}" -eq 1 ]
  [[ "$output" == "WARN  lint-spy-page  $BATS_TEST_TMPDIR/src/A.java:6  spy-root-no-remove: Spy.ROOT.add(\"b\", ...)"* ]]
}

@test "SP-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-spy-page  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
