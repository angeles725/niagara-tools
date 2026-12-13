#!/usr/bin/env bats
# lint-deprecated-api.bats — an import or a resolved call of an API deprecated in the target Niagara version FAILs, and the next
# version's additions WARN (issue #1255). The rule's golden cases (with small lists of their own) live in
# go/internal/lint/rules/deprecatedapi; here the real lists of data/deprecated-api are read. The fixtures are
# tests/fixtures/lint-deprecated-api.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-deprecated-api.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-deprecated-api"
}

@test "DA-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-deprecated-api.sh [--strict] --version <version> [--next <version>] [--data <dir>] <src-root>" ]
}

@test "DA-version: no --version on a root with Java is exit 3; an unknown version names the lists there are" {
  run "$L" "$FX/fires"
  [ "$status" -eq 3 ]
  [[ "$output" == "lint-deprecated-api: no --version: usage: lint-deprecated-api.sh"* ]]
  run "$L" --version 9.9 "$FX/fires"
  [ "$status" -eq 3 ]
  [ "$output" = "lint-deprecated-api: no deprecated list for Niagara 9.9 (lists: 4.13.2.18, 4.14.0.162, 4.15.6.20)" ]
}

@test "DA1: Sys.getLocalHost() and the import of javax.baja.util.StringToIntMap are 2 FAIL rows on 4.14.0.162, and the first row names the list" {
  # Mutation: DA3 -- not reading the import of a deprecated type passes StringToIntMap
  run "$L" --version 4.14.0.162 "$FX/fires"
  [ "$status" -eq 1 ]
  [ "$(printf '%s\n' "$output" | grep -c '^FAIL')" -eq 2 ]
  [ "$(printf '%s\n' "$output" | sed -n 1p)" = "ADVISORY  lint-deprecated-api  $FX/fires  checked against the deprecated list of Niagara 4.14.0.162 (208 entries)" ]
  [[ "$output" == *"FAIL  lint-deprecated-api  $FX/fires/A.java:4  javax.baja.util.StringToIntMap is deprecated in Niagara 4.14.0.162: Use Map<String,Integer> (types/module-wiring.md § Deprecated API)"* ]]
  [[ "$output" == *"FAIL  lint-deprecated-api  $FX/fires/A.java:8  javax.baja.sys.Sys.getLocalHost() is deprecated in Niagara 4.14.0.162: In \"multihomed\" environments"* ]]
}

@test "DA2: the major.minor names the registered version (4.14 is 4.14.0.162)" {
  run "$L" --version 4.14 "$FX/fires"
  [ "$status" -eq 1 ]
  [[ "$output" == *"checked against the deprecated list of Niagara 4.14.0.162 (208 entries)"* ]]
}

@test "DA3: BCapacity.makeByStorageSize(long) gives 0 rows on 4.14.0.162 and 1 WARN with --next 4.15.6.20 (exit 1 only under --strict)" {
  # Mutation: DA4 -- reading the next list as the target FAILs a use that only the next version deprecates
  run "$L" --version 4.14.0.162 "$FX/next"
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c '^FAIL\|^WARN')" -eq 0 ]
  run "$L" --version 4.14.0.162 --next 4.15.6.20 "$FX/next"
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c '^WARN')" -eq 1 ]
  [[ "$output" == *"WARN  lint-deprecated-api  $FX/next/A.java:7  javax.baja.history.BCapacity.makeByStorageSize(long) is deprecated in the next version, Niagara 4.15.6.20 (the build targets 4.14.0.162): - use makeByRecordCount() instead. (removed in Niagara 5) (types/module-wiring.md § Deprecated API)"* ]]
  [[ "$output" == *"; next Niagara 4.15.6.20 (1224 entries)"* ]]
  run "$L" --strict --version 4.14.0.162 --next 4.15.6.20 "$FX/next"
  [ "$status" -eq 1 ]
}

@test "DA4: a method that only shares a name (toString, a List's add, an unresolved receiver) gives 0 rows" {
  # Mutation: DA1 -- matching a call by its name alone FAILs a List's add and a toString()
  # Mutation: DA2 -- ignoring the arity FAILs add(String) of a class whose deprecated overload is add(String, Command)
  run "$L" --strict --version 4.15.6.20 "$FX/clean"
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c '^FAIL\|^WARN')" -eq 0 ]
}

@test "DA5: an in-file subclass is followed to its imported superclass (an unqualified call of the deprecated method)" {
  # Mutation: DA5 -- not following an in-file subclass to its imported superclass passes an unqualified call of the deprecated method
  mkdir -p "$BATS_TEST_TMPDIR/src"
  printf 'package a;\nimport javax.baja.ui.toolbar.BIToolBar;\nclass M extends BIToolBar {\n  void g() { add("x", c); add("y"); }\n}\n' > "$BATS_TEST_TMPDIR/src/M.java"
  run "$L" --version 4.14.0.162 "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 1 ]
  [ "$(printf '%s\n' "$output" | grep -c '^FAIL')" -eq 1 ]
  [[ "$output" == *"M.java:4  javax.baja.ui.toolbar.BIToolBar.add(String, Command) is deprecated in Niagara 4.14.0.162: use BIToolBar.addButton(String, Command) instead."* ]]
}

@test "DA-empty: a root with no *.java is clean, exit 0 (report-module runs it on every artifact)" {
  mkdir -p "$BATS_TEST_TMPDIR/src"
  run "$L" --version 4.14 "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "DA-report: report-module runs it with --target-version (a FAIL row on a deprecated import; a SKIP for a version with no list) and prints nothing without one" {
  mkdir -p "$BATS_TEST_TMPDIR/M/M-rt/src/a"
  printf 'package a;\nimport javax.baja.util.StringToIntMap;\npublic class A { }\n' > "$BATS_TEST_TMPDIR/M/M-rt/src/a/A.java"
  RM="$KIT/toolbelt/report-module.sh"
  run "$RM" --lint-only "$BATS_TEST_TMPDIR/M"
  [[ "$output" != *"lint-deprecated-api"* ]]
  run "$RM" --lint-only --target-version 4.14 "$BATS_TEST_TMPDIR/M"
  [ "$status" -ne 0 ]
  [[ "$output" == *"M-rt  FAIL  lint-deprecated-api  A.java:2  javax.baja.util.StringToIntMap is deprecated in Niagara 4.14.0.162: Use Map<String,Integer>"* ]]
  run "$RM" --lint-only --target-version 4.12 "$BATS_TEST_TMPDIR/M"
  [[ "$output" == *"M-rt  SKIP  lint-deprecated-api  no deprecated list for Niagara"* ]]
}
