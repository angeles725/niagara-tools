/*
 * ModuleAWatch.test.js — the widget against a fake BajaScript: the point list is one server call, the points are one batch
 * resolve (not one per point), one Subscriber holds them, and destroying the widget unsubscribes before it detaches.
 * node --test <Module>-ux/srcTest/rc/spec/*.test.js
 */
'use strict';
var test = require('node:test');
var assert = require('node:assert');
var path = require('path');
var js = path.join(__dirname, '..', '..', '..', 'src', 'rc', 'js');
var shape = require(path.join(js, 'watchShape.js'));

function names(n) { var out = []; for (var i = 0; i < n; i++) { out.push('station:|slot:/Plant/p' + i); } return out; }

// the fakes: a Widget base, a Subscriber and a BatchResolve that record what the widget asks of them
function world(reply) {
  var log = [];
  function Subscriber() {
    this.handlers = {};
    log.push('new Subscriber');
  }
  Subscriber.prototype.attach = function (event, fn) { this.handlers[event] = fn; log.push('attach ' + event); };
  Subscriber.prototype.unsubscribeAll = function () { log.push('unsubscribeAll'); return Promise.resolve(); };
  Subscriber.prototype.detach = function () { log.push('detach'); };
  function BatchResolve(list) { this.ords = list; log.push('BatchResolve ' + list.length); }
  BatchResolve.prototype.resolve = function (params) {
    log.push('resolve subscriber=' + (params.subscriber instanceof Subscriber));
    this.params = params;
    var self = this;
    if (world.gate) { return world.gate.then(function () { return self; }); }
    return world.fail ? Promise.reject(new Error(world.fail)) : Promise.resolve(self);
  };
  BatchResolve.prototype.getTargetObjects = function () {
    return this.ords.map(function (o) { return { getOutDisplay: function () { return '1.0'; }, toString: function () { return o; } }; });
  };
  var baja = { Subscriber: Subscriber, BatchResolve: BatchResolve };
  var rpcs = [];
  var panel = { rpc: function (name) { rpcs.push(name); return Promise.resolve(reply); } };
  function Widget() {}
  var captured;
  global.define = function (deps, factory) { captured = { deps: deps, factory: factory }; };
  global.define.amd = true;
  try { require(path.join(js, 'ModuleAWatch.js')); } finally { delete global.define; delete require.cache[path.join(js, 'ModuleAWatch.js')]; }
  assert.deepStrictEqual(captured.deps,
    ['baja!', 'bajaux/Widget', 'underscore', 'nmodule/ModuleA/rc/js/watchShape']);
  var Cls = captured.factory(baja, Widget, { escape: function (s) { return String(s).replace(/</g, '&lt;'); } }, shape);
  var html = { rows: '', message: '', all: '' };
  var dom = { html: function (s) { html.all = s; }, find: function (sel) {
    return { html: function (s) { html.rows = s; }, text: function (s) { html.message = s; } };
  } };
  var widget = new Cls();
  return { log: log, rpcs: rpcs, panel: panel, html: html, dom: dom, widget: widget, baja: baja };
}
world.fail = null;
world.gate = null;

test('the widget makes one server call and one batch resolve for all the points, held by one Subscriber', async function () {
  var w = world({ ok: true, count: 3, rejected: 0, ords: names(3) });
  w.widget.doInitialize(w.dom);
  await w.widget.doLoad(w.panel);
  assert.deepStrictEqual(w.rpcs, ['pointList']);
  assert.strictEqual(w.log.filter(function (l) { return l.indexOf('BatchResolve') === 0; }).length, 1);
  assert.ok(w.log.indexOf('BatchResolve 3') >= 0);
  assert.ok(w.log.indexOf('resolve subscriber=true') >= 0);
  assert.strictEqual(w.log.filter(function (l) { return l === 'new Subscriber'; }).length, 1);
  assert.ok(w.html.rows.indexOf('<li>p0: 1.0</li>') === 0, w.html.rows);
});

test('destroying the widget unsubscribes every component first and detaches the handlers after', async function () {
  var w = world({ ok: true, ords: names(2) });
  w.widget.doInitialize(w.dom);
  await w.widget.doLoad(w.panel);
  await w.widget.doDestroy();
  var tail = w.log.slice(w.log.indexOf('unsubscribeAll'));
  assert.deepStrictEqual(tail, ['unsubscribeAll', 'detach']);
  assert.strictEqual(w.log.filter(function (l) { return l === 'unsubscribeAll'; }).length, 1);
});

test('a widget destroyed before the server answers never resolves or subscribes anything', async function () {
  var w = world({ ok: true, ords: names(2) });
  w.widget.doInitialize(w.dom);
  var loading = w.widget.doLoad(w.panel);
  await w.widget.doDestroy();
  await loading;
  assert.strictEqual(w.log.filter(function (l) { return l.indexOf('BatchResolve') === 0; }).length, 0);
});

test('a changed event on a held component redraws the rows', async function () {
  var w = world({ ok: true, ords: names(1) });
  w.widget.doInitialize(w.dom);
  await w.widget.doLoad(w.panel);
  w.html.rows = '';
  w.widget.$sub.handlers.changed.call({}, {});
  assert.ok(w.html.rows.indexOf('<li>p0: 1.0</li>') === 0, w.html.rows);
});

test('a reply of the wrong shape shows one message and resolves nothing', async function () {
  var w = world({ ok: false });
  w.widget.doInitialize(w.dom);
  await w.widget.doLoad(w.panel);
  assert.match(w.html.message, /unexpected reply/);
  assert.strictEqual(w.log.filter(function (l) { return l.indexOf('BatchResolve') === 0; }).length, 0);
});

test('an empty list shows a message and makes no batch', async function () {
  var w = world({ ok: true, ords: [] });
  w.widget.doInitialize(w.dom);
  await w.widget.doLoad(w.panel);
  assert.ok(w.html.message.length > 0);
  assert.strictEqual(w.log.filter(function (l) { return l.indexOf('BatchResolve') === 0; }).length, 0);
});

test('one ORD that does not resolve fails the whole batch: the widget says so and keeps the Subscriber for destroy', async function () {
  world.fail = 'no such component';
  try {
    var w = world({ ok: true, ords: names(2) });
    w.widget.doInitialize(w.dom);
    await w.widget.doLoad(w.panel);
    assert.match(w.html.message, /no such component/);
    await w.widget.doDestroy();
    assert.ok(w.log.indexOf('unsubscribeAll') >= 0);
  } finally { world.fail = null; }
});

test('a widget destroyed while the batch resolves releases what the batch subscribed, and draws nothing', async function () {
  var release;
  world.gate = new Promise(function (resolve) { release = resolve; });
  try {
    var w = world({ ok: true, ords: names(2) });
    w.widget.doInitialize(w.dom);
    var loading = w.widget.doLoad(w.panel);
    await new Promise(function (resolve) { setImmediate(resolve); });   // the call was answered; the batch is waiting
    await w.widget.doDestroy();
    release();
    await loading;
    assert.strictEqual(w.log.filter(function (l) { return l === 'unsubscribeAll'; }).length, 2);
    assert.strictEqual(w.html.rows, '');
  } finally { world.gate = null; }
});
