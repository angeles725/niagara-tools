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

@test "DLT4b: the request adapter hands the forced-change screen a plain DTO, not a Baja scheme (#1567 F8)" {
  # Named mutation: take a BAuthenticationScheme in a strengthJson helper again -> the checks below fail.
  R="$LOGIN_DIR/LoginRequest.java"
  grep -q 'static PasswordStrength strengthOf(String username)' "$R"
  if grep -qE 'static [A-Za-z]+ (strengthJson|schemeOf)\(' "$R"; then echo "a Baja-typed helper is back"; false; fi
  grep -q 'PasswordStrength.json(LoginRequest.strengthOf(user))' "$LOGIN_DIR/BModuleALoginTemplate.java"
  # the DTO and its JSON builder import nothing from Baja or the servlet API
  if grep -qE '^import (javax|com\.tridium)' "$LOGIN_DIR/model/PasswordStrength.java"; then echo "the DTO imports Baja"; false; fi
  [ -f "$FILES/srcTest/test/com/example/ModuleA/login/model/PasswordStrengthTest.java" ]
}

@test "DLT5: the docs state the same-screen rule and no longer call the per-user page an accepted limitation" {
  ! grep -qi 'accepted limitation' "$TPL/README.md" || return 1
  ! grep -qi 'known limitation, accepted' "$KIT/types/dashboard.md" || return 1
  grep -q 'SchemeChoice' "$TPL/README.md"
  grep -q 'The screen does not depend on the user name' "$KIT/types/dashboard.md"
  grep -q 'No login token on the forms' "$KIT/types/dashboard.md"
}

@test "DLT6: login.js gives the form back when the SCRAM exchange never answers, and a late answer still ends the sign-in (#1548)" {
  # Named mutation: drop the win.setTimeout fallback -> the button stays disabled and no notice is shown.
  command -v node >/dev/null 2>&1 || { echo "node is not on PATH"; false; }
  JS="${LOGIN_JS:-$FILES/src/rc/modulea-login/login.js}"
  cat > "$BATS_TEST_TMPDIR/login-timeout.js" <<'JSEOF'
// login-timeout.js <login.js>: submits the password form against a SCRAM client that never answers.
const fs = require('fs');
const src = fs.readFileSync(process.argv[2], 'utf8');
const mk = (id) => ({
  id, value: id === 'username' ? 'u' : 'p', disabled: false, className: '', textContent: '', attrs: {}, listeners: {},
  addEventListener(t, f) { this.listeners[t] = f; },
  setAttribute(n, v) { this.attrs[n] = v; },
});
const byId = {};
['login-form', 'username', 'password', 'login-submit'].forEach((id) => { byId[id] = mk(id); });
const page = { inserted: 0, removed: 0, insertBefore() { this.inserted++; }, removeChild() { this.removed++; } };
byId['login-form'].parentNode = page;
const doc = { getElementById: (id) => byId[id] || null, createElement: () => Object.assign(mk('x'), { parentNode: page }) };
const timers = [], cleared = [], replaced = [];
let cb = null;
const win = {
  location: { protocol: 'https:', replace: (u) => replaced.push(u) },
  sjcl: { hash: { sha256: 1 } },
  ScramShaClient: { authenticate: (a, u, p, h, c) => { cb = c; } },
  setTimeout: (f, ms) => { timers.push({ f, ms }); return timers.length; },
  clearTimeout: (id) => cleared.push(id),
};
new Function('window', 'document', src)(win, doc);
const submit = () => byId['login-form'].listeners.submit({ preventDefault() {} });
const out = {};
submit();
out.afterSubmit = { disabled: byId['login-submit'].disabled, timers: timers.length, ms: timers[0] && timers[0].ms, notices: page.inserted };
timers[0].f();
out.afterTimeout = { disabled: byId['login-submit'].disabled, notices: page.inserted, replaced: replaced.length };
submit();                                   // the user tries again: the old notice goes, a new timer starts
out.afterRetry = { disabled: byId['login-submit'].disabled, removed: page.removed, timers: timers.length };
cb.ok();                                    // the answer arrives: the sign-in goes on and the timer is cleared
out.afterAnswer = { replaced: replaced, cleared: cleared };
timers[1].f();                              // a stale timer after the answer does nothing
out.afterStale = { notices: page.inserted, disabled: byId['login-submit'].disabled };
console.log(JSON.stringify(out));
JSEOF
  run node "$BATS_TEST_TMPDIR/login-timeout.js" "$JS"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [ "$output" = '{"afterSubmit":{"disabled":true,"timers":1,"ms":20000,"notices":0},"afterTimeout":{"disabled":false,"notices":1,"replaced":0},"afterRetry":{"disabled":true,"removed":1,"timers":2},"afterAnswer":{"replaced":["/j_security_check/"],"cleared":[2]},"afterStale":{"notices":1,"disabled":true}}' ] || { echo "$output"; false; }
}

@test "DLT7: the service defers the auto setup with Clock.schedule; stationStarted does not walk the station (#1548)" {
  # Named mutation: call AutoSetupActivator.apply(this) inside stationStarted() again -> the body check fails.
  S="$FILES/src/com/example/ModuleA/BModuleAService.java"
  body="$(sed -n '/public void stationStarted()/,/^  }/p' "$S")"
  [ -n "$body" ]
  [[ "$body" != *AutoSetupActivator* ]] || { echo "$body"; false; }
  [[ "$body" == *scheduleAutoSetup* ]]
  grep -q 'name = "runAutoSetup"' "$S"
  grep -q 'public void doRunAutoSetup(Context cx)' "$S"
  grep -q 'Clock.schedule(this, BRelTime.make(Math.max(SETUP_DELAY_MS, 1L)), getAction("runAutoSetup"), null)' "$S"
  # the deferred action checks the service still runs (apply() checks autoSetup), and the service cancels it on stop
  grep -q 'if (!isRunning()) return;' "$S"
  grep -q 'setupTicket.cancel();' "$S"
  # the servlet search stops at the first match instead of counting every instance of the whole tree
  A="$FILES/src/com/example/ModuleA/setup/AutoSetupActivator.java"
  grep -q 'AutoSetup.anyInTree(' "$A"
  ! grep -q 'private static int count(' "$A" || return 1
}

@test "DLT8: the wsAnnotation add exists once and no java file of the template imports a class twice (#1548)" {
  # Named mutation: inline BWsAnnotation.make(...) in a second place, or repeat an import line -> a check fails.
  A="$FILES/src/com/example/ModuleA/setup/AutoSetupActivator.java"
  [ "$(grep -c 'BWsAnnotation.make(' "$A")" -eq 1 ]
  [ "$(grep -c 'placeOnWsGrid(' "$A")" -eq 4 ]   # the helper's declaration and its three uses
  while IFS= read -r f; do
    dup="$(grep '^import ' "$f" | sort | uniq -d)"
    [ -z "$dup" ] || { echo "$f imports twice: $dup"; false; }
  done < <(find "$FILES" -name '*.java')
}

@test "DLT10: the password-expiry text is formatted in the station's zone, never the bare JVM default (#1562)" {
  # Named mutation: build the formatter in LoginRequest again (no zone set) -> a check fails. The zone itself is
  # pinned by LoginPageTest (DLT1).
  R="$LOGIN_DIR/LoginRequest.java"
  if grep -q 'SimpleDateFormat' "$R"; then echo "LoginRequest builds a SimpleDateFormat"; false; fi
  grep -q 'BTimeZone.getLocal()' "$R"
  grep -q 'LoginPage.expiresText(millis, stationZone())' "$R"
  grep -q 'f.setTimeZone(' "$LOGIN_DIR/model/LoginPage.java"
}
