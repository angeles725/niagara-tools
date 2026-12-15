// poll-behavior.js <store.js> — drives the MinimalDash store with a fake clock, fake document and a hand-settled
// api, and prints one "name: ok|FAIL detail" line per property. Exit 1 on any FAIL.
var path = require('path');
var Store = require(path.resolve(process.argv[2]));
var fails = 0;
function check(name, cond, detail) { console.log(name + ': ' + (cond ? 'ok' : 'FAIL ' + (detail || ''))); if (!cond) { fails++; } }

var timers = [], now = 0, intervals = 0, listeners = {};
global.setTimeout = function (fn, ms) { var t = { fn: fn, at: now + ms, live: true }; timers.push(t); return t; };
global.clearTimeout = function (t) { if (t) { t.live = false; } };
global.setInterval = function () { intervals++; return {}; };
global.document = {
  hidden: false,
  addEventListener: function (n, f) { listeners[n] = f; },
  removeEventListener: function (n) { delete listeners[n]; }
};
function live() { return timers.filter(function (t) { return t.live; }); }
function advance(ms) {
  now += ms;
  timers.filter(function (t) { return t.live && t.at <= now; }).forEach(function (t) { t.live = false; t.fn(); });
}
function flush() { return new Promise(function (r) { setImmediate(r); }); }

var calls = [], settle = [];
var api = { status: function () { return new Promise(function (res, rej) { calls.push(1); settle.push({ res: res, rej: rej }); }); } };
var cfg = { pollMs: 5000, reloadAfterMs: 1e12 };

(async function () {
  var stop = Store.create(api, cfg).start();
  check('first read at start', calls.length === 1, calls.length);
  check('no timer while a read is in flight', live().length === 0, live().length);
  advance(60000);
  check('a slow read is never overlapped', calls.length === 1, calls.length);
  settle[0].res({ ok: 1 }); await flush();
  check('next read is scheduled after the read settles', live().length === 1 && live()[0].at === now + 5000);
  advance(5000);
  check('second read after pollMs', calls.length === 2, calls.length);
  settle[1].rej(new Error('boom')); await flush();
  check('a failed read schedules the next one', live().length === 1);
  document.hidden = true; listeners.visibilitychange();
  check('hidden page: timer cleared', live().length === 0);
  advance(60000);
  check('hidden page: no read', calls.length === 2, calls.length);
  document.hidden = false; listeners.visibilitychange();
  check('visible again: immediate read', calls.length === 3, calls.length);
  document.hidden = true; listeners.visibilitychange();
  settle[2].res({ ok: 1 }); await flush();
  check('read settling while hidden schedules nothing', live().length === 0);
  stop();
  check('stop removes the listener', !listeners.visibilitychange);
  check('setInterval is never used', intervals === 0, intervals);
  process.exit(fails ? 1 : 0);
}());
