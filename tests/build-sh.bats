#!/usr/bin/env bats
# Tests for build-n4-module-kit/toolbelt/build.sh — preflight, profile selection, gate call.
# gradle is never run: a fake gradlew records its argv. verify-module.sh is stubbed to isolate build.sh.

load helpers/n4-fixtures

load helpers/symroot   # assert_symroot_same <dir> <cmd...> (issue #329)

load helpers/prebuild

# The script is the launcher of go/cmd/build-module: build the binary once, with the real environment, so a case that
# changes HOME never pays the build with a fresh Go cache. [ev: retro go-toolbelt-small-port Δ4]
setup_file() {
  local root; root="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime via root
  . "$root/go/go-tool.sh"
  go_tool_bin_once "$root/go" build-module
}

setup() {
  TMPDIR_T="$(mktemp -d)"; export TMPDIR_T
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  # link build.sh next to a stub gate so the sibling lookup resolves to the stub: the launcher follows the link
  # to find the Go module (../../go) and takes its siblings from the directory of the invoked path (this one).
  mkdir -p "$TMPDIR_T/kit"; ln -s "$KIT/toolbelt/build.sh" "$TMPDIR_T/kit/build.sh"
  # build.sh takes lib/werror.init.gradle relative to its own dir — copy the real lib/ alongside the linked
  # build.sh so that sibling lookup resolves too.
  mkdir -p "$TMPDIR_T/kit/lib"
  cp "$KIT"/toolbelt/lib/*.gradle "$TMPDIR_T/kit/lib/"
  # shellcheck disable=SC2016
  # why: $* and ${FAKE_VERIFY_EXIT} must reach the generated stub unexpanded
  printf '#!/usr/bin/env bash\nprintf "%%s\\n" "$*" > "%s/verify.args"\nexit "${FAKE_VERIFY_EXIT:-0}"\n' "$TMPDIR_T" > "$TMPDIR_T/kit/verify-module.sh"
  chmod +x "$TMPDIR_T/kit/verify-module.sh"
  # Stub preflight.sh + report-module.sh next to build.sh so the $HERE lookups resolve to
  # stubs (isolate build.sh). Default exit 0; override with FAKE_PREFLIGHT_EXIT / FAKE_REPORT_EXIT.
  # shellcheck disable=SC2016
  # why: ${FAKE_PREFLIGHT_EXIT} must reach the generated stub unexpanded
  printf '#!/usr/bin/env bash\nexit "${FAKE_PREFLIGHT_EXIT:-0}"\n' > "$TMPDIR_T/kit/preflight.sh"
  chmod +x "$TMPDIR_T/kit/preflight.sh"
  # shellcheck disable=SC2016
  # why: ${FAKE_REPORT_EXIT} must reach the generated stub unexpanded
  printf '#!/usr/bin/env bash\nexit "${FAKE_REPORT_EXIT:-0}"\n' > "$TMPDIR_T/kit/report-module.sh"
  chmod +x "$TMPDIR_T/kit/report-module.sh"
  B_RAW="$TMPDIR_T/kit/build.sh"   # never opted in: the BS-home-guard tests call this one
  # The fake nh below stands for a real install that these tests deliberately build into (the drift gate and the
  # restore paths read its modules/), so $B opts in with --install-into-home; exec keeps $0 = build.sh.
  printf '#!/usr/bin/env bash\nexec "%s" --install-into-home "$@"\n' "$B_RAW" > "$TMPDIR_T/kit/build-into-home.sh"
  chmod +x "$TMPDIR_T/kit/build-into-home.sh"
  B="$TMPDIR_T/kit/build-into-home.sh"
  ROOT="$TMPDIR_T/mod"; mkdir -p "$ROOT"
  make_profile "$ROOT" Foo rt 1; make_profile "$ROOT" Foo ux 1; make_profile "$ROOT" Foo wb 0
  make_fake_gradlew "$ROOT"
  make_niagara_home "$TMPDIR_T/nh" 7.6.17
  mkdir -p "$TMPDIR_T/j8"; export JAVA8="$TMPDIR_T/j8"
  export BUILD_N4_KIT_CHECK=0   # the kit freshness check (tests K1-K4 below) would fetch from origin on every case
}
teardown() { rm -rf "$TMPDIR_T"; }

@test "B1: stub -wb (gradle file, no sources) is skipped; rt+ux get clean+slotomatic+jar on Java 8 (ModuleB-wb regression)" {
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" == *"skipping Foo-wb"* ]]
  args="$(cat "$TMPDIR_T/gradlew.calls.log")"
  [[ "$args" == *":Foo-rt:clean :Foo-rt:slotomatic :Foo-rt:jar :Foo-ux:clean :Foo-ux:slotomatic :Foo-ux:jar"* ]]
  [[ "$args" != *":Foo-wb:"* ]]
  [[ "$args" == *"-Porg.gradle.java.installations.paths=$TMPDIR_T/j8"* ]]
  [[ "$args" == *"-Pniagara_home=$TMPDIR_T/nh"* ]]
}

@test "B2: no args prints usage and exits 2 (bare \${1:?} abort)" {
  run "$B"
  [ "$status" -eq 2 ]
  [[ "$output" == *"Usage:"* ]]
  [ ! -e "$TMPDIR_T/gradlew.calls.log" ]
}

@test "B3: a target without etc/m2 exits 10 before gradle (plugin-not-found failure)" {
  mkdir -p "$TMPDIR_T/fake"
  run "$B" "$ROOT" Foo "$TMPDIR_T/fake"
  [ "$status" -eq 10 ]
  [[ "$output" == *"not a niagara_home"* ]]
  [ ! -e "$TMPDIR_T/gradlew.calls.log" ]
}

@test "B4: --profiles overrides detection entirely (only rt tasks run)" {
  run "$B" --profiles rt "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  args="$(cat "$TMPDIR_T/gradlew.calls.log")"
  [[ "$args" == *":Foo-rt:jar"* ]] && [[ "$args" != *":Foo-ux:"* ]] && [[ "$args" != *":Foo-wb:"* ]]
}

@test "B5: verify-module.sh runs after gradle with --src, --target-version and the jars; its failure exits 50 (gate skip)" {
  run "$B" --target-version 4.14 --plugin-version 7.6.17 "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  v="$(cat "$TMPDIR_T/verify.args")"
  [[ "$v" == *"--src $ROOT/Foo"* ]]
  [[ "$v" == *"--target-version 4.14"* ]]
  [[ "$v" == *"Foo-rt/build/libs/Foo-rt.jar"* ]]
  [[ "$v" == *"Foo-ux/build/libs/Foo-ux.jar"* ]]
  [[ "$(cat "$TMPDIR_T/gradlew.calls.log")" == *"-PniagaraPluginVersion=7.6.17"* ]]
  FAKE_VERIFY_EXIT=1 run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 50 ]
  [[ "$output" == *"do not deploy"* ]]
}

@test "B6: gradle failure exits 30 and the gate is not invoked" {
  FAKE_GRADLEW_EXIT=1 run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 30 ]
  [ ! -e "$TMPDIR_T/verify.args" ]
}

@test "B7: --help prints only the header comment, no code line leaks (usage sed range drift)" {
  run "$B" --help
  [ "$status" -eq 0 ]
  [[ "$output" == *"Usage:"* ]]
  [[ "$output" != *"set -euo pipefail"* ]]
  [[ "$output" != *"usage()"* ]]
}

# ================= Campaign 3 C3-PR2 (RED-first) =================
# Three owed build.sh impls. Each mutation-bites; fake gradlew logs argv (setup), verify-module stubbed.

@test "B8 (lesson B6, module-palette-and-build-target): auto-detect the plugin version from the module's OWN gradle files" {
  # gradle.properties can lie about the target, but the pinned niagara plugin version is the module's own
  # config — build.sh must read it and forward -PniagaraPluginVersion WITHOUT requiring --plugin-version.
  printf 'niagaraPluginVersion=7.6.22\n' > "$ROOT/gradle.properties"
  make_niagara_home "$TMPDIR_T/nh" 7.6.22                   # the home ships the pin (else it would pick the one it ships)
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"                       # NO --plugin-version
  [ "$status" -eq 0 ]
  [[ "$(cat "$TMPDIR_T/gradlew.calls.log")" == *"-PniagaraPluginVersion=7.6.22"* ]]   # detected, not empty
  # explicit --plugin-version still WINS over the detected one (precedence)
  : > "$TMPDIR_T/gradlew.calls.log"
  run "$B" --plugin-version 7.3.40 "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$(cat "$TMPDIR_T/gradlew.calls.log")" == *"-PniagaraPluginVersion=7.3.40"* ]]
  [[ "$(cat "$TMPDIR_T/gradlew.calls.log")" != *"7.6.22"* ]]
}

@test "B8-pick (Δ29): a pin the home does not ship is replaced by the one plugin version it does, with a NOTICE naming both" {
  # [ev: retro client-e-dashboard-live-check Δ29] setup's nh ships only 7.6.17. Mutation: drop the pick -> gradle gets 7.6.22.
  printf 'niagaraPluginVersion=7.6.22\n' > "$ROOT/gradle.properties"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" == *"NOTICE"*"niagaraPluginVersion=7.6.22 is not under"*"using 7.6.17"* ]]
  [[ "$(cat "$TMPDIR_T/gradlew.calls.log")" == *"-PniagaraPluginVersion=7.6.17"* ]]
}

@test "B8-pick-several (Δ29): a pin the home does not ship, with several shipped, exits 10 naming the pin and the versions, before gradle" {
  make_niagara_home "$TMPDIR_T/nh" 7.6.22
  printf 'niagaraPluginVersion=7.3.40\n' > "$ROOT/gradle.properties"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 10 ]
  [[ "$output" == *"niagaraPluginVersion=7.3.40 is not under"* ]]
  [[ "$output" == *"it ships 7.6.17, 7.6.22"* ]]
  [ ! -e "$TMPDIR_T/gradlew.calls.log" ]
}

@test "B8-pick-override (Δ29): an explicit --plugin-version is never replaced by the pick" {
  printf 'niagaraPluginVersion=7.6.22\n' > "$ROOT/gradle.properties"
  run "$B" --plugin-version 7.3.40 "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" != *"NOTICE — niagaraPluginVersion"* ]]
  [[ "$(cat "$TMPDIR_T/gradlew.calls.log")" == *"-PniagaraPluginVersion=7.3.40"* ]]
}

@test "B9 (lesson B7, dashboardpan-ux-direct-build): walk UP to the gradle root when ROOT has no ./gradlew (nested multi-project)" {
  # A client repo keeps ./gradlew at the repo root; the module dir passed as ROOT has none.
  # Today build.sh exits 10 'no executable ./gradlew'; it must walk up to find gradlew + settings.gradle*.
  proj="$TMPDIR_T/proj"; mkdir -p "$proj"; make_fake_gradlew "$proj"; : > "$proj/settings.gradle.kts"
  root2="$proj/client"; mkdir -p "$root2"; make_profile "$root2" Foo rt 1
  run "$B" "$root2" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$(cat "$TMPDIR_T/gradlew.calls.log")" == *":Foo-rt:jar"* ]]   # gradle ran from the resolved root
}

@test "B10 (lesson soft-start): a modules/<jar> clean-lock prints an ACTIONABLE message + distinct exit 31, not a raw exit 30" {
  # A running station locks modules/<mod>.jar so :clean fails with an IOException. build.sh must detect
  # that specific failure and tell the operator how to fix it (free the lock / build/libs / mirror),
  # instead of the generic 'gradle failed' exit 30.
  cat > "$ROOT/gradlew" <<'GRADLEW'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$TMPDIR_T/gradlew.calls.log"
echo "> Task :Foo-rt:clean FAILED" >&2
echo "Unable to delete file '$TMPDIR_T/nh/modules/Foo-rt.jar'" >&2
exit 1
GRADLEW
  chmod +x "$ROOT/gradlew"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 31 ]                                   # distinct from generic gradle-fail 30
  { [[ "$output" == *"locked"* ]] || [[ "$output" == *"Unable to delete"* ]]; }
  { [[ "$output" == *"Workbench"* ]] || [[ "$output" == *"mirror"* ]] || [[ "$output" == *"build/libs"* ]]; }
  [ ! -e "$TMPDIR_T/verify.args" ]                       # gate not reached on a failed build
}

# ---------------------------------------------------------------------------
# Campaign 8 PR14 — exit-31 regression pin: a running station holds a lock on modules/<jar>, so gradle
# :clean cannot delete it. build.sh (:82-88) detects the "Unable to delete ...modules/...jar" gradle
# message and exits 31 with a mirror-niagara-home.sh hint (never a bare 30). Green-on-arrival regression
# guard; the named mutation below proves it bites. The lock is SIMULATED via a fake gradlew — the real
# Niagara home is never touched.
@test "BS-lock: :clean blocked by a station lock on modules/<jar> -> exit 31 (not 30)" {
  printf '#!/usr/bin/env bash\necho "Unable to delete %s/modules/Foo-rt.jar"\nexit 1\n' "$TMPDIR_T/nh" > "$ROOT/gradlew"
  chmod +x "$ROOT/gradlew"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 31 ]
  [[ "$output" == *"locked"* ]]
  # NAMED MUTATION: delete the `Unable to delete ...` branch in build.sh -> this exits 30, so BS-lock fails.
}

@test "BS-lock-hint: the exit-31 message points the operator at mirror-niagara-home.sh" {
  printf '#!/usr/bin/env bash\necho "Unable to delete %s/modules/Foo-rt.jar"\nexit 1\n' "$TMPDIR_T/nh" > "$ROOT/gradlew"
  chmod +x "$ROOT/gradlew"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [[ "$output" == *"mirror-niagara-home.sh"* ]]
}

# BS-gradlew-hint: when no executable gradlew is found, the error message must include
# a "try: chmod +x" hint pointing at the module root, so the operator knows what to fix.
# Named mutation: remove the hint echo line -> BS-gradlew-hint fails (hint absent from output).
@test "BS-gradlew-hint: no-gradlew error prints chmod +x hint (D-build-hardening)" {
  rm "$ROOT/gradlew"    # remove the fake gradlew so the check triggers
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 10 ]
  [[ "$output" == *"chmod +x"* ]]
}

# BS-plugin-m2-warn: when the gradlePluginVersion in settings.gradle.kts is absent from
# the niagara_home etc/m2 tree, build.sh must print a WARN (never fail the build).
# make_niagara_home creates the m2 dir for a specific plugin version (7.6.17 in setup);
# a settings.gradle.kts with a different version (9.9.9) will not be found.
# Named mutation: remove the plugin m2 WARN block -> BS-plugin-m2-warn fails (WARN absent).
@test "BS-plugin-m2-warn: settings.gradle.kts gradlePluginVersion absent from m2 emits WARN (non-fatal)" {
  # Write a settings.gradle.kts with a version NOT in the m2 (setup installs 7.6.17)
  printf 'val gradlePluginVersion: String = "9.9.9"\n' > "$ROOT/settings.gradle.kts"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]   # WARN only — build is not failed
  [[ "$output" == *"WARN"* ]] && [[ "$output" == *"9.9.9"* ]]
}

# Automation audit PR-B: build.sh auto-chains preflight (start) + report-module (end).
@test "BS-preflight-fail: a preflight FAIL (exit 1) aborts before gradle with exit 10" {
  FAKE_PREFLIGHT_EXIT=1 run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 10 ]
  [ ! -e "$TMPDIR_T/gradlew.calls.log" ]   # preflight blocks before gradle
}

@test "BS-preflight-skip: --no-preflight bypasses a failing preflight and the build proceeds" {
  FAKE_PREFLIGHT_EXIT=1 run "$B" --no-preflight "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [ -e "$TMPDIR_T/gradlew.calls.log" ]      # gradle ran despite the failing preflight stub
}

@test "BS-report-fail: a report-module FAIL (exit 1) after a passing verify gate exits 50 (not hand-off-ready)" {
  FAKE_REPORT_EXIT=1 run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 50 ]
  [[ "$output" == *"report-module"* ]]
}

@test "BS-report-skip: --no-report skips the report-module gate; a passing verify exits 0" {
  FAKE_REPORT_EXIT=1 run "$B" --no-report "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
}

# ================= Δ7 (retro panccadia-defrost-sequencing-hmi-reload-deltas) =================
# Build-location precheck: WARN (non-fatal) when gradle-root or niagara_home is on a WSL
# 9p/drvfs mount. N4_FSTYPE_MOUNTS_FILE (go/internal/fstype) overrides `df -T` with a
# /proc/mounts-formatted fixture so these tests never depend on the host's real mounts.

@test "BS-9p-warn-root: gradle-root on a 9p/drvfs mount -> WARN (non-fatal), build still proceeds" {
  MOUNTS="$TMPDIR_T/mounts-root"
  printf '%s\n' "drvfs $ROOT drvfs rw 0 0" > "$MOUNTS"
  N4_FSTYPE_MOUNTS_FILE="$MOUNTS" run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN"* ]]
  [[ "$output" == *"drvfs"* ]]
  [[ "$output" == *"gradle-root"* ]]
  [ -e "$TMPDIR_T/gradlew.calls.log" ]   # WARN is non-fatal — the build still ran
}

@test "BS-9p-warn-nh: niagara_home on a 9p mount -> WARN naming niagara_home" {
  MOUNTS="$TMPDIR_T/mounts-nh"
  printf '%s\n' "9p $TMPDIR_T/nh 9p rw 0 0" > "$MOUNTS"
  N4_FSTYPE_MOUNTS_FILE="$MOUNTS" run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN"* ]]
  [[ "$output" == *"9p"* ]]
  [[ "$output" == *"niagara_home"* ]]
}

@test "BS-9p-none: no 9p/drvfs mount -> no build-location WARN" {
  MOUNTS="$TMPDIR_T/mounts-none"
  printf '%s\n' "ext4 / ext4 rw 0 0" > "$MOUNTS"
  N4_FSTYPE_MOUNTS_FILE="$MOUNTS" run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" != *"9p/drvfs mount"* ]]
}

# ================= Δ2 (retro panccadia-defrost-sequencing-hmi-reload-deltas) =================
# Deployed-baseline drift gate: a rebuild that changes shipped bytes but leaves the module's
# own vendorVersion unchanged FAILs (exit 51) before the verify gate runs. Software Manager
# compares versions, not bytes, and would otherwise report "Up to Date" and skip the fix
# (the exact CompPan 2.1.0 leon-vs-leon2 trap this retro documents).
#
# _mkjar_ver <jar> <vendorVersion> <payload> — a minimal N4-module-shaped jar with the
# MODULE's OWN vendorVersion on the <module ...> root tag itself (not the <dependency
# name="baja" vendorVersion="..."/> floor) plus one payload file whose content varies the
# scenario. buildMillis is randomized every call, exactly like a real rebuild, to prove the
# gate ignores META-INF noise and only reacts to an ACTUAL shipped-bytes change.
_mkjar_ver() {
  local jar="$1" ver="$2" payload="$3" d
  d="$(mktemp -d)"
  mkdir -p "$d/META-INF"
  printf '<module name="X" vendor="Angeles" vendorVersion="%s" buildMillis="%s%s">\n<dependencies/>\n<types/>\n</module>\n' \
    "$ver" "$RANDOM" "$RANDOM" > "$d/META-INF/module.xml"
  printf '%s' "$payload" > "$d/payload.txt"
  mkdir -p "$(dirname "$jar")"
  (cd "$d" && zip -q -r "$jar" .)
  rm -rf "$d"
}

@test "BS-drift-fail: rebuild changes shipped bytes but vendorVersion is unchanged -> exit 51 before verify-module runs" {
  mkdir -p "$TMPDIR_T/nh/modules"
  _mkjar_ver "$TMPDIR_T/nh/modules/Foo-rt.jar" "1.0.0" "old-behavior"
  mkdir -p "$ROOT/Foo/Foo-rt/build/libs"
  _mkjar_ver "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar" "1.0.0" "NEW-behavior-fix"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 51 ]
  [[ "$output" == *"vendorVersion"* ]]
  [[ "$output" == *"Up to Date"* ]]
  [ ! -e "$TMPDIR_T/verify.args" ]   # the verify gate is never reached
}

@test "BS-drift-pass: rebuild changes shipped bytes AND vendorVersion is bumped -> no drift FAIL, verify gate reached" {
  mkdir -p "$TMPDIR_T/nh/modules"
  _mkjar_ver "$TMPDIR_T/nh/modules/Foo-rt.jar" "1.0.0" "old-behavior"
  mkdir -p "$ROOT/Foo/Foo-rt/build/libs"
  _mkjar_ver "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar" "1.0.1" "NEW-behavior-fix"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [ -e "$TMPDIR_T/verify.args" ]
}

@test "BS-drift-identical-content: rebuild with IDENTICAL payload (only buildMillis differs) -> no drift FAIL (false-positive guard)" {
  mkdir -p "$TMPDIR_T/nh/modules"
  _mkjar_ver "$TMPDIR_T/nh/modules/Foo-rt.jar" "1.0.0" "same-behavior"
  mkdir -p "$ROOT/Foo/Foo-rt/build/libs"
  _mkjar_ver "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar" "1.0.0" "same-behavior"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [ -e "$TMPDIR_T/verify.args" ]
}

@test "BS-drift-no-baseline: no jar under modules/ yet (first deploy) -> no drift check, build proceeds" {
  mkdir -p "$ROOT/Foo/Foo-rt/build/libs"
  _mkjar_ver "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar" "1.0.0" "first-ever-build"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [ -e "$TMPDIR_T/verify.args" ]
}

@test "BS-drift-skip-flag: --no-drift-check bypasses a real drift condition" {
  mkdir -p "$TMPDIR_T/nh/modules"
  _mkjar_ver "$TMPDIR_T/nh/modules/Foo-rt.jar" "1.0.0" "old-behavior"
  mkdir -p "$ROOT/Foo/Foo-rt/build/libs"
  _mkjar_ver "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar" "1.0.0" "NEW-behavior-fix"
  run "$B" --no-drift-check "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [ -e "$TMPDIR_T/verify.args" ]
}

# ================= R10 two-part vendorVersion (my-module defaultModuleVersion("1.3")) =================
# Niagara accepts an X.Y module vendorVersion; the gate used to read only X.Y.Z, so a valid two-part
# module was reported "vendorVersion is unreadable" (exit 52). Versions compare numerically per
# component with a missing component = 0, so 1.3 -> 1.3.0 is NOT a bump.
# Mutation: BS-drift-two-part -- reverting _module_own_version's regex to X.Y.Z turns these red (52).
@test "BS-drift-two-part-fail: two-part vendorVersion unchanged with changed bytes -> exit 51 (drift), not 52" {
  mkdir -p "$TMPDIR_T/nh/modules"
  _mkjar_ver "$TMPDIR_T/nh/modules/Foo-rt.jar" "1.3" "old-behavior"
  mkdir -p "$ROOT/Foo/Foo-rt/build/libs"
  _mkjar_ver "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar" "1.3" "NEW-behavior-fix"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 51 ]
  [[ "$output" == *"vendorVersion is still 1.3."* ]]
  [[ "$output" != *"cannot verify"* ]]
}

@test "BS-drift-two-part-pass: two-part vendorVersion bumped (1.3 -> 1.4, 1.3 -> 1.3.1) -> no drift FAIL" {
  mkdir -p "$TMPDIR_T/nh/modules" "$ROOT/Foo/Foo-rt/build/libs"
  for nv in 1.4 1.3.1; do
    _mkjar_ver "$TMPDIR_T/nh/modules/Foo-rt.jar" "1.3" "old-behavior"
    rm -f "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar" "$TMPDIR_T/verify.args"
    _mkjar_ver "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar" "$nv" "NEW-behavior-fix"
    run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
    [ "$status" -eq 0 ]
    [ -e "$TMPDIR_T/verify.args" ]
    rm -f "$TMPDIR_T/nh/modules/Foo-rt.jar"
  done
}

@test "BS-drift-two-part-trailing-zero: 1.3 -> 1.3.0 is the same version (missing component = 0) -> exit 51" {
  # Mutation: BS-drift-version-numeric -- a string comparison sees '1.3' != '1.3.0' as a bump (exit 0).
  mkdir -p "$TMPDIR_T/nh/modules"
  _mkjar_ver "$TMPDIR_T/nh/modules/Foo-rt.jar" "1.3" "old-behavior"
  mkdir -p "$ROOT/Foo/Foo-rt/build/libs"
  _mkjar_ver "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar" "1.3.0" "NEW-behavior-fix"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 51 ]
}

# R10 shared compare (go/internal/vendorversion Cmp): a LOWER vendorVersion than the deployed jar is a WARN row,
# not a FAIL — a deliberate rollback is legitimate — and the build still passes. A differing non-numeric suffix
# is "incomparable" and keeps the gate's earlier reading: a changed version, no FAIL and no WARN.
# Mutation: BS-drift-downgrade -- dropping the Cmp -1 branch loses the WARN row (the run still exits 0).
@test "BS-drift-downgrade: changed bytes with a LOWER vendorVersion (1.4 -> 1.3, 1.10 -> 1.9) -> WARN 'vendorVersion went down', exit 0" {
  mkdir -p "$TMPDIR_T/nh/modules" "$ROOT/Foo/Foo-rt/build/libs"
  for pair in 1.4:1.3 1.10:1.9; do
    _mkjar_ver "$TMPDIR_T/nh/modules/Foo-rt.jar" "${pair%%:*}" "old-behavior"
    rm -f "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar" "$TMPDIR_T/verify.args"
    _mkjar_ver "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar" "${pair##*:}" "NEW-behavior-fix"
    run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
    [ "$status" -eq 0 ]
    [[ "$output" == *"WARN"*"Foo-rt vendorVersion went down (${pair%%:*} -> ${pair##*:})"* ]]
    [ -e "$TMPDIR_T/verify.args" ]
    rm -f "$TMPDIR_T/nh/modules/Foo-rt.jar"
  done
}

@test "BS-drift-up-no-warn: a raised (1.9 -> 1.10) or incomparable-suffix (1.3 -> 1.3-rc) version passes with no downgrade WARN" {
  mkdir -p "$TMPDIR_T/nh/modules" "$ROOT/Foo/Foo-rt/build/libs"
  for pair in 1.9:1.10 1.3:1.3-rc; do
    _mkjar_ver "$TMPDIR_T/nh/modules/Foo-rt.jar" "${pair%%:*}" "old-behavior"
    rm -f "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar"
    _mkjar_ver "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar" "${pair##*:}" "NEW-behavior-fix"
    run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
    [ "$status" -eq 0 ]
    [[ "$output" != *"went down"* ]]
    rm -f "$TMPDIR_T/nh/modules/Foo-rt.jar"
  done
}

@test "BS-drift-dependency-only: only a <dependency vendorVersion> floor, no module version -> exit 52 (fail closed)" {
  mkdir -p "$TMPDIR_T/nh/modules"
  _mkjar_ver "$TMPDIR_T/nh/modules/Foo-rt.jar" "1.3" "old-behavior"
  mkdir -p "$ROOT/Foo/Foo-rt/build/libs"
  d="$(mktemp -d)"; mkdir -p "$d/META-INF"
  printf '<module name="X" vendor="Angeles"><dependencies><dependency name="baja" vendorVersion="4.13"/></dependencies></module>\n' \
    > "$d/META-INF/module.xml"
  printf 'NEW-behavior-fix' > "$d/payload.txt"
  (cd "$d" && zip -q -r "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar" .); rm -rf "$d"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 52 ]
  [[ "$output" == *"new=''"* ]]
}

# ================= R4-drift-gate-not-retry-safe (RDD resilience correction) =================
# The stock make_fake_gradlew stub above never touches modules/, so it cannot exercise the real
# failure mode: gradle's :jar task installs the new jar into modules/ as its OWN last step (see
# build.sh's Δ2 comment), BEFORE the drift FAIL below fires. These two tests use a fake gradlew
# that also performs that install, so a rebuild-then-restore lifecycle can actually be observed.
_mk_gradlew_installs_jar() {
  # Simulates gradle's :jar step installing the already-built Foo-rt.jar (planted by the test via
  # _mkjar_ver) into niagara_home/modules/ as its last step.
  cat > "$ROOT/gradlew" <<GRADLEW
#!/usr/bin/env bash
printf '%s\n' "\$*" >> "$TMPDIR_T/gradlew.calls.log"
cp -p "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar" "$TMPDIR_T/nh/modules/Foo-rt.jar"
exit 0
GRADLEW
  chmod +x "$ROOT/gradlew"
}

@test "BS-drift-restore: a drift FAIL restores modules/<jar> byte-identical to the pre-build baseline" {
  mkdir -p "$TMPDIR_T/nh/modules"
  _mkjar_ver "$TMPDIR_T/nh/modules/Foo-rt.jar" "1.0.0" "old-behavior"
  cp "$TMPDIR_T/nh/modules/Foo-rt.jar" "$TMPDIR_T/pre-build-baseline.jar"
  mkdir -p "$ROOT/Foo/Foo-rt/build/libs"
  _mkjar_ver "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar" "1.0.0" "NEW-behavior-fix"
  _mk_gradlew_installs_jar
  run "$B" --profiles rt "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 51 ]
  [[ "$output" == *"Restored"* ]]
  cmp -s "$TMPDIR_T/nh/modules/Foo-rt.jar" "$TMPDIR_T/pre-build-baseline.jar"
}

@test "BS-drift-retry-safe: a SECOND run after a drift FAIL still FAILs (R4-drift-gate-not-retry-safe)" {
  mkdir -p "$TMPDIR_T/nh/modules"
  _mkjar_ver "$TMPDIR_T/nh/modules/Foo-rt.jar" "1.0.0" "old-behavior"
  mkdir -p "$ROOT/Foo/Foo-rt/build/libs"
  _mkjar_ver "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar" "1.0.0" "NEW-behavior-fix"
  _mk_gradlew_installs_jar
  run "$B" --profiles rt "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 51 ]
  # SECOND run, same inputs, same not-actually-rebuilt build/libs jar (a deterministic rebuild
  # reproduces identical non-META-INF bytes) — without the restore above, part 1 would snapshot
  # the NEW jar gradle just installed as ITS OWN baseline and this would silently exit 0.
  run "$B" --profiles rt "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 51 ]
  [[ "$output" == *"vendorVersion"* ]]
}

# ================= WU7 fold (fold-2026-10-02-pending-retros) =================
# Stubs that RECORD their argv, so the pass-through flags below are observable.
_record_stub() {
  # shellcheck disable=SC2016
  # why: $* must reach the generated stub unexpanded
  printf '#!/usr/bin/env bash\nprintf "%%s\\n" "$*" > "%s/%s.args"\nexit 0\n' "$TMPDIR_T" "$1" > "$TMPDIR_T/kit/$1.sh"
  chmod +x "$TMPDIR_T/kit/$1.sh"
}

# [ev: retro comppan-fase2-amps-alarms Δ2] — the REPO root passed instead of the gradle root:
# the ancestor walk cannot find ./gradlew, so build.sh lists the gradle roots BELOW the argument.
@test "BS-repo-root-hint: repo root passed (gradlew only in child groups) -> exit 10 listing the child gradle roots" {
  repo="$TMPDIR_T/repo"; mkdir -p "$repo/GroupA" "$repo/GroupB" "$repo/Docs"
  make_fake_gradlew "$repo/GroupA"; make_fake_gradlew "$repo/GroupB"
  run "$B" "$repo" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 10 ]
  [[ "$output" == *"$repo/GroupA"* ]]
  [[ "$output" == *"$repo/GroupB"* ]]
  [[ "$output" != *"$repo/Docs"* ]]
}

@test "BS-repo-root-hint-none: no gradlew anywhere below the argument -> no candidate list, chmod hint kept" {
  repo="$TMPDIR_T/empty-repo"; mkdir -p "$repo/Sub"
  run "$B" "$repo" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 10 ]
  [[ "$output" != *"gradle root(s) BELOW"* ]]
  [[ "$output" == *"chmod +x"* ]]
}

# [ev: retro panccadia-restart-seq-comp-lockout-hours Δ3] — the plugin's post-jar copy into
# <niagara_home>/modules fails on a Windows-held jar; the fresh build/libs jar is the artifact.
_mk_gradlew_copy_lock() {
  cat > "$ROOT/gradlew" <<GRADLEW
#!/usr/bin/env bash
mkdir -p "$ROOT/Foo/Foo-rt/build/libs"; printf jar > "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar"
echo "> Task :Foo-rt:jar FAILED" >&2
echo "java.nio.file.FileAlreadyExistsException: $TMPDIR_T/nh/modules/Foo-rt.jar" >&2
exit 1
GRADLEW
  chmod +x "$ROOT/gradlew"
}

@test "BS-copy-lock: FileAlreadyExistsException on modules/<jar> -> exit 32 naming the fresh build/libs jar as the artifact of record" {
  _mk_gradlew_copy_lock
  run "$B" --profiles rt "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 32 ]
  [[ "$output" == *"artifact of record"* ]]
  [[ "$output" == *"$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar"* ]]
  [ ! -e "$TMPDIR_T/verify.args" ]
}

@test "BS-copy-lock-stale: a build/libs jar older than this run is NOT reported as the artifact of record" {
  mkdir -p "$ROOT/Foo/Foo-rt/build/libs"; printf old > "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar"
  touch -d '2000-01-01' "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar"
  cat > "$ROOT/gradlew" <<GRADLEW
#!/usr/bin/env bash
echo "java.nio.file.FileAlreadyExistsException: $TMPDIR_T/nh/modules/Foo-rt.jar" >&2
exit 1
GRADLEW
  chmod +x "$ROOT/gradlew"
  run "$B" --profiles rt "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 32 ]
  [[ "$output" == *"not rebuilt"* ]]
}

# [ev: retro n4-course-signed-jars-gate-fix Δ5] — the Windows gradlew.bat route prints the copy-lock
# with backslash paths and the Kotlin message, CRLF-terminated; the exit-32 classifier must not depend on the route.
@test "BS-copy-lock-win: the captured gradlew.bat kotlin FileAlreadyExistsException (backslashes, CRLF) -> exit 32" {
  cat > "$ROOT/gradlew" <<'GRADLEW'
#!/usr/bin/env bash
printf '%s\r\n' 'kotlin.io.FileAlreadyExistsException: C:\N4\exam\Cristian_Angeles_Cert-rt\build\libs\Cristian_Angeles_Cert-rt.jar -> c:\niagara\niagara-4.15.6.20\modules\Cristian_Angeles_Cert-rt.jar: Tried to overwrite the destination, but failed to delete it.' >&2
exit 1
GRADLEW
  chmod +x "$ROOT/gradlew"
  run "$B" --profiles rt "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 32 ]
  [[ "$output" == *"artifact of record"* ]]
}

# [ev: retro continuous-fan-post-defrost-delay Δ1] — build.sh forwards the plugin override to preflight.
@test "BS-preflight-plugin: --plugin-version is forwarded to preflight.sh --plugin-version" {
  _record_stub preflight
  run "$B" --plugin-version 7.6.22 "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$(cat "$TMPDIR_T/preflight.args")" == *"--plugin-version 7.6.22"* ]]
}

@test "BS-preflight-plugin-env: \$NIAGARA_PLUGIN_VERSION is forwarded to preflight.sh too" {
  _record_stub preflight
  NIAGARA_PLUGIN_VERSION=7.3.40 run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$(cat "$TMPDIR_T/preflight.args")" == *"--plugin-version 7.3.40"* ]]
}

@test "BS-preflight-plugin-none: no override -> preflight gets no --plugin-version (it derives the pin itself)" {
  _record_stub preflight
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$(cat "$TMPDIR_T/preflight.args")" != *"--plugin-version"* ]]
}

# WU4 gap: build.sh must pass the dashboard's ui_profile / --legacy on to report-module.sh.
@test "BS-ui-profile: --ui-profile hmi --legacy reach report-module.sh as --profile hmi --legacy" {
  _record_stub report-module
  run "$B" --ui-profile hmi --legacy "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  args="$(cat "$TMPDIR_T/report-module.args")"
  [[ "$args" == *"--profile hmi"* ]]
  [[ "$args" == *"--legacy"* ]]
}

@test "BS-ui-profile-none: without the flags report-module gets neither --profile nor --legacy" {
  _record_stub report-module
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  args="$(cat "$TMPDIR_T/report-module.args")"
  [[ "$args" != *"--profile"* ]]
  [[ "$args" != *"--legacy"* ]]
}

@test "BS-report-home: report-module gets the build's niagara_home as --niagara-home (its template lint reads the stock modules there)" {
  _record_stub report-module
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  args="$(cat "$TMPDIR_T/report-module.args")"
  [[ "$args" == *"--niagara-home $TMPDIR_T/nh"* ]]
}

@test "BS-ui-profile-bad: an unknown --ui-profile value exits 2 before gradle" {
  run "$B" --ui-profile kiosk "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 2 ]
  [ ! -e "$TMPDIR_T/gradlew.calls.log" ]
}

@test "BS-drift-unverifiable-ver: shipped bytes changed and the new module.xml has no readable vendorVersion -> exit 52, not a pass" {
  # Mutation: BS-drift-unverifiable-ver -- an unreadable version on either side counts as a bump (exit 0).
  mkdir -p "$TMPDIR_T/nh/modules"
  _mkjar_ver "$TMPDIR_T/nh/modules/Foo-rt.jar" "1.0.0" "old-behavior"
  mkdir -p "$ROOT/Foo/Foo-rt/build/libs"
  d="$(mktemp -d)"; mkdir -p "$d/META-INF"
  printf '<module name="X"\n  vendorVersion="1.0.0">\n</module>\n' > "$d/META-INF/module.xml"
  printf 'NEW-behavior-fix' > "$d/payload.txt"
  (cd "$d" && zip -q -r "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar" .); rm -rf "$d"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 52 ]
  [[ "$output" == *"cannot verify"* ]]
  [ ! -e "$TMPDIR_T/verify.args" ]
}

# The cannot-verify cases that stubbed unzip on PATH (a jar the gate cannot read, an empty listing, a failed
# restore after them) are Go tests now: the chain reads jars itself, so there is no unzip to stub
# (go/internal/buildmodule TestAJarTheGateCannotReadIsNeverEqualToItself, TestAFailedRestoreAfterACannotVerifyIsReported).
# [ev: retro go-build-module-port Δ3]
#
# Fault injection for the restore-failure pins below: a read-only modules/<jar> (chmod 444) makes the copy of the
# pre-build jar back into modules/<jar> fail exactly as a station or Workbench lock would. The stock fake gradlew never
# writes modules/, so the jar there is still the pre-build one afterwards.
@test "BS-drift-restore-fail-truth: a failed restore names the cause and says what modules/ really holds (#226)" {
  # Mutation: BS-drift-restore-fail-truth -- the old unconditional text claimed modules/ "now holds the NEW jar"
  # and dropped cp's stderr, so the operator could neither trust the message nor see why the restore failed.
  mkdir -p "$TMPDIR_T/nh/modules"
  _mkjar_ver "$TMPDIR_T/nh/modules/Foo-rt.jar" "1.0.0" "old-behavior"
  cp "$TMPDIR_T/nh/modules/Foo-rt.jar" "$TMPDIR_T/pre-build-baseline.jar"
  chmod 444 "$TMPDIR_T/nh/modules/Foo-rt.jar"
  if [ -w "$TMPDIR_T/nh/modules/Foo-rt.jar" ]; then skip "running as root: chmod 444 does not block writes"; fi
  mkdir -p "$ROOT/Foo/Foo-rt/build/libs"
  _mkjar_ver "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar" "1.0.0" "NEW-behavior-fix"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  chmod 644 "$TMPDIR_T/nh/modules/Foo-rt.jar"
  [ "$status" -eq 51 ]
  [[ "$output" == *"FAILED TO RESTORE"* ]]
  [[ "$output" == *"Permission denied"* ]]
  [[ "$output" == *"still holds the pre-build jar"* ]]
  if [[ "$output" == *"now holds the NEW jar"* ]]; then return 1; fi
  cmp -s "$TMPDIR_T/nh/modules/Foo-rt.jar" "$TMPDIR_T/pre-build-baseline.jar"
}

@test "BS-drift-meta-inf-only: two jars with only META-INF entries and the same version are unchanged, not exit 52 (#226)" {
  # Mutation: BS-drift-meta-inf-only -- under pipefail, `grep -v '^META-INF/'` with no payload line exits 1, the
  # content hash fails and an unchanged resource-only jar is reported "cannot verify" (exit 52).
  mkdir -p "$TMPDIR_T/nh/modules" "$ROOT/Foo/Foo-rt/build/libs"
  for jar in "$TMPDIR_T/nh/modules/Foo-rt.jar" "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar"; do
    d="$(mktemp -d)"; mkdir -p "$d/META-INF"
    printf '<module name="X" vendorVersion="1.0.0" buildMillis="%s">\n</module>\n' "$RANDOM" > "$d/META-INF/module.xml"
    (cd "$d" && zip -q -r "$jar" .); rm -rf "$d"
  done
  run "$B" --profiles rt "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [ -e "$TMPDIR_T/verify.args" ]
}

# audit-2026-10-03 A2: report-module exit 4 (INCOMPLETE — a floor check SKIPped) is its own build.sh exit, never a pass.
@test "BS-report-incomplete: a report-module INCOMPLETE (exit 4) exits 53 with the floor named, never 0 (A2)" {
  # Mutation: BS-report-incomplete -- folding exit 4 into the FAIL branch reports "has FAILs" (50) for a skipped floor.
  FAKE_REPORT_EXIT=4 run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 53 ]
  [[ "$output" == *"INCOMPLETE"* ]]
}

@test "BS-first-deploy: --first-deploy reaches report-module.sh (A2)" {
  # Mutation: BS-first-deploy -- not forwarding --first-deploy leaves a never-deployed module INCOMPLETE.
  _record_stub report-module
  run "$B" --first-deploy "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$(cat "$TMPDIR_T/report-module.args")" == *"--first-deploy"* ]]
}

# retro deltas 1924: a relative ROOT ("." or "mod") made the gradlew walk-up loop forever (dirname . == .);
# a gradlew present but not executable must fail fast with the chmod hint, not walk past it.
@test "BS-relative-root: a relative ROOT with no gradlew terminates (exit 10), never loops (#1924)" {
  # Mutation: BS-relative-root -- dropping the absolute-path resolution of ROOT makes this hit the timeout (124).
  mkdir -p "$TMPDIR_T/norel/mod"
  cd "$TMPDIR_T/norel/mod"
  run timeout 10 "$B" . Foo "$TMPDIR_T/nh"
  [ "$status" -eq 10 ]
  [[ "$output" == *"no executable ./gradlew"* ]]
}

@test "BS-relative-root-ok: a relative ROOT that holds an executable gradlew builds (#1924)" {
  cd "$ROOT"
  run timeout 20 "$B" . Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$(cat "$TMPDIR_T/gradlew.calls.log")" == *":Foo-rt:jar"* ]]
}

@test "BS-gradlew-not-exec: a gradlew that exists but is not executable fails fast, naming chmod +x (#1924)" {
  # Mutation: BS-gradlew-not-exec -- removing the non-executable check falls through to the generic 'no executable' walk-up message.
  chmod -x "$ROOT/gradlew"
  run timeout 10 "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 10 ]
  [[ "$output" == *"is not executable"* ]]
  [[ "$output" == *"chmod +x $ROOT/gradlew"* ]]
  [ ! -e "$TMPDIR_T/gradlew.calls.log" ]
}

@test "BS-cdpath: a relative ROOT resolves against cwd even with CDPATH exported (#1924)" {
  # Mutation: BS-cdpath -- a bare `cd "$ROOT"` follows CDPATH and echoes the target, corrupting ROOT.
  mkdir -p "$TMPDIR_T/cdp/other/mod"
  make_fake_gradlew "$TMPDIR_T/cdp/other/mod"
  mkdir -p "$TMPDIR_T/cdp/wd/mod"; make_fake_gradlew "$TMPDIR_T/cdp/wd/mod"
  make_profile "$TMPDIR_T/cdp/wd/mod" Foo rt 1
  cd "$TMPDIR_T/cdp/wd"
  CDPATH="$TMPDIR_T/cdp/other" run timeout 20 "$B" mod Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" != *"$TMPDIR_T/cdp/other"* ]]
}

# env-printing gradlew stub for the mirror user.home isolation tests
_env_gradlew() {
  # shellcheck disable=SC2016
  # why: the single-quoted $JAVA_TOOL_OPTIONS / $GRADLE_USER_HOME / $* must reach the stub unexpanded
  printf '#!/usr/bin/env bash\n{ printf "JTO=%%s\\n" "${JAVA_TOOL_OPTIONS:-}"; printf "GUH=%%s\\n" "${GRADLE_USER_HOME:-}"; printf "ARGV=%%s\\n" "$*"; } > "%s/gradlew.env"\n' "$TMPDIR_T" > "$ROOT/gradlew"
  chmod +x "$ROOT/gradlew"
}

# _last_userhome <env-dump>: the LAST -Duser.home= token of the JTO= line (the JVM keeps the last one)
_last_userhome() { printf '%s\n' "$1" | grep '^JTO=' | grep -oE -- '-Duser\.home=[^ ]*' | tail -1; }

@test "BS-mirror-userhome: a .niagara-mirror niagara_home isolates user.home via JAVA_TOOL_OPTIONS and passes --no-daemon" {
  _env_gradlew
  : > "$TMPDIR_T/nh/.niagara-mirror"
  JAVA_TOOL_OPTIONS="-Xfoo" run env -u GRADLE_USER_HOME "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  e="$(cat "$TMPDIR_T/gradlew.env")"
  [[ "$e" == *"JTO=-Xfoo -Duser.home=$TMPDIR_T/nh/.mirror-user-home"* ]]
  [ "$(_last_userhome "$e")" = "-Duser.home=$TMPDIR_T/nh/.mirror-user-home" ]
  [[ "$e" == *"-Dmaven.repo.local=$HOME/.m2/repository"* ]]
  [ -d "$TMPDIR_T/nh/.mirror-user-home" ]
  [[ "$e" == *"GUH=$HOME/.gradle"* ]]
  [[ "$e" == *"ARGV="*"--no-daemon"* ]]
  [[ "$output" == *"user.home isolated"* ]]
}

@test "BS-mirror-userhome-guh: an already-set GRADLE_USER_HOME is kept in mirror mode" {
  _env_gradlew
  : > "$TMPDIR_T/nh/.niagara-mirror"
  GRADLE_USER_HOME="$TMPDIR_T/guh" run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  e="$(cat "$TMPDIR_T/gradlew.env")"
  [[ "$e" == *"GUH=$TMPDIR_T/guh"* ]]
  [[ "$e" == *"-Duser.home=$TMPDIR_T/nh/.mirror-user-home"* ]]
  [[ "$e" == *"--no-daemon"* ]]
}

@test "BS-mirror-userhome-control: a non-mirror niagara_home forces no user.home and no --no-daemon" {
  _env_gradlew
  run env -u JAVA_TOOL_OPTIONS -u GRADLE_USER_HOME "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  e="$(cat "$TMPDIR_T/gradlew.env")"
  [[ "$e" == *"JTO="$'\n'* ]]
  [[ "$e" != *"user.home"* ]]
  [[ "$e" == *"GUH="$'\n'* ]]
  [[ "$e" != *"--no-daemon"* ]]
  [ ! -e "$TMPDIR_T/nh/.mirror-user-home" ]
}

@test "BS-mirror-userhome-override: a pre-existing -Duser.home in JAVA_TOOL_OPTIONS is overridden by the appended mirror value" {
  _env_gradlew
  : > "$TMPDIR_T/nh/.niagara-mirror"
  JAVA_TOOL_OPTIONS="-Duser.home=$TMPDIR_T/elsewhere" run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  e="$(cat "$TMPDIR_T/gradlew.env")"
  [[ "$e" == *"JTO=-Duser.home=$TMPDIR_T/elsewhere "* ]]
  [ "$(_last_userhome "$e")" = "-Duser.home=$TMPDIR_T/nh/.mirror-user-home" ]
}

@test "BS-mirror-m2-kept: an existing -Dmaven.repo.local in JAVA_TOOL_OPTIONS is not overridden in mirror mode" {
  _env_gradlew
  : > "$TMPDIR_T/nh/.niagara-mirror"
  JAVA_TOOL_OPTIONS="-Dmaven.repo.local=$TMPDIR_T/m2" run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  e="$(cat "$TMPDIR_T/gradlew.env")"
  [[ "$e" == *"-Dmaven.repo.local=$TMPDIR_T/m2"* ]]
  [ "$(grep -o -- '-Dmaven.repo.local=' "$TMPDIR_T/gradlew.env" | wc -l)" -eq 1 ]
}

@test "BS-mirror-whitespace: a mirror niagara_home path with whitespace exits 33 before gradle runs" {
  # Mutation: BS-mirror-whitespace -- dropping the whitespace refusal lets gradle run with a split JAVA_TOOL_OPTIONS.
  _env_gradlew
  make_niagara_home "$TMPDIR_T/sp ace/nh" 7.6.17
  : > "$TMPDIR_T/sp ace/nh/.niagara-mirror"
  run "$B" "$ROOT" Foo "$TMPDIR_T/sp ace/nh"
  [ "$status" -eq 33 ]
  [[ "$output" == *"whitespace"* ]]
  [ ! -e "$TMPDIR_T/gradlew.env" ]
}

@test "BS-mirror-whitespace-control: a non-mirror niagara_home path with whitespace still builds" {
  _env_gradlew
  make_niagara_home "$TMPDIR_T/sp ace/nh" 7.6.17
  run "$B" "$ROOT" Foo "$TMPDIR_T/sp ace/nh"
  [ "$status" -eq 0 ]
  [ -e "$TMPDIR_T/gradlew.env" ]
}

# _devkey_gradlew: a gradlew stub that creates the mirror-user-home signing profile (what the plugin does for a
# root without a signing block) and succeeds.
_devkey_gradlew() {
  printf '#!/usr/bin/env bash
mkdir -p "%s/nh/.mirror-user-home/.tridium/security"
: > "%s/nh/.mirror-user-home/.tridium/security/niagara.signing.xml"
' "$TMPDIR_T" "$TMPDIR_T" > "$ROOT/gradlew"
  chmod +x "$ROOT/gradlew"
}

@test "BS-mirror-devkey-warn: a signing profile created in the mirror user home during the build WARNs, exit 0" {
  # Mutation: BS-mirror-devkey-warn -- dropping the post-build profile check makes the dev-key signature silent.
  _devkey_gradlew
  : > "$TMPDIR_T/nh/.niagara-mirror"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN"*"throwaway dev key"* ]]
  [[ "$output" == *"signing-root.gradle.kts"* ]]
}

@test "BS-mirror-signing-upfront: every mirror build warns before gradle that its jar is throwaway-signed and cannot be installed, and names the route that works" {
  # [ev: retro client-e-dashboard-live-check Δ28] Mutation: drop the up-front warning -> silent until a profile appears.
  _env_gradlew
  : > "$TMPDIR_T/nh/.niagara-mirror"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN"*"mirror build"*"throwaway key"* ]]
  [[ "$output" == *"cannot be installed"* ]]
  [[ "$output" == *"-Pniagara_home=$TMPDIR_T/nh"*"real HOME"* ]]
  # a root with the signing block gets it too: the isolated user.home hides the real profile either way
  printf 'signingServices {\n  signingProfileFactory {\n    allowDefaultProfile.set(false)\n  }\n}\n' > "$ROOT/build.gradle.kts"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [[ "$output" == *"cannot be installed"* ]]
}

@test "BS-mirror-signing-upfront-control: a real (marker-less) niagara_home gets no throwaway-key warning" {
  _env_gradlew
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" != *"throwaway key"* ]]
}

@test "BS-mirror-devkey-control: no profile created during the build -> no dev-key WARN" {
  _env_gradlew
  : > "$TMPDIR_T/nh/.niagara-mirror"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" != *"throwaway dev key"* ]]
}

@test "BS-mirror-devkey-preexisting: a profile left by an earlier mirror build still WARNs on every later build (#316)" {
  # Every profile under .mirror-user-home is plugin-created, never the user's: the 2nd+ build of a root without the
  # signing block signs with the same throwaway key. Mutation: warn only when the profile is new -> this fails.
  _env_gradlew
  : > "$TMPDIR_T/nh/.niagara-mirror"
  mkdir -p "$TMPDIR_T/nh/.mirror-user-home/.tridium/security"
  : > "$TMPDIR_T/nh/.mirror-user-home/.tridium/security/niagara.signing.xml"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN"*"throwaway dev key"* ]]
}

@test "BS-mirror-devkey-signing-block: a root with allowDefaultProfile.set(false) and a leftover profile -> no dev-key WARN" {
  # With the default profile disabled the plugin cannot fall back to the mirror profile (a passing build signed with
  # the explicit one) [ev: templates/signing-root.gradle.kts header]. Mutation: drop the root check -> WARN, fails.
  _env_gradlew
  : > "$TMPDIR_T/nh/.niagara-mirror"
  mkdir -p "$TMPDIR_T/nh/.mirror-user-home/.tridium/security"
  : > "$TMPDIR_T/nh/.mirror-user-home/.tridium/security/niagara.signing.xml"
  printf 'signingServices {\n  signingProfileFactory {\n    allowDefaultProfile.set(false)\n  }\n}\n' > "$ROOT/build.gradle.kts"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" != *"throwaway dev key"* ]]
}

@test "BS-mirror-devkey-commented-block: a commented-out allowDefaultProfile.set(false) still WARNs" {
  # Only uncommented code counts (same rule as lint-structure L15). Mutation: grep the raw file -> no WARN, fails.
  _env_gradlew
  : > "$TMPDIR_T/nh/.niagara-mirror"
  mkdir -p "$TMPDIR_T/nh/.mirror-user-home/.tridium/security"
  : > "$TMPDIR_T/nh/.mirror-user-home/.tridium/security/niagara.signing.xml"
  printf '// allowDefaultProfile.set(false)\n/* allowDefaultProfile = false */\n' > "$ROOT/build.gradle.kts"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN"*"throwaway dev key"* ]]
}

@test "BS-mirror-home-whitespace: a \$HOME with whitespace in mirror mode exits 33 before gradle (maven.repo.local split, #316)" {
  # Mutation: guard only the mirror path -> -Dmaven.repo.local=<home with a space> is split by the JVM and gradle runs.
  _env_gradlew
  : > "$TMPDIR_T/nh/.niagara-mirror"
  mkdir -p "$TMPDIR_T/h ome"
  HOME="$TMPDIR_T/h ome" run env -u JAVA_TOOL_OPTIONS "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 33 ]
  [[ "$output" == *"HOME"*"whitespace"* ]]
  [ ! -e "$TMPDIR_T/gradlew.env" ]
}

@test "BS-mirror-home-whitespace-m2set: a \$HOME with whitespace is fine when JAVA_TOOL_OPTIONS already sets maven.repo.local" {
  _env_gradlew
  : > "$TMPDIR_T/nh/.niagara-mirror"
  mkdir -p "$TMPDIR_T/h ome"
  HOME="$TMPDIR_T/h ome" JAVA_TOOL_OPTIONS="-Dmaven.repo.local=$TMPDIR_T/m2" run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$(cat "$TMPDIR_T/gradlew.env")" != *"h ome"*"/.m2/repository"* ]]
}

@test "BS-mirror-home-whitespace-control: a \$HOME with whitespace outside mirror mode still builds" {
  _env_gradlew
  mkdir -p "$TMPDIR_T/h ome"
  HOME="$TMPDIR_T/h ome" run env -u JAVA_TOOL_OPTIONS "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [ -e "$TMPDIR_T/gradlew.env" ]
}

@test "BS-gradle-prop: --gradle-prop k=v (repeatable) reaches gradlew as -Pk=v (#308)" {
  _env_gradlew
  run "$B" --gradle-prop niagaraSigningAlias=acme --gradle-prop "niagaraSigningProfile=/p/x.xml" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  argv="$(grep '^ARGV=' "$TMPDIR_T/gradlew.env")"
  [[ "$argv" == *" -PniagaraSigningAlias=acme"* ]]
  [[ "$argv" == *" -PniagaraSigningProfile=/p/x.xml"* ]]
}

@test "BS-expected-signer: a recorded expected_signer reaches gradlew; a differing --gradle-prop alias exits 10 before it (#1131)" {
  _env_gradlew
  printf '<!-- build-state.v1 -->\nmodule: Foo\nretro_required: false\nretro_pending: false\nexpected_signer: acme\n<!-- /build-state.v1 -->\n' > "$TMPDIR_T/state.md"
  # an empty gradle user home: an alias in the host's gradle.properties is not the build-state's to compare
  mkdir -p "$TMPDIR_T/guh"; export GRADLE_USER_HOME="$TMPDIR_T/guh"
  run "$B" --build-state "$TMPDIR_T/state.md" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" == *"==> expected signer: acme (expected_signer of Foo in $TMPDIR_T/state.md)"* ]]
  [[ "$(grep '^ARGV=' "$TMPDIR_T/gradlew.env")" == *" -PniagaraSigningAlias=acme"* ]]
  [[ "$(cat "$TMPDIR_T/verify.args")" == *"--expected-signer acme"* ]]
  rm -f "$TMPDIR_T/gradlew.env"
  run "$B" --build-state "$TMPDIR_T/state.md" --gradle-prop niagaraSigningAlias=other "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 10 ]
  [[ "$output" == *"niagaraSigningAlias=other is configured but the build-state envelope of Foo records expected_signer: acme"* ]]
  [ ! -e "$TMPDIR_T/gradlew.env" ]
}

# _baja <niagara_home> <version>: the home's modules/baja.jar, whose module.xml carries the installation's version (#1158)
_baja() {
  mkdir -p "$TMPDIR_T/bz/META-INF"
  printf '<module name="baja" vendor="Tridium" vendorVersion="%s"/>\n' "$2" > "$TMPDIR_T/bz/META-INF/module.xml"
  rm -f "$1/modules/baja.jar"; (cd "$TMPDIR_T/bz" && zip -q -r "$1/modules/baja.jar" META-INF)
}

@test "BS-niagara-target: the module's own BUILD-STATE.md wins over the kit's; its niagara_target and plugin_version default the flags (#1158)" {
  _env_gradlew; _baja "$TMPDIR_T/nh" 4.15.6.20
  printf '<!-- build-state.v1 -->\nmodule: Foo\nretro_required: false\nretro_pending: false\nniagara_target: 4.14\n<!-- /build-state.v1 -->\n' > "$TMPDIR_T/BUILD-STATE.src.md"
  printf '<!-- build-state.v1 -->\nmodule: Foo\nretro_required: false\nretro_pending: false\nniagara_target: 4.15.6.20\nplugin_version: 7.6.22\n<!-- /build-state.v1 -->\n' > "$ROOT/BUILD-STATE.md"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" == *"build.sh: INFO — $ROOT/BUILD-STATE.md records niagara_target 4.15.6.20, plugin_version 7.6.22 for Foo: building with --target-version 4.15, --plugin-version 7.6.22"* ]]
  [[ "$(cat "$TMPDIR_T/verify.args")" == *"--target-version 4.15"* ]]
  [[ "$(grep '^ARGV=' "$TMPDIR_T/gradlew.env")" == *" -PniagaraPluginVersion=7.6.22"* ]]
  rm -f "$ROOT/BUILD-STATE.md" "$TMPDIR_T/gradlew.env"   # no module file: the kit's record (4.14) is read as before
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 10 ]
  [[ "$output" == *"is recorded for Niagara 4.14 (niagara_target in $TMPDIR_T/BUILD-STATE.src.md) but niagara_home $TMPDIR_T/nh is Niagara 4.15.6.20"* ]]
}

@test "BS-niagara-target-refuse: a niagara_home, --target-version or --plugin-version that differs from the record is exit 10 before gradle (#1158)" {
  _env_gradlew; _baja "$TMPDIR_T/nh" 4.14.0.162
  printf '<!-- build-state.v1 -->\nmodule: Foo\nretro_required: false\nretro_pending: false\nniagara_target: 4.15.6.20\nplugin_version: 7.6.22\n<!-- /build-state.v1 -->\n' > "$ROOT/BUILD-STATE.md"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 10 ]
  [[ "$output" == *"Foo is recorded for Niagara 4.15.6.20 (niagara_target in $ROOT/BUILD-STATE.md) but niagara_home $TMPDIR_T/nh is Niagara 4.14.0.162."* ]]
  [ ! -e "$TMPDIR_T/gradlew.env" ]
  _baja "$TMPDIR_T/nh" 4.15.6.20
  run "$B" --target-version 4.14 "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 10 ]
  [[ "$output" == *"--target-version 4.14 differs from niagara_target 4.15.6.20 recorded for Foo in $ROOT/BUILD-STATE.md (want 4.15)."* ]]
  run "$B" --plugin-version 7.6.17 "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 10 ]
  [[ "$output" == *"--plugin-version (or NIAGARA_PLUGIN_VERSION) 7.6.17 differs from plugin_version 7.6.22 recorded for Foo in $ROOT/BUILD-STATE.md."* ]]
  [ ! -e "$TMPDIR_T/gradlew.env" ]
}

@test "BS-multi-target: one .build-targets file, --target <name> builds each against its own home, no BUILD-STATE.md edit between runs (#1486)" {
  _env_gradlew; cp -a "$TMPDIR_T/nh" "$TMPDIR_T/nh2"; _baja "$TMPDIR_T/nh" 4.14.0.162; _baja "$TMPDIR_T/nh2" 4.15.6.20
  printf '# one block per install\n[v414]\nniagara_home = %s\nniagara_target = 4.14.0.162\nplugin_version = 7.6.17\n\n[v415]\nniagara_home = %s\nniagara_target = 4.15.6.20\nplugin_version = 7.6.22\n\n[bad]\nniagara_home = %s\nniagara_target = 4.15.6.20\n' \
    "$TMPDIR_T/nh" "$TMPDIR_T/nh2" "$TMPDIR_T/nh" > "$ROOT/.build-targets"
  run "$B" --first-deploy --target v414 "$ROOT" Foo
  [ "$status" -eq 0 ]
  [[ "$output" == *"build.sh: INFO — $ROOT/.build-targets [v414] records niagara_target 4.14.0.162, plugin_version 7.6.17 for Foo: building with --target-version 4.14, --plugin-version 7.6.17"* ]]
  [[ "$(grep '^ARGV=' "$TMPDIR_T/gradlew.env")" == *" -PniagaraPluginVersion=7.6.17"* ]]
  [[ "$(grep '^ARGV=' "$TMPDIR_T/gradlew.env")" == *"-Pniagara_home=$TMPDIR_T/nh "* ]]
  run "$B" --first-deploy --target v415 "$ROOT" Foo
  [ "$status" -eq 0 ]
  [[ "$(grep '^ARGV=' "$TMPDIR_T/gradlew.env")" == *" -PniagaraPluginVersion=7.6.22"* ]]
  [[ "$(grep '^ARGV=' "$TMPDIR_T/gradlew.env")" == *"-Pniagara_home=$TMPDIR_T/nh2 "* ]]
  [[ "$(cat "$TMPDIR_T/verify.args")" == *"--target-version 4.15"* ]]
  rm -f "$TMPDIR_T/gradlew.env"   # a block whose home is another major.minor than its niagara_target is exit 10 before gradle
  run "$B" --first-deploy --target bad "$ROOT" Foo
  [ "$status" -eq 10 ]
  [[ "$output" == *"is recorded for Niagara 4.15.6.20 (niagara_target in $ROOT/.build-targets [bad]) but niagara_home $TMPDIR_T/nh is Niagara 4.14.0.162."* ]]
  run "$B" --first-deploy --target v413 "$ROOT" Foo   # an unknown target names the targets the file has
  [ "$status" -eq 10 ]
  [[ "$output" == *"build.sh: FAIL — --target v413: $ROOT/.build-targets: no target \"v413\" (the file has: v414, v415, bad)"* ]]
  [ ! -e "$TMPDIR_T/gradlew.env" ] && [ ! -e "$ROOT/BUILD-STATE.md" ]
}

@test "BS-gradle-prop-bad: --gradle-prop with no argument, no '=', or an empty key exits 2 before gradle (#308)" {
  _env_gradlew
  run "$B" --gradle-prop noequals "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 2 ]
  [[ "$output" == *"--gradle-prop needs k=v"* ]]
  run "$B" --gradle-prop "=v" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 2 ]
  [[ "$output" == *"--gradle-prop needs k=v"* ]]
  run "$B" --gradle-prop
  [ "$status" -eq 2 ]
  [ ! -e "$TMPDIR_T/gradlew.env" ]
}

@test "BS-gradle-prop-empty-value: --gradle-prop k= (empty value) is accepted and forwarded as -Pk= (#308)" {
  _env_gradlew
  run "$B" --gradle-prop k= "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  argv="$(grep '^ARGV=' "$TMPDIR_T/gradlew.env")"
  [[ "$argv " == *" -Pk= "* ]]
}

# BS-slotomatic-hint: slot-o-matic logs "Could not process <file>: Found multiple metadata blocks" as a WARNING
# and its task succeeds; the build then fails in compileJava with "... have you run slot-o-matic?". build.sh keeps
# exit 30 but names the file slot-o-matic skipped and the recovery (register C84, METHODOLOGY K15).
# [ev: retro n4-course-handson-slotomatic-authoring Δ1]
# Named mutation: delete the slot-o-matic hint branch in build.sh -> BS-slotomatic-hint loses the "K15" line.
@test "BS-slotomatic-hint: a skipped file + 'have you run slot-o-matic?' -> exit 30 with the file and the K15 recovery" {
  printf '#!/usr/bin/env bash\necho "WARNING: Could not process /x/src/com/a/BLimiter.java: Found multiple metadata blocks"\necho "BLimiter.java:12: error: Slot with name limit not found in BLimiter, have you run slot-o-matic?"\nexit 1\n' > "$ROOT/gradlew"
  chmod +x "$ROOT/gradlew"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 30 ]
  [[ "$output" == *"FAIL slotomatic-skip /x/src/com/a/BLimiter.java"* ]]
  [[ "$output" == *"K15"* ]]
}

@test "BS-slotomatic-hint-clean: an unrelated gradle failure gets no slot-o-matic hint" {
  printf '#!/usr/bin/env bash\necho "error: cannot find symbol"\nexit 1\n' > "$ROOT/gradlew"
  chmod +x "$ROOT/gradlew"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 30 ]
  [[ "$output" != *"slotomatic-skip"* ]]
  [[ "$output" != *"K15"* ]]
}

@test "BS-slotomatic-hint-win: a Windows drive-letter path is named in full" {
  printf '#!/usr/bin/env bash\necho "WARNING: Could not process C:\\\\m\\\\src\\\\BLimiter.java: Found multiple metadata blocks"\necho "BLimiter.java:12: error: Slot with name limit not found in BLimiter, have you run slot-o-matic?"\nexit 1\n' > "$ROOT/gradlew"
  chmod +x "$ROOT/gradlew"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 30 ]
  [[ "$output" == *"FAIL slotomatic-skip C:"*"BLimiter.java"* ]]
}

@test "BS-slotomatic-hint-noskip: no 'Could not process' line -> generic rerun hint, no empty-marker advice" {
  printf '#!/usr/bin/env bash\necho "BLimiter.java:12: error: Slot with name limit not found in BLimiter, have you run slot-o-matic?"\nexit 1\n' > "$ROOT/gradlew"
  chmod +x "$ROOT/gradlew"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 30 ]
  [[ "$output" == *"slotomatic --info"* ]]
  [[ "$output" != *"empty BEGIN/END"* ]]
}

# BS-slotomatic-skip-on-success: the same skip when compileJava still PASSES (a stale region with two stamps keeps the
# old generated slots compiling) — gradle ends BUILD SUCCESSFUL with a jar built from stale generated code. build.sh
# must not pass it: exit 34, every skipped file named once, the K15 recovery. [ev: retro r10-slotomatic-skip-fail-open Δ1]
# Named mutation: delete the success-branch slotomaticskip.ScanFile call of the build -> BS-slotomatic-skip-on-success
# exits 0 (the build passes the skip through).
_mk_gradlew_skip_success() {
  printf '#!/usr/bin/env bash\necho "WARNING: Could not process /x/src/com/a/BHmiStatus.java: Found multiple metadata blocks"\necho "WARNING: The following files failed to compile: "\necho "WARNING:   /x/src/com/a/BHmiStatus.java: Found multiple metadata blocks"\necho "BUILD SUCCESSFUL in 4s"\n%s\nexit 0\n' "${1:-}" > "$ROOT/gradlew"
  chmod +x "$ROOT/gradlew"
}

@test "BS-slotomatic-skip-on-success: a skipped file in a passing gradle run -> exit 34 with the file and K15" {
  _mk_gradlew_skip_success
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 34 ]
  [ "$(grep -c 'FAIL slotomatic-skip /x/src/com/a/BHmiStatus.java' <<< "$output")" -eq 1 ]
  [[ "$output" == *"K15"* ]]
  [ ! -e "$TMPDIR_T/verify.args" ]
}

@test "BS-slotomatic-skip-clean: a passing gradle run with no skip is unchanged (exit 0, gate runs)" {
  printf '#!/usr/bin/env bash\necho "> Task :Foo-rt:slotomatic"\necho "BUILD SUCCESSFUL in 4s"\nexit 0\n' > "$ROOT/gradlew"
  chmod +x "$ROOT/gradlew"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" != *"slotomatic-skip"* ]]
  [ -e "$TMPDIR_T/verify.args" ]
}

@test "BS-slotomatic-skip-restore: exit 34 restores the pre-build modules/<jar> (retry-safe like the drift gate)" {
  mkdir -p "$TMPDIR_T/nh/modules" "$ROOT/Foo/Foo-rt/build/libs"
  _mkjar_ver "$TMPDIR_T/nh/modules/Foo-rt.jar" "1.0.0" "old-behavior"
  cp "$TMPDIR_T/nh/modules/Foo-rt.jar" "$TMPDIR_T/pre-build-baseline.jar"
  _mkjar_ver "$ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar" "1.0.1" "stale-generated"
  _mk_gradlew_skip_success "cp -p $ROOT/Foo/Foo-rt/build/libs/Foo-rt.jar $TMPDIR_T/nh/modules/Foo-rt.jar"
  run "$B" --profiles rt "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 34 ]
  [[ "$output" == *"Restored"* ]]
  cmp -s "$TMPDIR_T/nh/modules/Foo-rt.jar" "$TMPDIR_T/pre-build-baseline.jar"
}

@test "BS-symroot: a symlinked repo root lists the gradle roots below it like find -H (issue #329)" {
  # Mutation: BS-symroot -- dropping -H from the BELOW find lists no candidate under a symlinked repo root.
  repo="$TMPDIR_T/repo"; mkdir -p "$repo/GroupA" "$repo/GroupB"
  make_fake_gradlew "$repo/GroupA"; make_fake_gradlew "$repo/GroupB"
  assert_symroot_same "$repo" "$B" "$repo" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 10 ] && [[ "$output" == *"GroupA"* ]] && [[ "$output" == *"GroupB"* ]]
}

# gradlew stub that mimics the niagara-module plugin's last :jar step: it copies a jar into <niagara_home>/modules
_install_gradlew() {
  # shellcheck disable=SC2016
  # why: the single-quoted $* must reach the generated stub unexpanded
  printf '#!/usr/bin/env bash\nprintf "%%s\\n" "$*" >> "%s/gradlew.calls.log"\nprintf jar > "%s/modules/Foo-rt.jar"\n' \
    "$TMPDIR_T" "$1" > "$ROOT/gradlew"
  chmod +x "$ROOT/gradlew"
}

@test "BS-home-guard: a niagara_home without .niagara-mirror exits 10 before gradle, nothing written to modules/" {
  # Mutation: BS-home-guard -- dropping the marker check lets gradle's :jar step overwrite a real install's jar.
  _install_gradlew "$TMPDIR_T/nh"
  run "$B_RAW" --profiles rt --no-drift-check "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 10 ]
  [[ "$output" == *"mirror-niagara-home.sh"* ]]
  [[ "$output" == *"--install-into-home"* ]]
  [ ! -e "$TMPDIR_T/gradlew.calls.log" ]
  [ -z "$(ls -A "$TMPDIR_T/nh/modules")" ]
}

@test "BS-home-guard-optin: --install-into-home lets the same marker-less home through (positive control)" {
  _install_gradlew "$TMPDIR_T/nh"
  run "$B_RAW" --install-into-home --profiles rt --no-drift-check "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [ -s "$TMPDIR_T/gradlew.calls.log" ]
  [ -f "$TMPDIR_T/nh/modules/Foo-rt.jar" ]
}

@test "BS-home-guard-mirror: a .niagara-mirror home builds without the flag (the default path)" {
  _install_gradlew "$TMPDIR_T/nh"
  : > "$TMPDIR_T/nh/.niagara-mirror"
  run "$B_RAW" --profiles rt --no-drift-check "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [ -f "$TMPDIR_T/nh/modules/Foo-rt.jar" ]
}

# [ev: retro course-coverage Δ22] — --werror compiles every part with -Xlint:all -Werror through a gradle init script.
@test "BS-werror: --werror hands gradle the init script that adds -Xlint:all -Werror to every JavaCompile" {
  # Mutation: BS-werror -- dropping the --init-script forward compiles a --werror build without -Werror
  run "$B" --werror "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  args="$(cat "$TMPDIR_T/gradlew.calls.log")"
  [[ "$args" == *"--init-script $TMPDIR_T/kit/lib/werror.init.gradle"* ]]
  grep -q "JavaCompile" "$TMPDIR_T/kit/lib/werror.init.gradle"
  grep -q "'-Xlint:all', '-Werror'" "$TMPDIR_T/kit/lib/werror.init.gradle"
}

# [ev: retro kit-backlog-2026-10-27 B12] — a build script or plugin that REPLACES options.compilerArgs after the init
# script's task-creation action silently dropped -Werror; the args now go on in taskGraph.whenReady (after every
# project, afterEvaluate and lazy configure action) and only when absent.
@test "BS-werror-late: the init script adds -Xlint:all -Werror at taskGraph.whenReady, after all build configuration" {
  # Mutation: BS-werror-late -- an append in a tasks.withType(JavaCompile) creation action is replaced by a later
  # `options.compilerArgs = [...]` in the build script, so --werror compiles without -Werror and passes
  local code
  code="$(grep -v '^[[:space:]]*//' "$KIT/toolbelt/lib/werror.init.gradle")"
  [[ "$code" == *"gradle.taskGraph.whenReady"* ]]
  [[ "$code" == *"instanceof JavaCompile"* ]]
  [[ "$code" == *"compilerArgs.contains("* ]]
  [[ "$code" != *"tasks.withType(JavaCompile)"* ]]
}

@test "BS-werror-off: without --werror gradle gets no init script (the default build is unchanged)" {
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$(cat "$TMPDIR_T/gradlew.calls.log")" != *"--init-script"* ]]
}

@test "BS-werror-hint: a failing --werror build exits 30 and names the remedy (fix the warning or a scoped @SuppressWarnings)" {
  FAKE_GRADLEW_EXIT=1 run "$B" --werror "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 30 ]
  [[ "$output" == *"--werror"* ]]
  [[ "$output" == *"@SuppressWarnings"* ]]
  FAKE_GRADLEW_EXIT=1 run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 30 ]
  [[ "$output" != *"@SuppressWarnings"* ]]
}

# [ev: retro buildsh-mirror-baseline-b6 Δ1] (retro row B6, a client A module build 2026-11-16) — a mirror build replaced modules/<MOD>-rt.jar, so the mirror
# stopped matching what the station runs; the run now keeps the replaced jar and --restore-mirror puts it back.
@test "BS-restore-mirror: --restore-mirror is in the usage, restores a kept jar into a mirror only, and keeps the copy" {
  # Mutation: BS-restore-mirror -- dropping the .niagara-mirror guard lets --restore-mirror write a real install.
  local kept sum
  sum="$(printf 'deployed' | sha256sum | cut -c1-12)"   # a kept jar is named by its own sha256 prefix
  kept="$TMPDIR_T/nh/.mirror-replaced/Foo-rt.jar.$sum"
  mkdir -p "$TMPDIR_T/nh/.mirror-replaced" "$TMPDIR_T/nh/modules"
  printf 'deployed' > "$kept"
  printf 'new build' > "$TMPDIR_T/nh/modules/Foo-rt.jar"
  run "$B_RAW" --help
  [ "$status" -eq 0 ]
  [[ "$output" == *"build.sh --restore-mirror <mirror>/.mirror-replaced/<MOD>-<profile>.jar.<sha12>"* ]]
  [[ "$output" == *"AFTER DEPLOYING a build to the"* ]]
  run "$B_RAW" --restore-mirror "$kept"
  [ "$status" -eq 10 ]
  [[ "$output" == *"no .niagara-mirror marker"* ]]
  [ "$(cat "$TMPDIR_T/nh/modules/Foo-rt.jar")" = "new build" ]
  : > "$TMPDIR_T/nh/.niagara-mirror"
  run "$B_RAW" --restore-mirror "$kept"
  [ "$status" -eq 0 ]
  [[ "$output" == *"==> mirror: restored $TMPDIR_T/nh/modules/Foo-rt.jar from $kept"* ]]
  [ "$(cat "$TMPDIR_T/nh/modules/Foo-rt.jar")" = "deployed" ]
  [ -f "$kept" ]
  printf 'changed' > "$kept"
  run "$B_RAW" --restore-mirror "$kept"
  [ "$status" -eq 10 ]
  [[ "$output" == *"the jar was changed after it was kept"* ]]
  [ "$(cat "$TMPDIR_T/nh/modules/Foo-rt.jar")" = "deployed" ]
}

# ================= kit freshness: first stdout line names the kit revision; a stale kit is a FAIL (retro R9 ΔB5) =================
# Mutation: BS-kit-stale -- dropping the REFUSED stale/diverged case turns K2 red (the run goes on, exit 0).
_kit_resolver() { # <exit> <stdout> <stderr>
  printf '#!/usr/bin/env bash\n[ -z "%s" ] || printf "%%s\\n" "%s"\n[ -z "%s" ] || printf "%%s\\n" "%s" >&2\nexit %s\n' \
    "$2" "$2" "$3" "$3" "$1" > "$TMPDIR_T/resolve.sh"
  chmod +x "$TMPDIR_T/resolve.sh"
  export BUILD_N4_KIT_CHECK=1 BUILD_N4_KIT_RESOLVE="$TMPDIR_T/resolve.sh"
}

@test "K1: a fresh kit: the first stdout line is '==> kit: KIT=<dir> SHA=<sha> (origin/main, clean)' and the chain runs" {
  _kit_resolver 0 "KIT=/k/build-n4-module-kit SHA=abc1234 (origin/main, clean)" ""
  run bash -c '"$0" "$@" 2>/dev/null' "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [ "${lines[0]}" = "==> kit: KIT=/k/build-n4-module-kit SHA=abc1234 (origin/main, clean)" ]
  [ -f "$TMPDIR_T/gradlew.calls.log" ]
}

@test "K2: a kit behind origin/main is a FAIL (exit 10) before gradle" {
  _kit_resolver 2 "" "kit-resolve: REFUSED stale: /k is 3 commit(s) behind origin/main — run kit-resolve.sh --refresh"
  run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 10 ]
  [[ "$output" == *"build.sh: FAIL — the kit is behind origin/main (a stale kit runs old gates): kit-resolve: REFUSED stale: /k is 3 commit(s) behind origin/main — run kit-resolve.sh --refresh"* ]]
  [ ! -e "$TMPDIR_T/gradlew.calls.log" ]
}

@test "K3: a dirty kit is not a stale one: '==> kit: <dir> freshness unchecked — <why>' and the chain runs" {
  _kit_resolver 2 "" "kit-resolve: REFUSED dirty: /k has uncommitted changes (2 path(s))"
  run bash -c '"$0" "$@" 2>/dev/null' "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [ "${lines[0]}" = "==> kit: $KIT freshness unchecked — kit-resolve: REFUSED dirty: /k has uncommitted changes (2 path(s))" ]
}

@test "K4: BUILD_N4_KIT_CHECK=0 skips the check: no kit line, the resolver is not run" {
  _kit_resolver 2 "" "kit-resolve: REFUSED stale: /k is 3 commit(s) behind origin/main"
  BUILD_N4_KIT_CHECK=0 run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" != *"==> kit:"* ]]
}

@test "BS-tmp-fallback: with TMPDIR unset and no --scratch the temporaries fall back to /tmp: a WARN with the --scratch hint, the build still passes (#1510)" {
  run env -u TMPDIR "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" == *"build.sh: WARN — TMPDIR is not set and no --scratch"* ]]
  [[ "$output" == *"pass --scratch <dir> or export TMPDIR"* ]]
  mkdir -p "$TMPDIR_T/scr"
  run env -u TMPDIR "$B" --scratch "$TMPDIR_T/scr" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" != *"TMPDIR is not set"* ]]
  TMPDIR="$TMPDIR_T/scr" run "$B" "$ROOT" Foo "$TMPDIR_T/nh"
  [ "$status" -eq 0 ]
  [[ "$output" != *"TMPDIR is not set"* ]]
}
