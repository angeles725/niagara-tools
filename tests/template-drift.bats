#!/usr/bin/env bats
# shellcheck disable=SC2154  # $stderr is set by bats run --separate-stderr
# toolbelt/template-drift.sh (issue #1572): the kit fixes a module's own copy of the dashboard-login or the service-job
# template lacks. The fixtures under tests/fixtures/template-drift are copies of the templates as they were (old), as
# they are before kit-common (current) and as they are now (shared); no test reads git. Nothing here skips: a missing
# Go toolchain or scaffold tool is a broken setup and fails.

bats_require_minimum_version 1.5.0

setup_file() {
  local root
  root="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime via root
  . "$root/go/go-tool.sh"
  go_tool_bin "$root/go" template-drift >/dev/null
  go_tool_bin "$root/go" scaffold-module >/dev/null
}

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  TD="$KIT/toolbelt/template-drift.sh"
  FX="$BATS_TEST_DIRNAME/fixtures/template-drift"
}

@test "TD1: an old copy of the login and the export is reported with every missing fix, exit 1" {
  # Named mutation: drop the `. digest ( scheme == null ||` old shape from fixes_login.go -> the first row is missing.
  run "$TD" "$FX/old/Acme"
  [ "$status" -eq 1 ] || { echo "$output"; false; }
  [[ "$output" == *"dashboard-login  old  kit-common=no"* ]]
  [[ "$output" == *"service-job  old  kit-common=no"* ]]
  for fix in login-first-screen login-no-session-per-hit login-asset-paths export-formula-safe-cells \
             export-streamed-rows export-log-every-nth-row; do
    [[ "$output" == *"missing  $fix  "* ]] || { echo "no row for $fix"; echo "$output"; false; }
  done
  [[ "$output" == *"template-drift: roots=1 drift=1 dashboard-login-old=1 service-job-old=1" ]]
}

@test "TD2: the current copy and the shared-core copy are clean, exit 0, and say which one calls kit-common" {
  run "$TD" "$FX/current/Acme"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"dashboard-login  current  kit-common=no"* ]]
  [[ "$output" == *"service-job  current  kit-common=no"* ]]
  run "$TD" "$FX/shared/Acme"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"dashboard-login  current  kit-common=yes"* ]]
  [[ "$output" == *"service-job  current  kit-common=yes"* ]]
  [[ "$output" != *"missing"* ]]
}

@test "TD3: a freshly scaffolded dashboard and service module are current and call kit-common" {
  # Named mutation: edit LoginAssets.java of the template so its `ord` no longer calls SafePaths -> the copy is unknown.
  for t in dashboard service; do
    sample=()
    [ "$t" != service ] || sample=(--with-sample export)
    run "$KIT/toolbelt/scaffold-module.sh" ColdBox "$BATS_TEST_TMPDIR/$t" --type "$t" --vendor Acme "${sample[@]}"
    [ "$status" -eq 0 ] || { echo "$output"; false; }
    run "$TD" "$BATS_TEST_TMPDIR/$t/ColdBox/ColdBox"
    [ "$status" -eq 0 ] || { echo "$t: $output"; false; }
    [[ "$output" == *"  current  kit-common=yes"* ]] || { echo "$t: $output"; false; }
    [[ "$output" != *"unknown"* ]] || { echo "$t: $output"; false; }
  done
}

@test "TD4: a directory of module roots is swept, and --summary names no path" {
  mkdir -p "$BATS_TEST_TMPDIR/group"
  cp -R "$FX/old/Acme" "$BATS_TEST_TMPDIR/group/one"
  cp -R "$FX/current/Acme" "$BATS_TEST_TMPDIR/group/two"
  run "$TD" --summary "$BATS_TEST_TMPDIR/group"
  [ "$status" -eq 1 ]
  [ "$output" = "template-drift: roots=2 drift=1 dashboard-login-old=1 service-job-old=1" ]
  run "$TD" "$BATS_TEST_TMPDIR/group"
  [[ "$output" == *"group/one"* && "$output" == *"group/two"* ]]
}

@test "TD5: exit 2 on usage and 3 with no module root; stdout stays empty on both" {
  run --separate-stderr "$TD"
  [ "$status" -eq 2 ]
  [ -z "$output" ]
  [[ "$stderr" == *"usage: template-drift.sh"* ]]
  run --separate-stderr "$TD" --nope "$FX"
  [ "$status" -eq 2 ]
  mkdir -p "$BATS_TEST_TMPDIR/empty"
  run --separate-stderr "$TD" "$BATS_TEST_TMPDIR/empty"
  [ "$status" -eq 3 ]
  [ -z "$output" ]
  [[ "$stderr" == *"no module root"* ]]
}

@test "TD6: the run is read-only: the tree it reads is byte-for-byte the same afterwards" {
  cp -R "$FX/old/Acme" "$BATS_TEST_TMPDIR/ro"
  before="$(cd "$BATS_TEST_TMPDIR/ro" && find . -type f -print0 | sort -z | xargs -0 sha256sum; find . | sort)"
  run "$TD" "$BATS_TEST_TMPDIR/ro"
  [ "$status" -eq 1 ]
  after="$(cd "$BATS_TEST_TMPDIR/ro" && find . -type f -print0 | sort -z | xargs -0 sha256sum; find . | sort)"
  [ "$before" = "$after" ]
  # and it never starts version control
  ! grep -qE '(^|[^a-z-])git ' "$TD" || { echo "template-drift.sh calls git"; false; }
}

@test "TD7: the report words the missing fixes by what they do, never as a weakness" {
  run "$TD" "$FX/old/Acme"
  lowered="$(printf '%s' "$output" | tr '[:upper:]' '[:lower:]')"
  for word in vulnerab exploit attack injection; do
    [[ "$lowered" != *"$word"* ]] || { echo "names $word"; false; }
  done
  [[ "$output" == *"the first screen is chosen from the station's schemes, the same for every user name"* ]]
  [[ "$output" == *"export cells are formula-safe"* ]]
}

@test "TD8: the tool is routed in BUILD-LOOP.md and skill/SKILL.md, and BUILD-LOOP names its exit codes" {
  grep -q 'template-drift.sh' "$KIT/BUILD-LOOP.md"
  grep -q 'template-drift.sh' "$KIT/skill/SKILL.md"
  grep -q 'Exit 0 current, 1 an old shape, 2 usage, 3 no module root' "$KIT/BUILD-LOOP.md"
}

@test "TD9: the Go package's own copy of the fixtures equals the shared one" {
  # go/internal/templatedrift reads no file outside its package (the cisteps tree-reader guard), so its tests use a copy.
  # Named mutation: edit one fixture file in only one of the two places -> the diff names it.
  run diff -r "$FX" "$KIT/../go/internal/templatedrift/testdata"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
}
