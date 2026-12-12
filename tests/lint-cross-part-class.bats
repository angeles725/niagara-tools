#!/usr/bin/env bats
# lint-cross-part-class.bats — an -rt class that loads a class of its own -ux or -wb part by name (Class.forName, loadClass)
# WARNs (issue #1265): the part has its own class loader and rt does not depend on it. A JDBC driver, a computed name and a
# ux part naming its own classes are clean; a `// cross-part-ok: <reason>` line above the call silences it. The rule's golden
# cases live in go/internal/lint/rules/crosspartclass; the fixtures are tests/fixtures/lint-cross-part-class.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-cross-part-class.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/lint-cross-part-class"
  T=': an rt class cannot see its ux or wb part (each part is its own jar and class loader); move what rt needs into rt, or have the ux part register itself with the rt service, or put "// cross-part-ok: <reason>" on the line above (types/structure.md § A class of another part loaded by name)'
  RT=M/M-rt/src/com/acme/mod/BSvc.java
}

_row() { # <case> <line>
  printf 'WARN  lint-cross-part-class  %s:%s  forName("com.acme.mod.ux.Helper") names a class of the -ux part of this module%s' "$FX/$1/$RT" "$2" "$T"
}

@test "CPC-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-cross-part-class.sh [--strict] <module-root>" ]
}

@test "CPC-fixture: the MinimalPan module root is clean under --strict" {
  run "$L" --strict "$KIT/fixtures/MinimalPan/MinimalPan"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "CPC1: Class.forName of a ux class in the rt part WARNs, at the call (exit 0; exit 1 under --strict)" {
  # Mutation: CPC1 -- dropping the Class.forName( read leaves the ux load clean
  run "$L" "$FX/fires/M"
  [ "$status" -eq 0 ]
  [ "$output" = "$(_row fires 5)" ]
  run "$L" --strict "$FX/fires/M"
  [ "$status" -eq 1 ]
}

@test "CPC2: a JDBC driver, a class of rt, a computed name and a ux part naming its own class are clean" {
  # Mutation: CPC2 -- reading ux files as callers WARNs a ux part that names its own classes
  run "$L" --strict "$FX/clean/M"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "CPC3: a call marked 'cross-part-ok: <reason>' is clean; a bare marker is not" {
  # Mutation: CPC3 -- accepting a marker with no reason, or one that is not directly above, silences the call
  run "$L" "$FX/waived/M"
  [ "$status" -eq 0 ]
  [ "$output" = "$(printf 'WARN  lint-cross-part-class  %s:7  forName("com.acme.mod.ux.Helper") names a class of the -ux part of this module%s' "$FX/waived/$RT" "$T")" ]
}

@test "CPC4: the ux part of another module under the same root is not this module's" {
  # Mutation: CPC4 -- dropping the same-module test WARNs a ux class of another module under the same root
  mkdir -p "$BATS_TEST_TMPDIR/M/M-rt/src/com/a" "$BATS_TEST_TMPDIR/N/N-ux/src/com/b/ux"
  printf 'package com.a;\nclass A { void a() throws Exception { Class.forName("com.b.ux.H"); } }\n' > "$BATS_TEST_TMPDIR/M/M-rt/src/com/a/A.java"
  printf 'package com.b.ux;\npublic class H {}\n' > "$BATS_TEST_TMPDIR/N/N-ux/src/com/b/ux/H.java"
  run "$L" --strict "$BATS_TEST_TMPDIR"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "CPC-K20: a root with no *.java under a part's src/ is the ERROR row, exit 3" {
  mkdir -p "$BATS_TEST_TMPDIR/M"
  run "$L" "$BATS_TEST_TMPDIR/M"
  [ "$status" -eq 3 ]
  [ "$output" = "ERROR  lint-cross-part-class  $BATS_TEST_TMPDIR/M  no *.java under a -rt, -ux or -wb part's src/ (wrong path: pass the module root)" ]
}
