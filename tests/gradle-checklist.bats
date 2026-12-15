#!/usr/bin/env bats
# The copy checklist of types/structure.md ("Gradle files of a module"): every part script of the fixtures and the
# templates carries the same blocks, and every fixture root carries the vendor and signing blocks. There is no
# convention plugin, so this is what keeps the copies from drifting apart.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  # A part script is <MOD>-<profile>.gradle.kts; the signing-*.gradle.kts snippets and the roots are not parts.
  PARTS="$(find "$KIT/fixtures" "$KIT/templates" -type f \
    \( -name '*-rt.gradle.kts' -o -name '*-ux.gradle.kts' -o -name '*-wb.gradle.kts' -o -name '*-doc.gradle.kts' \) | sort)"
  ROOTS="$(find "$KIT/fixtures" -maxdepth 2 -type f -name build.gradle.kts | sort)"
}

# missing_in_parts <fixed string>: fails, naming the part scripts that lack the string.
missing_in_parts() {
  local f missing=""
  for f in $PARTS; do
    grep -qF -- "$1" "$f" || missing="$missing ${f#"$KIT"/}"
  done
  [ -z "$missing" ] || { echo "no '$1' in:$missing"; return 1; }
}

@test "GC0: the checklist finds the part scripts it is meant to check" {
  [ "$(printf '%s\n' "$PARTS" | wc -l)" -ge 18 ]
  [ "$(printf '%s\n' "$ROOTS" | wc -l)" -eq 4 ]
}

@test "GC1: every part script applies the module, signing and niagara_home repositories plugins" {
  missing_in_parts 'id("com.tridium.niagara-module")'
  missing_in_parts 'id("com.tridium.niagara-signing")'
  missing_in_parts 'id("com.tridium.convention.niagara-home-repositories")'
}

@test "GC2: bajadoc, jacoco and the annotation processors come together or not at all" {
  local f n bad=""
  for f in $PARTS; do
    n="$(grep -cF -e 'id("com.tridium.bajadoc")' -e 'id("com.tridium.niagara-jacoco")' \
      -e 'id("com.tridium.niagara-annotation-processors")' "$f" || true)"
    if [ "$n" -ne 0 ] && [ "$n" -ne 3 ]; then bad="$bad ${f#"$KIT"/}"; fi
  done
  [ -z "$bad" ] || { echo "a part carries only some of the three:$bad"; false; }
}

@test "GC3: every part script has a description and a moduleManifest with the module name and the profile" {
  missing_in_parts 'description = "'
  missing_in_parts 'moduleManifest {'
  missing_in_parts 'moduleName.set("'
  missing_in_parts 'runtimeProfile.set('
  missing_in_parts 'import com.tridium.gradle.plugins.module.util.ModulePart.RuntimeProfile.*'
}

@test "GC4: every fixture root carries the vendor block and the signing block" {
  local f p missing=""
  for f in $ROOTS; do
    for p in 'id("com.tridium.vendor")' 'id("com.tridium.niagara-signing")' \
      'id("com.tridium.convention.niagara-home-repositories")' 'defaultVendor("' 'defaultModuleVersion("' \
      'allowDefaultProfile.set(false)' 'providers.gradleProperty("niagaraSigningAlias")' \
      'providers.gradleProperty("niagaraSigningProfile")'; do
      grep -qF -- "$p" "$f" || missing="$missing ${f#"$KIT"/}:$p"
    done
  done
  [ -z "$missing" ] || { echo "missing:$missing"; false; }
}

@test "GC5: the copyright holder of every part script and fixture root is Example" {
  local f bad=""
  for f in $PARTS $ROOTS; do
    grep -qE '^ \* Copyright [0-9]{4} Example\. All Rights Reserved\.$' "$f" || bad="$bad ${f#"$KIT"/}"
  done
  [ -z "$bad" ] || { echo "another holder, or no header, in:$bad"; false; }
}
