/*
 * ModuleAChartSpec.js — the chart's request rules (types/queries.md § History chart template).
 *
 * A mocked fetch and fake timers stand in for the station and the clock. The cases pin: one request in flight per
 * chart; a range change aborts the request in flight and a late answer of it is dropped; a point budget caps what
 * reaches the chart; the poll is self-scheduled (a timer is set only after a read settles, never setInterval); a
 * login page answered where JSON was expected ends the session once and stops every read. Offline, no browser:
 * node srcTest/rc/spec/ModuleAChartSpec.js (exit 0 pass, 1 a problem). Not a Jasmine/Karma spec.
 */
var path = require('path');
var js = path.join(__dirname, '..', '..', '..', 'src', 'rc', 'js');
var Config = require(path.join(js, 'config.js'));
var Api = require(path.join(js, 'services', 'api.js'));
var Store = require(path.join(js, 'chart-store.js'));
var Chart = require(path.join(js, 'components', 'chart.js'));
var problems = [];
function check(ok, what) { if (!ok) { problems.push(what); } }

// ---- fake timers: setTimeout records, nothing fires by itself; setInterval is a failure ----
var realSetTimeout = global.setTimeout;
var realClearTimeout = global.clearTimeout;
var realSetInterval = global.setInterval;
var timers = [];
global.setTimeout = function (fn, ms) { timers.push({ fn: fn, ms: ms, live: true }); return timers.length; };
global.clearTimeout = function (id) { if (timers[id - 1]) { timers[id - 1].live = false; } };
global.setInterval = function () { problems.push('setInterval was called: the poll must self-schedule'); return 0; };
function pending() { return timers.filter(function (t) { return t.live && t.ms === Config.pollMs; }); }
function fire(t) {
  if (!t) { problems.push('poll: no timer was set to fire'); return; }
  t.live = false;
  t.fn();
}

// ---- mocked fetch: every call is kept with its signal; the test settles it ----
var calls = [];
function mockFetch(ignoreAbort) {
  calls = [];
  global.fetch = function (url, opts) {
    var call = { url: url, signal: opts && opts.signal, headers: opts && opts.headers };
    call.promise = new Promise(function (resolve, reject) {
      call.resolve = resolve;
      call.reject = reject;
      if (call.signal && !ignoreAbort) {
        call.signal.addEventListener('abort', function () {
          var e = new Error('The operation was aborted');
          e.name = 'AbortError';
          reject(e);
        });
      }
    });
    calls.push(call);
    return call.promise;
  };
}
function json(body) {
  return { ok: true, redirected: false, headers: { get: function () { return 'application/json'; } },
    json: function () { return Promise.resolve(body); } };
}
function loginPage() {
  return { ok: true, redirected: true, headers: { get: function () { return 'text/html; charset=utf-8'; } },
    json: function () { return Promise.reject(new SyntaxError('Unexpected token <')); } };
}
function series(n, extra) {
  var t = [], v = [], i;
  for (i = 0; i < n; i += 1) { t.push(1000 + i); v.push(i); }
  return Object.assign({ id: '/S/h', range: '24h', from: 0, to: 1, rollupMs: 0, records: n, skipped: 0,
    truncated: false, t: t, v: v }, extra || {});
}
function tick() { return new Promise(function (r) { realSetTimeout(r, 0); }); }

function build(over) {
  var seen = { logins: 0, states: [] };
  seen.cfg = Object.assign({}, Config, { id: '/S/h', budget: 100 }, over || {});
  seen.store = Store.create(Api, seen.cfg, function () { seen.logins += 1; });
  seen.store.subscribe(function (s) { seen.states.push(s); });
  seen.last = function () { return seen.states[seen.states.length - 1]; };
  return seen;
}

function oneInFlightCase() {
  mockFetch();
  var s = build();
  var a = s.store.load();
  var b = s.store.load();
  check(calls.length === 1, 'in flight: two loads sent ' + calls.length + ' requests');
  check(a === b, 'in flight: the second load is not the first one\'s promise');
  calls[0].resolve(json(series(5)));
  return a.then(function () {
    check(s.last().points.length === 5, 'in flight: the answer was not published');
    s.store.load();
    check(calls.length === 2, 'in flight: a load after the answer sent ' + calls.length + ' requests in all');
    calls[1].resolve(json(series(3)));
    return tick();
  });
}

function rangeChangeCase(ignoreAbort) {
  mockFetch(ignoreAbort);
  timers = [];
  var s = build();
  var stop = s.store.start();
  var first = calls[0];
  check(/range=24h/.test(first.url), 'range: the first request is not for the default range: ' + first.url);
  s.store.setRange('6h');
  check(first.signal.aborted === true, 'range: the request in flight was not aborted');
  check(calls.length === 2 && /range=6h/.test(calls[1].url), 'range: no new request for 6h: ' + calls.length);
  check(calls.filter(function (c) { return !c.signal.aborted; }).length === 1, 'range: more than one live request');
  check(s.last().range === '6h', 'range: the state is not on 6h');
  // an answer of the aborted request that arrives anyway (a transport that ignores the abort) is never shown
  first.resolve(json(series(7)));
  return tick().then(function () {
    check(s.states.every(function (x) { return x.points.length !== 7; }),
      'range: the late answer of the aborted request was shown');
    check(s.states.every(function (x) { return x.error === null; }), 'range: the abort was shown as an error');
    check(pending().length === 0, 'range: the aborted read set a timer while its replacement is in flight');
    calls[1].resolve(json(series(4)));
    return tick();
  }).then(function () {
    check(s.last().points.length === 4, 'range: the answer for 6h was not shown (' + s.last().points.length + ')');
    check(pending().length === 1, 'range: expected one timer after the replacement settled, got ' + pending().length);
    var n = calls.length;
    s.store.setRange('6h');
    s.store.setRange('1y');
    s.store.setRange('');
    check(calls.length === n, 'range: the same range or one off the allow-list sent a request');
    check(s.last().range === '6h', 'range: an invalid range changed the state');
    stop();
  });
}

function budgetCase() {
  mockFetch();
  var s = build({ budget: 100 });
  s.store.load();
  check(/max=100(&|$)/.test(calls[0].url), 'budget: the request does not carry max=100: ' + calls[0].url);
  calls[0].resolve(json(series(5000)));
  return tick().then(function () {
    var p = s.last().points;
    check(p.length <= 100 && p.length >= 2, 'budget: ' + p.length + ' points reached the chart');
    check(p[0].t === 1000 && p[p.length - 1].t === 1000 + 4999, 'budget: the first and last point were not kept');
    for (var i = 1; i < p.length; i += 1) { check(p[i].t > p[i - 1].t, 'budget: points out of order at ' + i); }
    check(Store.thin([1, 2, 3], [4, 5, 6], 10).length === 3, 'budget: thin dropped points that fit');
    check(Store.thin([], [], 10).length === 0, 'budget: thin of nothing is not empty');
    check(Store.thin([1, 2], [3, 4], 0).length === 2, 'budget: a budget below 2 is not raised to 2');
  });
}

function pollCase() {
  mockFetch();
  timers = [];
  var s = build();
  var stop = s.store.start();
  check(calls.length === 1, 'poll: start sent ' + calls.length + ' requests');
  check(pending().length === 0, 'poll: a timer was set before the read settled');
  calls[0].resolve(json(series(3)));
  return tick().then(function () {
    check(pending().length === 1 && pending()[0].ms === Config.pollMs,
      'poll: expected one timer of pollMs after the read');
    fire(pending()[0]);
    check(calls.length === 2, 'poll: the timer did not start the next read');
    check(pending().length === 0, 'poll: the next timer was set while its read was in flight');
    calls[1].reject(new TypeError('Failed to fetch'));
    return tick();
  }).then(function () {
    check(/Failed to fetch/.test(s.last().error), 'poll: a network failure is not shown');
    check(pending().length === 1, 'poll: a failure did not keep the poll running');
    check(s.logins === 0, 'poll: a network failure ended the session');
    stop();
    check(pending().length === 0, 'poll: stop left a timer pending');
  });
}

function httpErrorCase() {
  mockFetch();
  var s = build();
  s.store.load();
  calls[0].resolve({ ok: false, status: 500, redirected: false,
    headers: { get: function () { return 'text/html'; } } });
  return tick().then(function () {
    check(/HTTP 500/.test(s.last().error), 'http: the status is not shown: ' + s.last().error);
    check(s.logins === 0 && !s.last().sessionEnded, 'http: an HTTP 500 page ended the session');
  });
}

function sessionCase() {
  mockFetch();
  timers = [];
  var s = build();
  s.store.start();
  calls[0].resolve(loginPage());
  return tick().then(function () {
    var ended = s.states.filter(function (x) { return x.sessionEnded; });
    check(s.logins === 1, 'session: expected one go-to-login, got ' + s.logins);
    check(ended.length === 1 && ended[0].message === Config.sessionEndedText, 'session: expected one message');
    check(s.last().error === null, 'session: a parse error reached the page');
    check(pending().length === 0, 'session: a timer is still pending after the session ended');
    var n = calls.length;
    s.store.load();
    s.store.setRange('1h');
    s.store.start();
    check(calls.length === n, 'session: a request was sent after the session ended');
    check(s.logins === 1, 'session: a second go-to-login');
  });
}

function hiddenCase() {
  mockFetch();
  timers = [];
  var listeners = [];
  global.document = { hidden: false,
    addEventListener: function (n, fn) { listeners.push(fn); },
    removeEventListener: function (n, fn) { listeners = listeners.filter(function (f) { return f !== fn; }); } };
  var s = build();
  s.store.start();
  calls[0].resolve(json(series(2)));
  return tick().then(function () {
    check(pending().length === 1, 'hidden: no timer after the first read');
    global.document.hidden = true;
    listeners.forEach(function (fn) { fn(); });
    check(pending().length === 0, 'hidden: a hidden page kept its timer');
    global.document.hidden = false;
    listeners.forEach(function (fn) { fn(); });
    check(calls.length === 2, 'hidden: showing the page did not read at once');
    delete global.document;
  });
}

function drawCase() {
  check(Chart.path([], 100, 50) === '', 'chart: an empty series has a path');
  var d = Chart.path([{ t: 0, v: 0 }, { t: 10, v: 10 }], 100, 50);
  check(d === 'M0,50L100,0', 'chart: path is ' + d);
  check(Chart.path([{ t: 5, v: 3 }, { t: 5, v: 3 }], 100, 50).indexOf('NaN') === -1, 'chart: a flat series has NaN');
  check(Chart.path([{ t: 5, v: 3 }], 100, 50).indexOf('NaN') === -1, 'chart: one point has NaN');
  var els = {};
  var root = { querySelector: function (q) { els[q] = els[q] || { setAttribute: function () {} }; return els[q]; } };
  Chart.render(root, { points: [{ t: 1, v: 1 }], rollupMs: 0, truncated: true, range: '24h' });
  check(/only the newest records/.test(els['#note'].textContent),
    'chart: the truncation note does not say the newest records are shown: ' + els['#note'].textContent);
}

function contractCase() {
  var fs = require('fs');
  var contract = JSON.parse(fs.readFileSync(path.join(js, 'contract.json'), 'utf8'));
  Object.keys(Api.reads).forEach(function (route) {
    var c = contract.routes[route];
    check(!!c, 'contract: route ' + route + ' is not in contract.json');
    (Api.reads[route] || []).forEach(function (f) {
      check(c && Object.prototype.hasOwnProperty.call(c.fields, f),
        'contract: ' + route + ' field ' + f + ' is not in contract.json');
    });
  });
  check(Object.keys(Api.reads).length === 1, 'contract: expected one route read');
}

oneInFlightCase().then(function () { return rangeChangeCase(false); })
  .then(function () { return rangeChangeCase(true); }).then(budgetCase).then(pollCase).then(httpErrorCase)
  .then(sessionCase)
  .then(hiddenCase).then(function () { drawCase(); contractCase(); })
  .catch(function (e) { problems.push('the spec stopped on an error: ' + (e && e.message)); })
  .then(function () {
    global.setTimeout = realSetTimeout;
    global.clearTimeout = realClearTimeout;
    global.setInterval = realSetInterval;
    if (problems.length) {
      console.error(problems.join('\n'));
      process.exit(1);
    }
    console.log('chart: 10 case(s) OK');
  });
