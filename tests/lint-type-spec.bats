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

@test "TS3: with no index the wrapper exits 4 and never passes" {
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

# The lexicon key check and the dependency checks (issue #1557): the rule's golden cases are in go/internal/lint/rules/typespec/testdata/lexfloor.
lex_index() {
  printf '{"version":"9.9.9.1","modules":{"alpha":{"vendor":"Tridium","version":"9.9.9.1","profile":"rt"},"baja":{"version":"9.9.9.1"}},"types":{"alpha:Point":"x.alpha.BPoint"},"classes":{},"lexicon":{"alpha":["hello","alpha.title"]}}\n' > "$IDX/9.9.9.1.json"
}

@test "TS5: a lexicon key that neither the registry nor the module's own lexicon has is a FAIL; a present one is clean" {
  # Mutation: TS5 -- judging a key absent from the index without reading the module's own module.lexicon FAILs every key the module declares itself
  lex_index
  mkdir -p "$BATS_TEST_TMPDIR/my/my-rt/src"
  printf '<types><type class="com.x.BFoo" name="Foo"/></types>\n' > "$BATS_TEST_TMPDIR/my/my-rt/module-include.xml"
  printf 'foo.title=Foo\n' > "$BATS_TEST_TMPDIR/my/my-rt/module.lexicon"
  printf 'class A {\n  String a = Lexicon.make("alpha").getText("hello");\n  String b = Lexicon.make("alpha").getText("helo");\n  String c = Lexicon.make("my").getText("foo.title");\n  String d = "%%lexicon(alpha:alpha.title)%%";\n}\n' > "$BATS_TEST_TMPDIR/my/my-rt/src/A.java"
  run "$L" --version 9.9 --index-dir "$IDX" "$BATS_TEST_TMPDIR/my/my-rt"
  [ "$status" -eq 1 ]
  [ "$output" = "FAIL  lint-type-spec  $BATS_TEST_TMPDIR/my/my-rt/src/A.java:3  alpha:helo is not a lexicon key of module alpha in the 9.9.9.1 registry; did you mean alpha:hello? (types/module-wiring.md § 4.9)" ]
}

@test "TS6: an index with no lexicon says so in a SKIP row with the command to rebuild it, never a pass" {
  # Mutation: TS6 -- treating an index with no lexicon as 'every key is present' passes keys that were never checked
  printf 'class A { String a = Lexicon.make("alpha").getText("hello"); }\n' > "$BATS_TEST_TMPDIR/src/A.java"
  run "$L" --version 9.9 --index-dir "$IDX" "$BATS_TEST_TMPDIR/src"
  [ "$status" -eq 0 ]
  [[ "$output" == "SKIP  lint-type-spec  $BATS_TEST_TMPDIR/src/A.java:1  lexicon keys not checked: the 9.9.9.1 index has no lexicon; rebuild it with toolbelt/type-index.sh --niagara-home <install>"* ]]
}

@test "TS7: a dependency floor above what the install provides is a FAIL; a type of an undeclared module is a WARN" {
  # Mutation: TS7 -- reading a dependency floor of a root build script (no moduleManifest) judges a script that declares no part's dependencies
  lex_index
  mkdir -p "$BATS_TEST_TMPDIR/my/my-rt/src"
  printf 'moduleManifest {\n  moduleName.set("my")\n}\ndependencies {\n  api(":baja")\n  api(":alpha-rt:9.9.9")\n  api(":alpha-rt:10.0.0")\n}\n' > "$BATS_TEST_TMPDIR/my/my-rt/my-rt.gradle.kts"
  printf 'class A { Object a = Sys.getType("alpha:Point"); }\n' > "$BATS_TEST_TMPDIR/my/my-rt/src/A.java"
  printf 'dependencies { api(":alpha:20.0") }\n' > "$BATS_TEST_TMPDIR/my/build.gradle.kts"
  run "$L" --version 9.9 --index-dir "$IDX" "$BATS_TEST_TMPDIR/my"
  [ "$status" -eq 1 ]
  [ "$output" = "FAIL  lint-type-spec  $BATS_TEST_TMPDIR/my/my-rt/my-rt.gradle.kts:7  alpha-rt floor 10.0.0 is above 9.9.9.1, the alpha version of the 9.9.9.1 install: the module cannot load there" ]
  printf 'moduleManifest {\n  moduleName.set("my")\n}\ndependencies {\n  api(":baja")\n}\n' > "$BATS_TEST_TMPDIR/my/my-rt/my-rt.gradle.kts"
  run "$L" --version 9.9 --index-dir "$IDX" "$BATS_TEST_TMPDIR/my"
  [ "$status" -eq 0 ]
  [ "$output" = "WARN  lint-type-spec  $BATS_TEST_TMPDIR/my/my-rt/src/A.java:1  alpha:Point is a type of module alpha, which the build script of this part does not declare (api(\":alpha-rt\")) (types/module-wiring.md § 4.9)" ]
}
