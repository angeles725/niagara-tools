#!/usr/bin/env bats
# type-index.sh — the per-version index of an install's types and slots (issue #1557). The reading of module.xml, bajadoc and docSource is pinned
# by go/internal/typeindex on fabricated XML; this file runs the launcher end to end. No Tridium data is needed or committed.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  T="$KIT/toolbelt/type-index.sh"
  export NIAGARA_TYPEINDEX_DIR="$BATS_TEST_TMPDIR/idx"
}

@test "TI-usage: an unknown command prints the usage and exits 3" {
  run "$T" frobnicate
  [ "$status" -eq 3 ]
  [[ "$output" == *"usage: type-index"* ]]
}

@test "TI-none: check with no index for the version is exit 4 and the one sentence, never a pass" {
  run "$T" check --version 4.15
  [ "$status" -eq 4 ]
  [ "$output" = "type-index: type index not available, run type-index" ]
}

@test "TI-none-slots: slots with no index is exit 4 too" {
  run "$T" slots --version 4.15 baja:Component
  [ "$status" -eq 4 ]
}

@test "TI-home: an install with no module.xml is exit 3, no index is written" {
  mkdir -p "$BATS_TEST_TMPDIR/home/modules"
  run "$T" --niagara-home "$BATS_TEST_TMPDIR/home"
  [ "$status" -eq 3 ]
  [[ "$output" == *"no META-INF/module.xml"* ]]
  [ ! -e "$NIAGARA_TYPEINDEX_DIR" ]
}

@test "TI-lexicon: build records each module's lexicon key names, never a value, and counts them" {
  H="$BATS_TEST_TMPDIR/home"
  mkdir -p "$H/modules" "$BATS_TEST_TMPDIR/jar/META-INF"
  printf '<module name="alpha-rt" vendor="V" vendorVersion="9.9.9.1" moduleName="alpha" runtimeProfile="rt"><types><type name="Base" class="x.BBase"/></types></module>\n' > "$BATS_TEST_TMPDIR/jar/META-INF/module.xml"
  printf '# a comment\nhello=SECRET-VALUE-TEXT\nfoo.bar=more text\n' > "$BATS_TEST_TMPDIR/jar/alpha-rt.lexicon"
  printf 'ignored=a language file of another module\n' > "$BATS_TEST_TMPDIR/jar/other.lexicon"
  ( cd "$BATS_TEST_TMPDIR/jar" && zip -q "$H/modules/alpha-rt.jar" META-INF/module.xml alpha-rt.lexicon other.lexicon )
  run "$T" --niagara-home "$H"
  [ "$status" -eq 0 ]
  [[ "$output" == "type-index: 9.9.9.1: 1 types in 1 modules, 0 classes, 0 slots (0 properties, 0 actions, 0 topics), 0 defaults, 2 lexicon keys -> "* ]]
  grep -q '"foo.bar"' "$NIAGARA_TYPEINDEX_DIR/9.9.9.1.json"
  grep -q '"hello"' "$NIAGARA_TYPEINDEX_DIR/9.9.9.1.json"
  if grep -q 'SECRET\|ignored\|more text' "$NIAGARA_TYPEINDEX_DIR/9.9.9.1.json"; then echo 'a lexicon value or text entered the index'; false; fi
}
