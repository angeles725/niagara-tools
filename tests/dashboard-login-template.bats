#!/usr/bin/env bats
# templates/dashboard-login: the pure tests of the emitted login, the login.js https gate, and the pins that keep
# the page's choices (same first screen for every user name, no session per anonymous hit, normalised asset paths)
# true in the code and the docs. Shared by `scaffold-module-login.bats`, which pins the emitted file set.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  TPL="$KIT/templates/dashboard-login"
  FILES="$TPL/files"
  LOGIN_DIR="$FILES/src/com/example/ModuleA/login"
}

@test "DLT1: every pure test of the template passes" {
  # The CI bats job installs Java and JUnit, so a missing one is a broken setup: fail, never skip.
  command -v javac >/dev/null 2>&1 || { echo "javac is not on PATH"; false; }
  [ -n "$(find "$HOME/.gradle" -name 'junit-4.13.2.jar' 2>/dev/null | head -1)" ] || { echo "junit-4.13.2.jar not in ~/.gradle"; false; }
  # The adapters call the kitCommon cores: lay the template out as an emitted group (<group>/ModuleA/ModuleA-rt and
  # <group>/kitCommon) so the pure-test runner finds the shared sources, as it does in a scaffolded module.
  GROUP="$BATS_TEST_TMPDIR/group"
  mkdir -p "$GROUP/ModuleA" "$GROUP/kitCommon"
  cp -R "$FILES" "$GROUP/ModuleA/ModuleA-rt"
  cp -R "$KIT/templates/kit-common/kitCommon/kitCommon-rt" "$GROUP/kitCommon/kitCommon-rt"
  run env -u NIAGARA_HOME "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$GROUP/ModuleA/ModuleA-rt"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"OK ("* ]]
  [[ "$output" == *"0 failures"* ]]
}

@test "DLT2: login.js leaves the forced-change form dead on a page that is not https" {
  command -v node >/dev/null 2>&1 || { echo "node is not on PATH"; false; }
  JS="${LOGIN_JS:-$FILES/src/rc/modulea-login/login.js}"
  run node "$BATS_TEST_DIRNAME/dashboard-login-reset.js" "$JS" "http:"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [ "$output" = '{"disabled":true,"submitted":0,"notices":1}' ] || { echo "$output"; false; }
}

@test "DLT3: login.js still submits the forced-change form on an https page" {
  command -v node >/dev/null 2>&1 || { echo "node is not on PATH"; false; }
  JS="${LOGIN_JS:-$FILES/src/rc/modulea-login/login.js}"
  run node "$BATS_TEST_DIRNAME/dashboard-login-reset.js" "$JS" "https:"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [ "$output" = '{"disabled":false,"submitted":1,"notices":0}' ] || { echo "$output"; false; }
}

@test "DLT4: the request adapter creates no session for an anonymous hit and has no per-user screen choice" {
  # Named mutation: restore WebSessionUtil.getSession(req, true) in pointAtDashboard -> the first grep matches.
  ! grep -q 'getSession([a-z]*, *true)' "$LOGIN_DIR/LoginRequest.java" || return 1
  # The digest decision comes from SchemeChoice (the station's schemes), not from the requested user.
  grep -q 'SchemeChoice.apply(' "$LOGIN_DIR/LoginRequest.java"
  ! grep -q 'scheme == null' "$LOGIN_DIR/LoginRequest.java" || return 1
  body="$(sed -n '/static LoginView.Inputs inputs/,/^  }/p' "$LOGIN_DIR/LoginRequest.java")"
  [ -n "$body" ]
  [[ "$body" != *schemeOf* ]] || return 1
}

@test "DLT5: the docs state the same-screen rule and no longer call the per-user page an accepted limitation" {
  ! grep -qi 'accepted limitation' "$TPL/README.md" || return 1
  ! grep -qi 'known limitation, accepted' "$KIT/types/dashboard.md" || return 1
  grep -q 'SchemeChoice' "$TPL/README.md"
  grep -q 'The screen does not depend on the user name' "$KIT/types/dashboard.md"
  grep -q 'No login token on the forms' "$KIT/types/dashboard.md"
}
