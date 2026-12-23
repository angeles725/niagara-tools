#!/usr/bin/env bats
# frontend-budget.sh (#1578): the front-end performance rules measured, not grepped. A node harness loads the page of
# a ux rc dir against a fake clock, document and station and compares eight metrics with a budget (module file, else
# the kit defaults). The MinimalDash fixture passes on the kit defaults; each seeded regression, made on a COPY of the
# fixture rc dir, fails exactly its metric, with exit 1, and leaves the input as it found it.

bats_require_minimum_version 1.5.0

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
  FB="$KIT/toolbelt/frontend-budget.sh"
  FIXTURE_RC="$KIT/fixtures/MinimalDash/MinimalDash/MinimalDash-ux/src/rc"
  RC="$BATS_TEST_TMPDIR/rc"
  cp -R "$FIXTURE_RC" "$RC"
}

# tree_sum <dir>: one checksum line per file, so a before/after comparison sees any change to the input.
tree_sum() { (cd "$1" && find . -type f -print0 | sort -z | xargs -0 sha256sum); }

# has_line <exact line>: $output holds the whole line, else the test fails and says what was there.
has_line() {
  if grep -qxF -- "$1" <<<"$output"; then return 0; fi
  printf 'missing line: %s\n--- output ---\n%s\n' "$1" "$output" >&2
  return 1
}

# only_failing <metric...>: every FAIL row in $output is one of the named metrics, and each named one has a row.
only_failing() {
  local got want
  got="$(grep -c '^FAIL ' <<<"$output" || true)"
  want="$#"
  if [ "$got" -ne "$want" ]; then
    printf 'expected %s FAIL rows, got %s\n--- output ---\n%s\n' "$want" "$got" "$output" >&2
    return 1
  fi
}

# run_seeded: run the tool on the seeded copy; it exits 1 and leaves every file of the copy as it was.
run_seeded() {
  local before after
  before="$(tree_sum "$RC")"
  run "$FB" "$RC"
  after="$(tree_sum "$RC")"
  [ "$status" -eq 1 ]
  [ "$before" = "$after" ]
}

@test "FB1: the MinimalDash fixture passes on the kit defaults, with these exact metrics" {
  run --separate-stderr "$FB" "$FIXTURE_RC"
  [ "$status" -eq 0 ]
  # shellcheck disable=SC2154  # $stderr is set by bats run --separate-stderr
  [ -z "$stderr" ]
  has_line "frontend-budget: $FIXTURE_RC"
  has_line "budget: kit defaults ($KIT/frontend-budget.defaults.json)"
  has_line "PASS requestsPerMinuteVisible 12 (budget <= 15)"
  has_line "PASS requestsPerMinuteHidden 0 (budget <= 0)"
  has_line "PASS overlappingPolls 0 (budget <= 0)"
  has_line "PASS intervalPolls 0 (budget <= 0)"
  has_line "PASS leakedSubscriptions 0 (budget <= 0)"
  has_line "PASS jsBytes 7501 (budget <= 307200)"
  has_line "PASS scriptFiles 6 (budget <= 10)"
  has_line "PASS timeToFirstDataMs 50 (budget <= 1500)"
  has_line "frontend-budget: PASS (8 of 8 metrics within budget)"
}

@test "FB2: a page that polls with setInterval fails intervalPolls only" {
  printf '%s\n' \
    'var MinimalDashStore = (function () {' \
    '  function create(api, cfg) {' \
    '    var subs = [];' \
    '    function publish(d) { subs.forEach(function (fn) { fn({ status: d, error: null, sessionEnded: false }); }); }' \
    '    function poll() { return api.status(cfg).then(publish); }' \
    '    return {' \
    '      subscribe: function (fn) { subs.push(fn); fn({ status: null, error: null, sessionEnded: false }); },' \
    '      poll: poll,' \
    '      start: function () {' \
    '        poll();' \
    '        return setInterval(function () { if (!document.hidden) { poll(); } }, cfg.pollMs);' \
    '      }' \
    '    };' \
    '  }' \
    '  return { create: create };' \
    '}());' > "$RC/js/store.js"
  run_seeded
  has_line "FAIL intervalPolls 1 (budget <= 0)"
  has_line "frontend-budget: FAIL (1 of 8 metrics over budget)"
  only_failing intervalPolls
}

@test "FB3: a poll that ignores document.hidden fails requestsPerMinuteHidden only" {
  sed -i 's/document\.hidden === true/false/' "$RC/js/store.js"
  run_seeded
  has_line "FAIL requestsPerMinuteHidden 12 (budget <= 0)"
  has_line "frontend-budget: FAIL (1 of 8 metrics over budget)"
  only_failing requestsPerMinuteHidden
}

@test "FB4: a listener added on every page change and never removed fails leakedSubscriptions only" {
  sed -i "s|store.subscribe(function (state) { MinimalDashStatus(el, state); });|&\n    window.addEventListener('hashchange', function () { document.addEventListener('visibilitychange', function () {}); });|" \
    "$RC/js/pages/home.js"
  run_seeded
  has_line "FAIL leakedSubscriptions 3 (budget <= 0)"
  only_failing leakedSubscriptions
}

@test "FB5: a poll that reschedules before its read settles overlaps on a slow station: overlappingPolls only" {
  sed -i 's/timeoutMs: 4000/timeoutMs: 60000/' "$RC/js/config.js"
  sed -i 's/inFlight = true;/inFlight = false; timer = setTimeout(tick, cfg.pollMs);/' "$RC/js/store.js"
  run_seeded
  has_line "FAIL overlappingPolls 2 (budget <= 0)"
  only_failing overlappingPolls
}

@test "FB6: 400 kB of added script fails jsBytes only" {
  { printf '/*'; head -c 400000 /dev/zero | tr '\0' 'x'; printf '*/\n'; } >> "$RC/js/config.js"
  run_seeded
  has_line "FAIL jsBytes 407506 (budget <= 307200)"
  only_failing jsBytes
}

@test "FB7: a first read delayed by one poll period fails timeToFirstDataMs only" {
  sed -i 's/^        tick();$/        timer = setTimeout(tick, cfg.pollMs);/' "$RC/js/store.js"
  run_seeded
  has_line "FAIL timeToFirstDataMs 5050 (budget <= 1500)"
  only_failing timeToFirstDataMs
}

@test "FB8: a page script that throws on load fails closed with a pageLoad row" {
  printf 'throw new Error("boom");\n' >> "$RC/js/main.js"
  run_seeded
  has_line "FAIL pageLoad js/main.js threw: boom"
}

@test "FB9: the module's frontend-budget.json overrides per key; the other keys keep the kit default" {
  printf '{ "requestsPerMinuteVisible": 5 }\n' > "$RC/frontend-budget.json"
  run_seeded
  has_line "budget: $RC/frontend-budget.json over kit defaults ($KIT/frontend-budget.defaults.json)"
  has_line "FAIL requestsPerMinuteVisible 12 (budget <= 5)"
  has_line "PASS jsBytes 7501 (budget <= 307200)"
  only_failing requestsPerMinuteVisible
}

@test "FB10: --budget <file> wins over the module file, and a looser budget lets the same page pass" {
  printf '{ "requestsPerMinuteVisible": 5 }\n' > "$RC/frontend-budget.json"
  printf '{ "requestsPerMinuteVisible": 20 }\n' > "$BATS_TEST_TMPDIR/loose.json"
  run "$FB" "$RC" --budget "$BATS_TEST_TMPDIR/loose.json"
  [ "$status" -eq 0 ]
  has_line "budget: $BATS_TEST_TMPDIR/loose.json over kit defaults ($KIT/frontend-budget.defaults.json)"
  has_line "PASS requestsPerMinuteVisible 12 (budget <= 20)"
}

@test "FB11: usage errors exit 2 with one line on stderr: no argument, no index.html, unknown key, bad value" {
  run --separate-stderr "$FB"
  [ "$status" -eq 2 ]
  # shellcheck disable=SC2154  # $stderr is set by bats run --separate-stderr
  [ "$stderr" = "usage: frontend-budget.sh <ux-rc-dir> [--budget <file>]" ]
  mkdir "$BATS_TEST_TMPDIR/empty"
  run --separate-stderr "$FB" "$BATS_TEST_TMPDIR/empty"
  [ "$status" -eq 2 ]
  [ "$stderr" = "frontend-budget: $BATS_TEST_TMPDIR/empty: no index.html" ]
  printf '{ "requestsPerMinuteVisble": 5 }\n' > "$BATS_TEST_TMPDIR/typo.json"
  run --separate-stderr "$FB" "$RC" --budget "$BATS_TEST_TMPDIR/typo.json"
  [ "$status" -eq 2 ]
  [ "$stderr" = "frontend-budget: $BATS_TEST_TMPDIR/typo.json: unknown budget key requestsPerMinuteVisble" ]
  printf '{ "jsBytes": -1 }\n' > "$BATS_TEST_TMPDIR/neg.json"
  run --separate-stderr "$FB" "$RC" --budget "$BATS_TEST_TMPDIR/neg.json"
  [ "$status" -eq 2 ]
  [ "$stderr" = "frontend-budget: $BATS_TEST_TMPDIR/neg.json: jsBytes must be a number >= 0" ]
  run --separate-stderr "$FB" "$RC" --budget "$BATS_TEST_TMPDIR/missing.json"
  [ "$status" -eq 2 ]
  [ "$stderr" = "frontend-budget: $BATS_TEST_TMPDIR/missing.json: cannot read the budget file" ]
}

@test "FB12: without node on PATH the launcher exits 3 and says so" {
  mkdir "$BATS_TEST_TMPDIR/nobin"
  run --separate-stderr env PATH="$BATS_TEST_TMPDIR/nobin" "$BASH" "$FB" "$RC"
  [ "$status" -eq 3 ]
  # shellcheck disable=SC2154  # $stderr is set by bats run --separate-stderr
  [ "$stderr" = "frontend-budget: node is not on PATH (the harness is a node script; PREREQS.md)" ]
}

@test "FB13: -h prints the header and exits 0" {
  run "$FB" -h
  [ "$status" -eq 0 ]
  [[ "$output" == "frontend-budget.sh — "* ]]
}

@test "FB14: a page that reads with XMLHttpRequest instead of fetch is measured the same way" {
  printf '%s\n' \
    'var MinimalDashApi = {' \
    '  reads: { "GET /api/status": ["status"] },' \
    '  isSessionImportError: function () { return false; },' \
    '  status: function (cfg) {' \
    '    return new Promise(function (resolve, reject) {' \
    '      var x = new XMLHttpRequest();' \
    '      x.open("GET", cfg.apiBase + "/status");' \
    '      x.setRequestHeader("X-Requested-With", "XMLHttpRequest");' \
    '      x.onload = function () { resolve(JSON.parse(x.responseText)); };' \
    '      x.onerror = function () { reject(new Error("net")); };' \
    '      x.send();' \
    '    });' \
    '  }' \
    '};' > "$RC/js/services/api.js"
  run "$FB" "$RC"
  [ "$status" -eq 0 ]
  has_line "PASS requestsPerMinuteVisible 12 (budget <= 15)"
  has_line "PASS timeToFirstDataMs 50 (budget <= 1500)"
}

@test "FB15: the fake XMLHttpRequest fires what a browser fires on an abort, a timeout and an abort after the load" {
  cat >> "$RC/js/main.js" <<'JS'
var seen = [];
function read(name, timeout) {
  var x = new XMLHttpRequest();
  ['readystatechange', 'load', 'abort', 'timeout', 'loadend'].forEach(function (type) {
    x.addEventListener(type, function () { seen.push(name + ':' + type + ':' + x.readyState + ':' + x.status); });
  });
  x.open('GET', '/probe');
  x.timeout = timeout;
  x.send();
  return x;
}
var aborted = read('a', 0);
aborted.abort();
seen.push('after:' + aborted.readyState);
read('t', 10);
var done = read('d', 0);
setTimeout(function () { done.abort(); }, 100);
setTimeout(function () { throw new Error(seen.join(' ')); }, 200);
JS
  run --separate-stderr "$FB" "$RC"
  # shellcheck disable=SC2154  # $stderr is set by bats run --separate-stderr
  output="$stderr"
  has_line "frontend-budget: note: a:readystatechange:4:0 a:abort:4:0 a:loadend:4:0 after:0 t:readystatechange:4:0 t:timeout:4:0 t:loadend:4:0 d:readystatechange:4:200 d:load:4:200 d:loadend:4:200"
}
