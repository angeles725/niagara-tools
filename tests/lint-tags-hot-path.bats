#!/usr/bin/env bats
# lint-tags-hot-path.bats — a tag read inside changed(), a timer callback or a loop body WARNs (issue #1325). The rule's golden
# cases live in go/internal/lint/rules/tagshotpath; the fixtures are tests/fixtures/lint-tags-hot-path.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-tags-hot-path.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-tags-hot-path"
  T=': each call builds a new SmartTagSet, ImpliedTags and ComponentTags and re-reads the service status, and a miss runs ComponentRelations.getAll over every property and every inbound relation (BComponent.java:101-153, ComponentRelations.java:121-168) -- read a slot instead, or cache the answer at start, or put "// tags-hot-path-ok: <reason>" on the line above (types/logic.md § Ship a tag dictionary)'
}

@test "THP-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-tags-hot-path.sh [--strict] <src-root>" ]
}

@test "THP-fixture: the MinimalPan -rt sources are clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "THP1: tags().contains in changed() WARNs (exit 0; exit 1 under --strict)" {
  # Mutation: THP1 -- dropping the callback walk leaves the read in changed() clean
  run "$L" "$FX/fires"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-tags-hot-path  $FX/fires/A.java:5  tags-hot-path: .tags().contains( in a changed() callback$T" ]
  run "$L" --strict "$FX/fires"
  [ "$status" -eq 1 ]
}

@test "THP2: the same read in started(), cached in a field, is clean" {
  # Mutation: THP2 -- reading started() as a hot path WARNs the advice itself
  run "$L" --strict "$FX/clean"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "THP3: a read in a loop body of a plain method WARNs; the same loop in started() is clean" {
  # Mutation: THP3 -- dropping the loop pass leaves the loop read clean
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf 'class A extends BComponent {\n  void scan(List<BComponent> all) {\n    for (BComponent c : all) { c.relations(); }\n  }\n  void started() {\n    for (BComponent c : all) { c.relations(); }\n  }\n}\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-tags-hot-path  $BATS_TEST_TMPDIR/src/A.java:3  tags-hot-path: .relations() in a loop body of A.scan()$T" ]
}

@test "THP4: a marker with a reason directly above the read is clean; a bare marker is not" {
  # Mutation: THP4 -- accepting a marker with no reason silences the second read
  run "$L" "$FX/waived"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-tags-hot-path  $FX/waived/A.java:8  tags-hot-path: .tags().get( in a changed() callback$T" ]
}

@test "THP-K20: a root with no *.java is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-tags-hot-path  $BATS_TEST_TMPDIR/src  no *.java to scan (K20: wrong path or empty scaffold)" ]
}
