/*
 * MinimalDashSessionSpec.js — a lost session stops the pollers (types/dashboard.md § Poll loop reliability).
 *
 * A mocked fetch answers the login HTML page where JSON was expected: the store ends the session once (its loop
 * stops: no timer is pending and none fires a read; it shows one message, goes to login once) and a later poll adds
 * no request and no message. A network failure and an HTTP error stay ordinary errors that keep the loop running
 * (the next read is scheduled). An outage longer than reloadAfterMs never reloads while the reads fail (the browser
 * would show its own error page and stop); the page reloads once, on the first read that answers. The loop is self-scheduled with setTimeout, so setTimeout/clearTimeout are mocked. Offline, no browser:
 * node srcTest/rc/spec/MinimalDashSessionSpec.js (exit 0 pass, 1 a problem). Not a Jasmine/Karma spec: the spec
 * aggregator does not list it.
 */
var path = require('path');
var js = path.join(__dirname, '..', '..', '..', 'src', 'rc', 'js');
var Config = require(path.join(js, 'config.js'));
var Api = require(path.join(js, 'services', 'api.js'));
var Store = require(path.join(js, 'store.js'));
var Status = require(path.join(js, 'components', 'status.js'));
var problems = [];
function check(ok, what) { if (!ok) { problems.push(what); } }

var realSetTimeout = global.setTimeout;
var realClearTimeout = global.clearTimeout;
var timers = [];
global.setTimeout = function (fn) { var t = { fn: fn, live: true }; timers.push(t); return t; };
global.clearTimeout = function (t) { if (t) { t.live = false; } };
function pending() { return timers.filter(function (t) { return t.live; }).length; }
function fire() { timers.filter(function (t) { return t.live; }).forEach(function (t) { t.live = false; t.fn(); }); }
function flush() { return new Promise(function (r) { setImmediate(r); }); }

var fetches = 0;
function mockFetch(answer) { global.fetch = function () { fetches += 1; return answer(); }; }
function loginPage() {
  return Promise.resolve({
    ok: true, redirected: true,
    headers: { get: function () { return 'text/html; charset=utf-8'; } },
    json: function () { return Promise.reject(new SyntaxError('Unexpected token \'<\', "<!DOCTYPE "... is not valid JSON')); }
  });
}
function jsonOk() {
  return Promise.resolve({
    ok: true, redirected: false,
    headers: { get: function () { return 'application/json'; } },
    json: function () { return Promise.resolve({ status: 'ok' }); }
  });
}

/** A store over the mocked fetch with a fake element, a login counter and the states it published. */
function build() {
  timers = [];
  var seen = { logins: 0, states: [], el: { textContent: '' } };
  var cfg = Object.assign({}, Config, { pollMs: 10 });
  seen.store = Store.create(Api, cfg, function () { seen.logins += 1; });
  seen.cfg = cfg;
  seen.store.subscribe(function (s) { seen.states.push(s); Status(seen.el, s); });
  return seen;
}
function ended(seen) { return seen.states.filter(function (s) { return s.sessionEnded; }).length; }

function sessionCase() {
  mockFetch(loginPage);
  var s = build();
  s.store.start();
  return s.store.poll().then(function () {
    check(s.logins === 1, 'login HTML: expected one go-to-login, got ' + s.logins);
    check(pending() === 0, 'login HTML: a read is still scheduled after the session ended');
    check(ended(s) === 1, 'login HTML: expected one session message, got ' + ended(s));
    check(s.el.textContent === Config.sessionEndedText, 'login HTML: the message is "' + s.el.textContent + '"');
    check(s.el.textContent.indexOf('SyntaxError') === -1, 'login HTML: a parse error reached the page');
    var before = fetches;
    fire();
    return s.store.poll().then(flush).then(function () {
      check(fetches === before, 'after the session ended a poll or a timer still sent a request');
      check(pending() === 0, 'after the session ended a read was scheduled');
      s.store.start();
      check(fetches === before && pending() === 0, 'start() after the session ended sent a request or scheduled a read');
      check(s.logins === 1 && ended(s) === 1, 'after the session ended a poll added a login or a message');
    });
  });
}

function networkCase() {
  mockFetch(function () { return Promise.reject(new TypeError('Failed to fetch')); });
  var s = build();
  s.store.start();
  return s.store.poll().then(flush).then(function () {
    check(s.logins === 0 && ended(s) === 0, 'network failure: ended the session');
    check(pending() === 1, 'network failure: the next read was not scheduled (' + pending() + ' pending)');
    var before = fetches;
    fire();
    check(fetches === before + 1, 'network failure: the scheduled read sent no request');
    check(/Failed to fetch/.test(s.el.textContent), 'network failure: the error is not shown');
  }).then(outageCase);
}

/** The station is away past reloadAfterMs, then answers: poll on, reload once, only when it answers. */
function outageCase() {
  var realNow = Date.now;
  var now = 1000;
  var reloads = 0;
  Date.now = function () { return now; };
  global.location = { reload: function () { reloads += 1; } };
  mockFetch(function () { return Promise.reject(new TypeError('Failed to fetch')); });
  var s = build();
  now += s.cfg.reloadAfterMs + 1000;
  return s.store.poll().then(function () { return s.store.poll(); }).then(function () {
    check(reloads === 0, 'outage: the page reloaded while the reads still fail (' + reloads + ')');
    mockFetch(jsonOk);
    return s.store.poll();
  }).then(function () {
    check(reloads === 1, 'outage: expected one reload when a read answers again, got ' + reloads);
    return s.store.poll();
  }).then(function () {
    check(reloads === 1, 'outage: a later read reloaded again (' + reloads + ')');
    now += s.cfg.reloadAfterMs + 1000;   // a long pause with no failed read (a hidden page) is no outage
    return s.store.poll();
  }).then(function () {
    check(reloads === 1, 'outage: a pause with no failed read reloaded (' + reloads + ')');
    mockFetch(function () { return Promise.reject(new TypeError('Failed to fetch')); });
    return s.store.poll();
  }).then(function () {
    mockFetch(jsonOk);
    return s.store.poll();
  }).then(function () {
    check(reloads === 1, 'outage: a failure shorter than the limit reloaded (' + reloads + ')');
    Date.now = realNow;
    delete global.location;
  });
}

function httpErrorCase() {
  mockFetch(function () {
    return Promise.resolve({ ok: false, status: 500, redirected: false, headers: { get: function () { return 'text/html'; } } });
  });
  var s = build();
  return s.store.poll().then(function () {
    check(s.logins === 0 && ended(s) === 0, 'HTTP 500 page: ended the session');
  });
}

function okCase() {
  mockFetch(jsonOk);
  var s = build();
  return s.store.poll().then(function () {
    check(s.logins === 0 && ended(s) === 0, 'JSON answer: ended the session');
    check(s.el.textContent === 'status: ok', 'JSON answer: the page shows "' + s.el.textContent + '"');
  });
}

function chunkCase() {
  var htmlMime = new TypeError('Expected a JavaScript-or-Wasm module script but the server responded with a MIME type of "text/html".');
  check(Api.isSessionImportError(htmlMime), 'a chunk import answered with text/html is not an ended session');
  check(!Api.isSessionImportError(new TypeError('Failed to fetch dynamically imported module')), 'a plain import failure counts as an ended session');
  check(!Api.isSessionImportError(null), 'a null import error counts as an ended session');
  var s = build();
  s.store.endSession();
  s.store.endSession();
  check(s.logins === 1 && ended(s) === 1, 'endSession is not a latch: ' + s.logins + ' logins, ' + ended(s) + ' messages');
}

sessionCase().then(networkCase).then(httpErrorCase).then(okCase).then(chunkCase).then(function () {
  global.setTimeout = realSetTimeout;
  global.clearTimeout = realClearTimeout;
  if (problems.length) {
    console.error(problems.join('\n'));
    process.exit(1);
  }
  console.log('session: 5 case(s) OK');
});
