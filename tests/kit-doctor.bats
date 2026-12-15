#!/usr/bin/env bats
# shellcheck disable=SC2030,SC2031  # each @test is its own subshell; the FAKE_* exports are meant to stay in it
# Tests for scripts/doctor.sh (go/cmd/kit-doctor, go/internal/kitdoctor): the one doctor command of the developer
# environment, kit issue #1552. Every case runs in a fake environment: a temporary HOME, a fake kit whose check
# scripts are stubs that answer from $FAKE_* variables and log their arguments, and a stub `gh` first on PATH.
# The cases FAIL, never skip, when a tool they need (zip, python3, go) is missing.

setup_file() {
  local root; root="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime via root
  . "$root/go/go-tool.sh"
  go_tool_bin "$root/go" kit-doctor >/dev/null || return 1
}

setup() {
  REPO="$(cd "$BATS_TEST_DIRNAME/.." && pwd)"
  T="$(mktemp -d)"
  export HOME="$T/home" LOG="$T/calls.log"
  unset NIAGARA_HOME JAVA_HOME
  mkdir -p "$HOME" "$T/bin" "$T/kit/scripts" "$T/kit/build-n4-module-kit/toolbelt"
  # shellcheck disable=SC1091  # go/ helper, resolved at runtime via REPO
  . "$REPO/go/go-tool.sh"
  BIN="$(go_tool_bin "$REPO/go" kit-doctor)" || { echo "kit-doctor did not build (no Go toolchain?)" >&2; return 1; }
  command -v zip >/dev/null || { echo "zip is required by this test and is missing" >&2; return 1; }
  command -v python3 >/dev/null || { echo "python3 is required by this test and is missing" >&2; return 1; }
  _stub "$T/kit/build-n4-module-kit/toolbelt/preflight.sh" PREFLIGHT
  _stub "$T/kit/build-n4-module-kit/toolbelt/host-budget.sh" HOSTBUDGET
  _stub "$T/kit/scripts/install-hooks.sh" HOOKS
  _stub "$T/kit/scripts/check-skill-drift.sh" DRIFT
  # shellcheck disable=SC2016  # the stub's own $-expressions
  printf '#!/bin/sh\necho "gh $*" >> "$LOG"\necho "Logged in as someone token ghp_CANARY123"\nexit "${FAKE_GH_EXIT:-0}"\n' > "$T/bin/gh"
  chmod +x "$T/bin/gh"
  export PATH="$T/bin:$PATH"
  export FAKE_PREFLIGHT_OUT=$'FAIL  win-path  x\nPASS  jdk8  JDK 8 found: /usr/lib/jvm/jdk8\nFAIL  plugin-pin  y'
  export FAKE_PREFLIGHT_EXIT=1
  export FAKE_HOSTBUDGET_OUT=$'PASS threads 1/2\nPASS disk:/ 1.0GB/2.0GB (50% used)'
  export FAKE_DRIFT_OUT='PASS  skill-drift  build-n4-module[claude]  installed copy matches'
  _install "$T/n/Niagara-4.15.6.20" 4.15.6.20
  _profile
}
teardown() { rm -rf "$T"; }

# _stub <path> <NAME>: a script that logs its arguments and answers from FAKE_<NAME>_OUT / FAKE_<NAME>_EXIT.
_stub() {
  # shellcheck disable=SC2016,SC2059  # the stub's own expressions; the format is ours
  printf '#!/usr/bin/env bash\necho "%s $*" >> "$LOG"\nvar_out=FAKE_%s_OUT; var_exit=FAKE_%s_EXIT\n[ -z "${!var_out:-}" ] || printf "%%s\\n" "${!var_out}"\nexit "${!var_exit:-0}"\n' \
    "$(basename "$1")" "$2" "$2" > "$1"
}
_install() {  # <dir> <version>: a Niagara installation as the version reader sees it
  mkdir -p "$1/modules" "$T/jar/META-INF"
  printf '<module name="baja" vendor="Tridium" vendorVersion="%s" nre="true">\n</module>\n' "$2" > "$T/jar/META-INF/module.xml"
  (cd "$T/jar" && zip -q "$1/modules/baja.jar" META-INF/module.xml)
}
_profile() {  # a signing profile file holding a recognisable canary, never to be echoed
  mkdir -p "$HOME/.tridium/security"
  printf 'PRIVATE-CANARY-9931\n' > "$HOME/.tridium/security/niagara.signing.xml"
  chmod 600 "$HOME/.tridium/security/niagara.signing.xml"
}
_doctor() { run "$BIN" --kit "$T/kit" --niagara-root "$T/n" --jvm-dir /fake/jvm "$@"; }

@test "KD1: every check passes -> seven PASS rows and exit 0" {
  _doctor
  [ "$status" -eq 0 ]
  [ "$(grep -c '^PASS  ' <<<"$output")" -eq 7 ]
  for row in "Java 8 toolchain" "Niagara installs found" "Signing configuration" "Disk and GOCACHE budget" \
             "Git hooks" "Skills drift" "gh auth"; do
    [[ "$output" == *"$row"* ]] || { echo "no row: $row" >&2; false; }
  done
  [[ "$output" == *"JDK 8 found: /usr/lib/jvm/jdk8"* ]]
  [[ "$output" == *"4.15.6.20"* ]]
}

@test "KD2: a WARN row exits 0 and names the fix; --strict makes it exit 1" {
  export FAKE_GH_EXIT=1
  _doctor
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  gh auth"* ]]
  [[ "$output" == *"fix: gh auth login"* ]]
  _doctor --strict
  [ "$status" -eq 1 ]
}

@test "KD3: a FAIL row exits 1 with the check's own line and the fix" {
  export FAKE_HOOKS_EXIT=1 FAKE_HOOKS_OUT='core.hooksPath is unset: run scripts/install-hooks.sh'
  _doctor
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  Git hooks"*"core.hooksPath is unset"* ]]
  [[ "$output" == *"fix: scripts/install-hooks.sh"* ]]
  [ "$(grep -c '^PASS  ' <<<"$output")" -eq 6 ]
}

@test "KD4: --json is one document with the seven rows, a summary and the exit code" {
  export FAKE_GH_EXIT=1
  _doctor --json
  [ "$status" -eq 0 ]
  python3 -I -c '
import json, sys
d = json.loads(sys.stdin.read())
assert [r["id"] for r in d["rows"]] == ["java8", "niagara-installs", "signing-config", "disk-gocache",
                                        "git-hooks", "skills-drift", "gh-auth"], d
assert d["summary"] == {"pass": 6, "warn": 1, "fail": 0}, d
assert d["exit"] == 0 and d["rows"][6]["fix"] == "gh auth login", d
' <<<"$output"
}

@test "KD5: an unknown option and a stray argument are usage errors, exit 2" {
  _doctor --bogus
  [ "$status" -eq 2 ]
  [[ "$output" == *"usage: kit-doctor"* ]]
  _doctor stray
  [ "$status" -eq 2 ]
}

@test "KD6: signing checks the profile file by stat and never shows its content or name" {
  _doctor --json
  [ "$status" -eq 0 ]
  [[ "$output" == *"1 signing profile files present"* ]]
  [[ "$output" != *"PRIVATE-CANARY"* ]]
  [[ "$output" != *"niagara.signing.xml"* ]]
}

@test "KD7: no signing profile -> WARN naming signing-doctor.sh" {
  rm -rf "$HOME/.tridium"
  _doctor
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  Signing configuration"* ]]
  [[ "$output" == *"signing-doctor.sh"* ]]
}

@test "KD8: gh auth is only its exit code: gh auth status runs once and its output is never shown" {
  export FAKE_GH_EXIT=1
  _doctor
  [[ "$output" != *"ghp_CANARY123"* ]]
  [[ "$output" != *"Logged in"* ]]
  [ "$(grep -c '^gh auth status$' "$LOG")" -eq 1 ]
  _doctor --json
  [[ "$output" != *"CANARY"* ]]
}

@test "KD9: gh missing from PATH -> WARN, not a crash" {
  mkdir -p "$T/only-bash"; ln -s "$(command -v bash)" "$T/only-bash/bash"
  PATH="$T/only-bash" run "$BIN" --kit "$T/kit" --niagara-root "$T/n" --jvm-dir /fake/jvm
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  gh auth"*"gh not found"* ]]
}

@test "KD10: no Niagara installation -> FAIL naming NIAGARA_HOME, exit 1" {
  run "$BIN" --kit "$T/kit" --niagara-root "$T/empty" --jvm-dir /fake/jvm
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  Niagara installs found"* ]]
  [[ "$output" == *"NIAGARA_HOME"* ]]
}

@test "KD11: --niagara-home and \$NIAGARA_HOME name an installation outside the search roots" {
  _install "$T/elsewhere/n1" 4.14.0.162
  _install "$T/elsewhere/n2" 4.13.2.18
  NIAGARA_HOME="$T/elsewhere/n2" run "$BIN" --kit "$T/kit" --niagara-root "$T/empty" --niagara-home "$T/elsewhere/n1" \
    --jvm-dir /fake/jvm
  [ "$status" -eq 0 ]
  [[ "$output" == *"2 found"*"4.14.0.162"* ]]
  [[ "$output" == *"4.13.2.18"* ]]
}

@test "KD12: the existing checks run with the arguments they are documented with" {
  _doctor
  grep -q '^preflight.sh --jvm-dir /fake/jvm ' "$LOG"
  grep -qx 'install-hooks.sh --check' "$LOG"
  grep -qx 'check-skill-drift.sh --all' "$LOG"
  grep -qx 'host-budget.sh ' "$LOG" || grep -qx 'host-budget.sh' "$LOG"
}

@test "KD13: a check script that exits 3 is a FAIL row saying it could not run, never a pass" {
  export FAKE_HOSTBUDGET_EXIT=3 FAKE_HOSTBUDGET_OUT='host-budget: no Go toolchain'
  _doctor
  [ "$status" -eq 1 ]
  [[ "$output" == *"FAIL  Disk and GOCACHE budget"*"host-budget.sh could not run (exit 3)"* ]]
}

@test "KD14: the host-budget WARN (GOCACHE over its budget) is a WARN row with the trim fix" {
  export FAKE_HOSTBUDGET_OUT=$'PASS disk:/ ok\nWARN gocache 26.5GB/20.0GB (/c/go-build)'
  _doctor
  [ "$status" -eq 0 ]
  [[ "$output" == *"WARN  Disk and GOCACHE budget"*"gocache 26.5GB/20.0GB"* ]]
  [[ "$output" == *"gocache-trim.sh"* ]]
}

@test "KD15: scripts/doctor.sh is the launcher: it builds go/cmd/kit-doctor and runs it on the kit it lives in" {
  run "$REPO/scripts/doctor.sh" --help
  [ "$status" -eq 0 ]
  [[ "$output" == *"usage: kit-doctor"* ]]
  run "$REPO/scripts/doctor.sh" --kit "$T/kit" --niagara-root "$T/n" --jvm-dir /fake/jvm
  [ "$status" -eq 0 ]
  [ "$(grep -c '^PASS  ' <<<"$output")" -eq 7 ]
}

@test "KD16: the launcher exits 3 when the Go module is missing (no go-tool.sh)" {
  mkdir -p "$T/lk/scripts" "$T/lk/go"
  cp "$REPO/scripts/doctor.sh" "$T/lk/scripts/doctor.sh"
  run "$T/lk/scripts/doctor.sh"
  [ "$status" -eq 3 ]
  [[ "$output" == *"no Go module"* ]]
}
