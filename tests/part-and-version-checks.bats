#!/usr/bin/env bats
# End to end, through the toolbelt wrappers, on synthetic trees: a part declared empty (#1744), a part a build
# leaves out (#1745), version drift between related trees only (#1749) and the scaffold's licence placeholder.
# The rules themselves are pinned in go/internal/{verifymodule,lint/rules,buildmodule,preflight,reportmodule}.

load helpers/n4-fixtures
load helpers/prebuild

setup_file() {
  local root; root="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  go_tool_bin_once "$root/go" verify-module n4lint preflight build-module
}

setup() {
  TMPDIR_T="$(mktemp -d)"
  export TMPDIR_T
  TB="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit/toolbelt"
  command -v zip >/dev/null 2>&1 || { echo "zip is required to build the test jars" >&2; return 1; }
}

teardown() { rm -rf "$TMPDIR_T"; }

# empty_ux <header-line>: a module root $M with a class-less, signed M-ux.jar and a map holding <header-line>.
empty_ux() {
  M="$TMPDIR_T/m"
  mkdir -p "$M/M-ux" "$TMPDIR_T/jar/META-INF"
  printf '# MODULE-MAP\n\nmodularity: legacy\nlegacy-reason: test\n%s\n' "$1" > "$M/MODULE-MAP.md"
  printf '<types/>\n' > "$M/M-ux/module-include.xml"
  : > "$M/M-ux/M-ux.gradle.kts"
  printf 'org.gradle.java.installations.auto-detect=false\n' > "$M/gradle.properties"
  printf '<module name="M-ux">\n</module>\n' > "$TMPDIR_T/jar/META-INF/module.xml"
  printf 'sf\n' > "$TMPDIR_T/jar/META-INF/ACME.SF"
  printf 'rsa\n' > "$TMPDIR_T/jar/META-INF/ACME.RSA"
  (cd "$TMPDIR_T/jar" && zip -q -r "$TMPDIR_T/M-ux.jar" META-INF)
}

@test "empty-part: a declared part is INFO with its reason in verify-module and lint-structure" {
  empty_ux 'empty-part: ux — views ship later'
  run "$TB/verify-module.sh" --src "$M" "$TMPDIR_T/M-ux.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == *"INFO  bytecode"*"views ship later"* ]]
  [[ "$output" != *"has no M-ux/src"* ]]
  run "$TB/lint-structure.sh" "$M"
  [ "$status" -eq 0 ]
  [[ "$output" == *"INFO  lint-structure  M-ux  L9: declared empty part"*"views ship later"* ]]
}

@test "empty-part: a declaration with no reason keeps both FAILs" {
  empty_ux 'empty-part: ux'
  run "$TB/verify-module.sh" --src "$M" "$TMPDIR_T/M-ux.jar"
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  bytecode"*"empty-part refused: no reason"* ]]
  run "$TB/lint-structure.sh" "$M"
  [ "$status" -eq 1 ]
  [[ "$output" == *"L9: empty-part refused: no reason"* ]]
  [[ "$output" == *"L9: empty skeleton artifact"* ]]
}

@test "part not built: build.sh names it in one WARN line and keeps exit 0" {
  local root="$TMPDIR_T/mod" kit="$TMPDIR_T/kit"
  mkdir -p "$root" "$kit/lib" "$TMPDIR_T/j8"
  ln -s "$TB/build.sh" "$kit/build.sh"
  cp "$TB"/lib/*.gradle "$kit/lib/"
  for s in verify-module preflight report-module; do
    printf '#!/usr/bin/env bash\nexit 0\n' > "$kit/$s.sh"
    chmod +x "$kit/$s.sh"
  done
  make_profile "$root" Foo rt 1
  make_profile "$root" Foo ux 0
  make_fake_gradlew "$root"
  make_niagara_home "$TMPDIR_T/nh" 7.6.17
  JAVA8="$TMPDIR_T/j8" BUILD_N4_KIT_CHECK=0 run "$kit/build.sh" --install-into-home "$root" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | grep -c 'WARN — part Foo-ux not built')" -eq 1 ]
  [[ "$output" == *"pass --profiles rt,ux to build it"* ]]
}

@test "version-drift: an unrelated client directory gets no row, the same module elsewhere does" {
  local ws="$TMPDIR_T/ws"
  mkdir -p "$ws/new/Foo/Foo-rt" "$ws/other/Bar-rt" "$TMPDIR_T/jvm/j8" "$TMPDIR_T/nh/modules" \
    "$TMPDIR_T/nh/etc/m2/repository/com/tridium/niagara-module/com.tridium.niagara-module.gradle.plugin/7.6.17"
  printf 'JAVA_VERSION="1.8.0_302"\n' > "$TMPDIR_T/jvm/j8/release"
  printf 'val v = "7.6.17"\n' > "$ws/new/Foo/settings.gradle.kts"
  printf 'defaultModuleVersion("1.0.0")\n' > "$ws/new/Foo/build.gradle.kts"
  : > "$ws/new/Foo/Foo-rt/Foo-rt.gradle.kts"
  printf 'defaultModuleVersion("2.0.0")\n' > "$ws/other/build.gradle.kts"
  : > "$ws/other/Bar-rt/Bar-rt.gradle.kts"
  run "$TB/preflight.sh" --jvm-dir "$TMPDIR_T/jvm" "$TMPDIR_T/nh" "$ws/new/Foo"
  [ "$status" -eq 0 ]
  [[ "$output" != *"version-drift"* ]]
  mkdir -p "$ws/other/Foo-wb"
  : > "$ws/other/Foo-wb/Foo-wb.gradle.kts"
  run "$TB/preflight.sh" --jvm-dir "$TMPDIR_T/jvm" "$TMPDIR_T/nh" "$ws/new/Foo"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  version-drift  $ws/new/Foo version 1.0.0 < sibling $ws/other version 2.0.0 (same module Foo)"* ]]
}

@test "licence placeholder: lint-third-party-jar WARNs it, exit 0" {
  mkdir -p "$TMPDIR_T/jar/META-INF"
  printf 'REPLACE THIS FILE with the verbatim LICENSE text\n' > "$TMPDIR_T/jar/META-INF/LICENSE-gson.txt"
  (cd "$TMPDIR_T/jar" && zip -q -r "$TMPDIR_T/lib.jar" META-INF)
  run "$TB/lint-third-party-jar.sh" "$TMPDIR_T/lib.jar"
  [ "$status" -eq 0 ]
  [[ "$output" == "WARN  lint-third-party-jar  $TMPDIR_T/lib.jar!/META-INF/LICENSE-gson.txt: licence: still the scaffold placeholder"* ]]
}
