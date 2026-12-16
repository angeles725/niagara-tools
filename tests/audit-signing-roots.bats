#!/usr/bin/env bats
# audit-signing-roots.bats — scripts/audit-signing-roots.sh (#1481): the one-shot audit that lists the gradle
# roots of a client tree that apply com.tridium.niagara-signing with no niagaraSigning block (a direct gradlew
# build of them signs with the development key). Fixtures only: no key, keystore or profile is read.
#
# AS1 a root without the block is listed with the signer its BUILD-STATE.md records, exit 1. AS2 a clean tree is
# silent, exit 0. AS3 a root shared by two modules is listed once. AS4 no module under the directory is exit 3
# (an empty root audits nothing). AS5 usage and a missing directory. AS6 the audit writes nothing.

# shellcheck disable=SC2154  # $stderr is set by bats run --separate-stderr
bats_require_minimum_version 1.5.0

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  AUDIT="$REPO/scripts/audit-signing-roots.sh"
  T="$BATS_TEST_TMPDIR/clients"
  SIGN='plugins { id("com.tridium.niagara-signing") }'
  BLOCK='signingServices { signingProfileFactory { allowDefaultProfile.set(false) } }
niagaraSigning {
  aliases.set(listOf("CodeSigning"))
  signingProfileFile.set(layout.projectDirectory.file("profile.xml"))
}'
}

# _root <dir> <build.gradle.kts text>: a gradle root with its settings and root build file.
_root() {
  mkdir -p "$T/$1"
  printf 'val gradlePluginVersion: String = providers.gradleProperty("niagaraPluginVersion").getOrElse("7.6.17")\n' > "$T/$1/settings.gradle.kts"
  printf '%s\n' "$2" > "$T/$1/build.gradle.kts"
}

# _mod <dir> <module> <state body>: a module with a BUILD-STATE.md envelope.
_mod() {
  mkdir -p "$T/$1/$2/Foo-rt/src"
  printf '<types><type name="Foo" class="com.x.Foo"/></types>\n' > "$T/$1/$2/Foo-rt/module-include.xml"
  printf 'Foo.displayName=Foo\n' > "$T/$1/$2/Foo-rt/module.lexicon"
  printf '<p n="Foo" t="x:Foo"/>\n' > "$T/$1/$2/Foo-rt/module.palette"
  printf 'plugins { id("com.tridium.niagara-module") }\n' > "$T/$1/$2/Foo-rt/build.gradle.kts"
  printf '<!-- build-state.v1 -->\nmodule: %s\n%s\n<!-- /build-state.v1 -->\n' "$2" "$3" > "$T/$1/$2/BUILD-STATE.md"
}

@test "AS1: a root with no niagaraSigning block is listed with the signer its module records (exit 1)" {
  # Mutation: AS1 -- an audit that lists nothing lets a pre-template root keep signing with the development key.
  _root Lab/A "$SIGN"; _mod Lab/A ModA 'expected_signer: CodeSigning'
  _root Lab/B "$SIGN
$BLOCK"; _mod Lab/B ModB 'expected_signer: CodeSigning'
  run "$AUDIT" "$T"
  [ "$status" -eq 1 ]
  [[ "$output" == *"NO-SIGNING-BLOCK  $T/Lab/A/build.gradle.kts  (expected_signer: CodeSigning)"* ]]
  [[ "$output" != *"Lab/B"* ]]
  [[ "$output" == *"audit-signing-roots: 1 gradle root without the niagaraSigning block, of 2 audited"* ]]
}

@test "AS1b: a module that records no signer is listed too, as not recorded" {
  _root Lab/A "$SIGN"; _mod Lab/A ModA 'expected_signer: unknown'
  run "$AUDIT" "$T"
  [ "$status" -eq 1 ]
  [[ "$output" == *"NO-SIGNING-BLOCK  $T/Lab/A/build.gradle.kts  (expected_signer: not recorded)"* ]]
}

@test "AS2: a tree whose roots all carry the block is silent but for the summary (exit 0)" {
  _root Lab/B "$SIGN
$BLOCK"; _mod Lab/B ModB 'expected_signer: CodeSigning'
  _root Lab/C 'plugins { id("java") }'; _mod Lab/C ModC 'expected_signer: unknown'
  run "$AUDIT" "$T"
  [ "$status" -eq 0 ]
  [ "$output" = "audit-signing-roots: 0 gradle roots without the niagaraSigning block, of 2 audited" ]
}

@test "AS3: a root shared by two modules is listed once" {
  _root Lab/A "$SIGN"; _mod Lab/A ModA 'expected_signer: CodeSigning'; _mod Lab/A ModA2 'expected_signer: unknown'
  run "$AUDIT" "$T"
  [ "$status" -eq 1 ]
  [ "$(grep -c 'NO-SIGNING-BLOCK' <<< "$output")" -eq 1 ]
  [[ "$output" == *"1 gradle root without the niagaraSigning block, of 1 audited"* ]]
}

@test "AS4: a directory with no BUILD-STATE.md module audits nothing (exit 3)" {
  mkdir -p "$T/empty"
  run "$AUDIT" "$T/empty"
  [ "$status" -eq 3 ]
  [[ "$output" == *"no module (BUILD-STATE.md) under $T/empty"* ]]
}

@test "AS5: no argument is usage (exit 2); a directory that is not there is exit 3" {
  run "$AUDIT"
  [ "$status" -eq 2 ]
  [[ "$output" == *"usage: audit-signing-roots.sh <client-dir>..."* ]]
  run "$AUDIT" "$T/none"
  [ "$status" -eq 3 ]
  [[ "$output" == *"not a directory: $T/none"* ]]
}

@test "AS6: the audit writes nothing into the tree it reads" {
  _root Lab/A "$SIGN"; _mod Lab/A ModA 'expected_signer: CodeSigning'
  before=$(cd "$T" && find . -type f | sort | xargs cksum)
  run "$AUDIT" "$T"
  after=$(cd "$T" && find . -type f | sort | xargs cksum)
  [ "$before" = "$after" ]
}

@test "AS7: argument order, sorted states, first signer and clean module counts survive overlapping roots" {
  _root 'Z Lab' "$SIGN"
  _mod 'Z Lab' ModZ 'expected_signer: other'
  _mod 'Z Lab' ModA $' expected_signer: skip\nexpected_signer:\tFirst.A_2-x!note\nexpected_signer: later'
  _root A "$SIGN"; _mod A ModA ''
  _root B 'plugins { id("java") }'; _mod B One ''; _mod B Two ''
  cd "$T"
  run --separate-stderr "$AUDIT" './Z Lab/' . .
  [ "$status" -eq 1 ]
  [ "$stderr" = '' ]
  [ "$output" = 'NO-SIGNING-BLOCK  ./Z Lab/build.gradle.kts  (expected_signer: First.A_2-x)
NO-SIGNING-BLOCK  ./A/build.gradle.kts  (expected_signer: not recorded)
audit-signing-roots: 2 gradle roots without the niagaraSigning block, of 4 audited' ]
}

@test "AS11: the shared root keeps the locale's first signer for mixed-case modules" {
  _root Lab "$SIGN"
  _mod Lab alpha 'expected_signer: AlphaKey'
  _mod Lab Zulu 'expected_signer: ZuluKey'
  local first
  first=$(printf '%s\n' alpha/BUILD-STATE.md Zulu/BUILD-STATE.md | sort | head -1)
  case "$first" in
    alpha/*) first=AlphaKey ;;
    Zulu/*) first=ZuluKey ;;
    *) return 1 ;;
  esac
  run --separate-stderr "$AUDIT" "$T"
  [ "$status" -eq 1 ]
  [ "$stderr" = '' ]
  [ "$output" = "NO-SIGNING-BLOCK  $T/Lab/build.gradle.kts  (expected_signer: $first)
audit-signing-roots: 1 gradle root without the niagaraSigning block, of 1 audited" ]
}

@test "AS8: prune only below each argument; never follow symlinks or skip *-worktrees" {
  local name
  for name in .hidden node_modules build sample-worktrees; do
    _root "$name" "$SIGN"; _mod "$name" Mod ''
  done
  ln -s "$T/.hidden" "$T/link"
  run --separate-stderr "$AUDIT" "$T" "$T/build"
  [ "$status" -eq 1 ]
  [ "$stderr" = '' ]
  [ "$output" = "NO-SIGNING-BLOCK  $T/sample-worktrees/build.gradle.kts  (expected_signer: not recorded)
NO-SIGNING-BLOCK  $T/build/build.gradle.kts  (expected_signer: not recorded)
audit-signing-roots: 2 gradle roots without the niagaraSigning block, of 2 audited" ]
}

@test "AS9: all directories validated up front; a later lint error preserves prior rows but no summary" {
  _root A "$SIGN"; _mod A Mod ''
  mkdir -p "$T/bad"; touch "$T/bad/BUILD-STATE.md"
  run --separate-stderr "$AUDIT" "$T/A" "$T/missing"
  [ "$status" -eq 3 ]
  [ "$output" = '' ]
  [ "$stderr" = "audit-signing-roots: not a directory: $T/missing" ]
  run --separate-stderr "$AUDIT" "$T/A" "$T/bad"
  [ "$status" -eq 3 ]
  [ "$output" = "NO-SIGNING-BLOCK  $T/A/build.gradle.kts  (expected_signer: not recorded)" ]
  [ "$stderr" = "audit-signing-roots: lint-structure could not run on $T/bad:
ERROR  lint-structure  $T/bad  no module profiles found (no *-rt/-ux/-wb/-se/-doc or build-file sub-directory: wrong path or not a module root)" ]
}

@test "AS10: launcher checks usage, kit lint and Go helper in order" {
  local kit="$BATS_TEST_TMPDIR/kit" script=scripts/audit-signing-roots.sh
  mkdir -p "$kit/scripts/lib" "$kit/build-n4-module-kit/toolbelt" "$T"
  cp "$AUDIT" "$kit/$script"
  cp "$REPO/scripts/lib/cli.sh" "$kit/scripts/lib/"
  run --separate-stderr "$kit/$script"
  [ "$status" -eq 2 ]
  [ "$output" = '' ]
  [ "$stderr" = 'usage: audit-signing-roots.sh <client-dir>...' ]
  run --separate-stderr "$kit/$script" "$T"
  [ "$status" -eq 3 ]
  [ "$output" = '' ]
  [ "$stderr" = "audit-signing-roots: lint-structure.sh not found at $kit/scripts/../build-n4-module-kit/toolbelt/lint-structure.sh" ]
  cp "$REPO/build-n4-module-kit/toolbelt/lint-structure.sh" "$kit/build-n4-module-kit/toolbelt/"
  run --separate-stderr "$kit/$script" "$T"
  [ "$status" -eq 3 ]
  [ "$output" = '' ]
  [ "$stderr" = "audit-signing-roots: no Go module at $kit/go (go-tool.sh missing)" ]
}
