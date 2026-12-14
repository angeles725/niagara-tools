#!/usr/bin/env bats
# shellcheck disable=SC2154  # $stderr is set by bats run --separate-stderr
bats_require_minimum_version 1.5.0
# api-inventory.bats — toolbelt/api-inventory.sh on a fixture module (issue #1266): one com.tridium import, one deprecated call and one reflection use give
# one row each and zero elsewhere; the run is read-only, exits 0 and, on a usage or environment error, 3. The rule's own cases are the Go goldens
# (go/internal/lint/rules/apiinventory/testdata). [ev: issue #1266]

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  AI="$KIT/toolbelt/api-inventory.sh"
  M="$BATS_TEST_TMPDIR/m"; mkdir -p "$M/m-rt/src/com/x" "$M/m-rt/srcTest"
  printf '# module\n' > "$M/README.md"
  # Sys.getLocalHost() is in the kit's 4.14 deprecated list; the test source is not read
  cat > "$M/m-rt/src/com/x/A.java" <<'JAVA'
package com.x;
import javax.baja.sys.Sys;
import com.tridium.util.ContextThread;
public class A {
  // Class.forName("not code");
  void f() throws Exception {
    Sys.getLocalHost();
    Class.forName("x.Y");
  }
}
JAVA
  printf 'import com.tridium.test.Only;\nclass T { void f() throws Exception { Class.forName("t"); } }\n' > "$M/m-rt/srcTest/T.java"
}

@test "AI1: one com.tridium import, one deprecated call and one reflection use give one row each, exit 0" {
  run "$AI" --version 4.14 "$M"
  [ "$status" -eq 0 ]
  [ "$(grep -c '^ADVISORY  api-tridium  ' <<<"$output")" -eq 1 ]
  [ "$(grep -c '^ADVISORY  api-deprecated  ' <<<"$output")" -eq 1 ]
  [ "$(grep -c '^ADVISORY  api-reflection  ' <<<"$output")" -eq 1 ]
  [[ "$output" == *"A.java:3  com.tridium.util.ContextThread is private API; the module README does not record it"* ]]
  [[ "$output" == *"A.java:7  javax.baja.sys.Sys.getLocalHost() is deprecated in Niagara 4.14.0.162"* ]]
  [[ "$output" == *"A.java:8  Class.forName("* ]]
  [[ "$output" == *"SUMMARY  api-inventory  imports=2 packages=2 tridium=1 (not in README: 1) deprecated=1 reflection=1"* ]]
  # no FAIL or WARN row: the run never changes a verdict
  [[ "$output" != *"FAIL  "* ]] && [[ "$output" != *"WARN  "* ]]
}

@test "AI2: the imports are ranked by package and the README that names the package records a use" {
  printf 'Private API: com.tridium.util (the context thread).\n' > "$M/README.md"
  run "$AI" --version 4.14 "$M"
  [ "$status" -eq 0 ]
  [[ "$output" == *"INFO  api-package  com.tridium.util  1 import"* ]]
  [[ "$output" == *"A.java:3  com.tridium.util.ContextThread is private API; the module README records it"* ]]
  [[ "$output" == *"tridium=1 (not in README: 0) deprecated=1"* ]]
  # a README that names only com.tridium records nothing
  printf 'We use com.tridium somewhere.\n' > "$M/README.md"
  run "$AI" --version 4.14 "$M"
  [[ "$output" == *"ContextThread is private API; the module README does not record it"* ]]
}

@test "AI3: with no --version the deprecated check is said not to be run, never guessed" {
  run "$AI" "$M"
  [ "$status" -eq 0 ]
  [[ "$output" == *"INFO  api-deprecated  not checked: no --version"* ]]
  [[ "$output" == *"deprecated=not checked"* ]]
  [[ "$output" != *"api-deprecated  "*"A.java"* ]]
}

@test "AI4: --next adds the entries of the next version and says the page check was not run" {
  run "$AI" --version 4.14 --next 4.15 "$M"
  [ "$status" -eq 0 ]
  [[ "$output" == *"INFO  api-no-page-in-next  not checked for Niagara 4.15"* ]]
  [[ "$output" == *"deprecated=1 next="* ]]
}

@test "AI5: the run writes nothing: the module tree is the same after it" {
  before=$(find "$M" | LC_ALL=C sort | xargs -d '\n' ls -ld --time-style=+%s | tr -s ' ')
  run "$AI" --version 4.14 "$M"
  [ "$status" -eq 0 ]
  after=$(find "$M" | LC_ALL=C sort | xargs -d '\n' ls -ld --time-style=+%s | tr -s ' ')
  [ "$before" = "$after" ]
}

@test "AI6: no root, --next without --version, an unknown version and an unknown option are exit 3" {
  run --separate-stderr "$AI"
  [ "$status" -eq 3 ]; [[ "$stderr" == "usage: api-inventory.sh"* ]]
  run --separate-stderr "$AI" --next 4.15 "$M"
  [ "$status" -eq 3 ]; [[ "$stderr" == *"--next needs --version"* ]]
  run --separate-stderr "$AI" --version 9.9 "$M"
  [ "$status" -eq 3 ]; [[ "$stderr" == *"no deprecated list for Niagara 9.9"* ]]
  run --separate-stderr "$AI" --bogus "$M"
  [ "$status" -eq 3 ]
}

@test "AI7: a root with no *.java is an ERROR row and exit 3, never an empty inventory" {
  mkdir -p "$BATS_TEST_TMPDIR/empty"
  run "$AI" "$BATS_TEST_TMPDIR/empty"
  [ "$status" -eq 3 ]
  [[ "$output" == "ERROR  api-inventory  $BATS_TEST_TMPDIR/empty  no *.java under a part's src/"* ]]
}

@test "AI-state: --state-line ends the report with the api_inventory field of the BUILD-STATE envelope; without it there is no such row (#1266)" {
  run "$AI" --version 4.14 "$M"
  [ "$status" -eq 0 ]; [[ "$output" != *"api-state"* ]]
  run "$AI" --version 4.14 --state-line "$M"
  [ "$status" -eq 0 ]
  [ "$(tail -n 1 <<<"$output")" = "INFO  api-state  api_inventory: imports=2 packages=2 tridium=1 (not in README: 1) deprecated=1 reflection=1" ]
}
