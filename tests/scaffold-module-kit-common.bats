#!/usr/bin/env bats
# scaffold-module and kit-common (#1572): the dashboard and the service module call the shared cores of the
# kitCommon module instead of carrying their own copy; the scaffold emits the module beside the module's own root
# and the dependency on it. Shared setup (the Go binary, KIT, SC, OUT): tests/lib/scaffold-setup.bash.
# No test here skips: a missing javac or JUnit is a broken setup and fails.

load lib/scaffold-setup

need_java() {
  command -v javac >/dev/null 2>&1 || { echo "javac is not on PATH"; false; }
  [ -n "$(find "$HOME/.gradle" -name 'junit-4.13.2.jar' 2>/dev/null | head -1)" ] || { echo "junit-4.13.2.jar not in ~/.gradle"; false; }
}

emit() { # emit <type> -> ColdBox under $OUT/<type>; M the module root, KC the kitCommon root
  local sample=()
  [ "$1" != service ] || sample=(--with-sample export)   # only the service's export sample calls kitCommon (#1747)
  run "$SC" ColdBox "$OUT/$1" --type "$1" --vendor Acme "${sample[@]}"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  M="$OUT/$1/ColdBox/ColdBox"
  KC="$OUT/$1/ColdBox/kitCommon"
}

@test "KC1: dashboard and the service export sample emit the kitCommon module under the vendor's package; no other type does" {
  # Named mutation: drop `kitCommonOverlay` from the overlay list in command.go -> the module is missing.
  for t in dashboard service; do
    emit "$t"
    P="$KC/kitCommon-rt/src/com/acme/kitCommon/model"
    for f in BoundedExecutor CsvCell KitCommon LoginScreen SafePaths; do
      [ -f "$P/$f.java" ] || { echo "$t: missing $f.java"; false; }
    done
    for f in kitCommon-rt.gradle.kts module-include.xml module-permissions.xml CHANGELOG.md UPGRADE.md; do
      [ -f "$KC/kitCommon-rt/$f" ] || { echo "$t: missing $f"; false; }
    done
    [ -f "$KC/MODULE-MAP.md" ]
    [ -f "$KC/kitCommon-rt/srcTest/test/com/acme/kitCommon/model/CsvCellTest.java" ]
    run grep -rIl -e 'com\.example' -e 'Example' -e ModuleA "$KC"
    [ "$status" -eq 1 ] || { echo "$t: a template token is left: $output"; false; }
  done
  for t in logic driver library; do
    emit "$t"
    [ ! -e "$KC" ] || { echo "$t got kitCommon"; false; }
    run grep -rIl kitCommon "$OUT/$t/ColdBox"
    [ "$status" -eq 1 ] || { echo "$t mentions kitCommon: $output"; false; }
  done
}

@test "KC2: the -rt gradle file of both types depends on kitCommon-rt, and the part builds for Java 8 with a version" {
  for t in dashboard service; do
    emit "$t"
    grep -q 'api(project(":kitCommon-rt"))' "$M/ColdBox-rt/ColdBox-rt.gradle.kts" || { echo "$t: no dependency"; false; }
  done
  grep -q 'moduleName.set("kitCommon")' "$KC/kitCommon-rt/kitCommon-rt.gradle.kts"
  grep -q 'options.release.set(8)' "$KC/kitCommon-rt/kitCommon-rt.gradle.kts"
  grep -q 'MANAGE_EXECUTION' "$KC/kitCommon-rt/module-permissions.xml"
  version="$(sed -n 's/.*VERSION = "\([0-9.]*\)".*/\1/p' "$KC/kitCommon-rt/src/com/acme/kitCommon/model/KitCommon.java")"
  [[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]
  grep -q "^## $version\$" "$KC/kitCommon-rt/CHANGELOG.md"
  grep -q "^## $version\$" "$KC/kitCommon-rt/UPGRADE.md"
}

@test "KC3: both roots stay silent under lint-module-map and lint-structure, on both types" {
  for t in dashboard service; do
    emit "$t"
    for root in "$M" "$KC"; do
      run "$KIT/toolbelt/lint-module-map.sh" "$root"
      [ "$status" -eq 0 ] || { echo "$t $root: $output"; false; }
      [ -z "$output" ] || { echo "$t $root: $output"; false; }
      run "$KIT/toolbelt/lint-structure.sh" "$root"
      [ "$status" -eq 0 ] || { echo "$t $root: $output"; false; }
    done
  done
}

@test "KC4: the cores' pure tests and the adapters' pure tests pass from the emitted group" {
  need_java
  for t in dashboard service; do
    emit "$t"
    run env -u NIAGARA_HOME "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$KC/kitCommon-rt"
    [ "$status" -eq 0 ] || { echo "$t part: $output"; false; }
    [[ "$output" == *"6 classes, "*" tests, 0 failures"* ]] || { echo "$output"; false; }
    if [ "$t" = service ]; then
      run env -u NIAGARA_HOME "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$M/ColdBox-rt"
      [ "$status" -eq 0 ] || { echo "$t rt: $output"; false; }
      [[ "$output" == *"1 classes, "*" tests, 0 failures"* ]] || { echo "$output"; false; }
      continue
    fi
    # the dashboard's rt part also holds station tests that need Baja: run the adapters' tests by class
    for c in LoginAssetsTest LoginRedirectTest SchemeChoiceTest; do
      run env -u NIAGARA_HOME "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" "$M/ColdBox-rt" "com.acme.ColdBox.login.model.$c"
      [ "$status" -eq 0 ] || { echo "$c: $output"; false; }
      [[ "$output" == *"OK ("* ]] || { echo "$output"; false; }
    done
  done
}

@test "KC5: the adapters delegate to the cores and no longer carry the rules themselves" {
  # Named mutation: restore the inline NUMBER pattern in the export model -> the first check fails.
  emit service
  ! grep -q 'NUMBER' "$M/ColdBox-rt/src/com/acme/ColdBox/model/ColdBoxExport.java" || { echo "inline CSV rule"; false; }
  grep -q 'CsvCell.quote(' "$M/ColdBox-rt/src/com/acme/ColdBox/model/ColdBoxExport.java"
  emit dashboard
  L="$M/ColdBox-rt/src/com/acme/ColdBox/login/model"
  grep -q 'LoginScreen.digestOnly(' "$L/SchemeChoice.java"
  grep -q 'SafePaths.dashboardTarget(' "$L/LoginRedirect.java"
  grep -q 'SafePaths.isUnsafeAssetPath(' "$L/LoginAssets.java"
  ! grep -q 'SAFE_PAGE' "$L/LoginRedirect.java" || { echo "inline redirect rule"; false; }
}

@test "KC6: report-module --lint-only stays clean on the kitCommon root of both types" {
  for t in dashboard service; do
    emit "$t"
    run "$KIT/toolbelt/report-module.sh" --lint-only "$KC"
    [ "$status" -eq 0 ] || { echo "$t: exit $status"; echo "$output"; false; }
    [[ "$output" == *" · 0 FAIL · "*"->  CLEAN"* ]] || { echo "$t: $output"; false; }
  done
}

@test "KC7: the part is documented: README, version, changelog, the types' doctrine and the build loop" {
  K="$KIT/templates/kit-common"
  [ -f "$K/README.md" ]
  grep -q 'kitCommon' "$KIT/types/dashboard.md"
  grep -q 'kitCommon' "$KIT/types/service.md"
  grep -q 'kitCommon' "$KIT/types/utility-lib.md"
}
