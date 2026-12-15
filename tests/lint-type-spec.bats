#!/usr/bin/env bats
# lint-type-spec.bats — a module:Type that is not in the type registry of the target version (issue #1557). The rule's golden cases live in
# go/internal/lint/rules/typespec (an invented index); this file runs the wrapper end to end with a tiny index written by hand.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  L="$KIT/toolbelt/lint-type-spec.sh"
  IDX="$BATS_TEST_TMPDIR/idx"
  mkdir -p "$IDX" "$BATS_TEST_TMPDIR/src"
  printf '{"version":"9.9.9.1","modules":{"alpha":{}},"types":{"alpha:Base":"x.alpha.BBase","alpha:Point":"x.alpha.BPoint"},"classes":{}}\n' > "$IDX/9.9.9.1.json"
}

@test "TS-usage: no argument prints the usage and exits 3" {
  run "$L"
  [ "$status" -eq 3 ]
  [ "$output" = "usage: lint-type-spec.sh [--strict] --version <version> [--index-dir <dir>] <root>" ]
}

@test "TS-none: with no index the wrapper exits 4 and never passes (TS3)" {
  # Mutation: TS3 -- treating a missing index as clean passes a build the lint never checked
  printf 'class A { Object o = Sys.getType("alpha:Gone"); }\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" --version 9.9 --index-dir "$BATS_TEST_TMPDIR/none" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 4 ]
  [ "$output" = "lint-type-spec: type index not available, run type-index (version 9.9)" ]
}

@test "TS1: an invented type in Sys.getType is a FAIL with the nearest name; a valid one and an arbitrary string are clean" {
  # Mutation: TS1 -- reading every string literal as strong makes "Mode:Auto" a WARN and any known-module string a FAIL
  printf 'class A {\n  Object ok = Sys.getType("alpha:Point");\n  Object bad = Sys.getType("alpha:Pointt");\n  String s = "Mode:Auto";\n}\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" --version 9.9 --index-dir "$IDX" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 1 ]
  [ "$output" = "FAIL  lint-type-spec  $BATS_TEST_TMPDIR/src/A.java:3  alpha:Pointt is not a type of module alpha in the 9.9.9.1 registry; did you mean alpha:Point? (types/module-wiring.md § 4.7)" ]
}

@test "TS2: a palette's prefixes come from m=; a type that is declared is clean, an unknown one is a FAIL" {
  # Mutation: TS2 -- not reading the m= prefixes of a .bog reads b:Folder as module b and WARNs every typed element
  printf '<bajaObjectGraph version="4.0">\n<p m="a=alpha" t="a:Base">\n <p n="x" t="a:Nope"/>\n</p>\n</bajaObjectGraph>\n' > "$BATS_TEST_TMPDIR/src/module.palette"
  run "$L" --version 9.9.9.1 --index-dir "$IDX" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 1 ]
  [[ "$output" == "FAIL  lint-type-spec  $BATS_TEST_TMPDIR/src/module.palette:3  alpha:Nope is not a type of module alpha"* ]]
}

@test "TS4: a module's own types come from its module-include.xml, not from the registry" {
  # Mutation: TS4 -- judging the module's own name against the registry only FAILs every type the module declares itself
  mkdir -p "$BATS_TEST_TMPDIR/my/my-rt"
  printf '<types>\n <type class="com.x.BFoo" name="Foo"/>\n</types>\n' > "$BATS_TEST_TMPDIR/my/my-rt/module-include.xml"
  printf '<bajaObjectGraph version="4.0">\n<p m="m=my" t="m:Foo"/>\n</bajaObjectGraph>\n' > "$BATS_TEST_TMPDIR/my/my-rt/module.palette"
  run "$L" --strict --version 9.9 --index-dir "$IDX" "$BATS_TEST_TMPDIR/my/my-rt"
  [ "$status" -eq 0 ]
  [ -z "$output" ]
}

@test "TS-K20: a root with none of the files is the ERROR row, exit 3" {
  run "$L" --version 9.9 --index-dir "$IDX" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 3 ]
  [[ "$output" == "ERROR  lint-type-spec  $BATS_TEST_TMPDIR/src  no *.java, *.js,"* ]]
}
