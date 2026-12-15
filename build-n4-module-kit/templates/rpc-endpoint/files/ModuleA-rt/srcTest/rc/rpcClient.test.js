/*
 * rpcClient.test.js — the AMD caller against a fake baja: many points are one call per MAX_PATHS, a bad write never
 * leaves the page, and a refusal from the station rejects the promise. node --test <Module>-rt/srcTest/rc/*.test.js
 */
'use strict';
var test = require('node:test');
var assert = require('node:assert');
var path = require('path');
var js = path.join(__dirname, '..', '..', 'src', 'rc', 'js');
var shape = require(path.join(js, 'rpcShape.js'));

// load the AMD module the way RequireJS would: define(deps, factory) is captured and the factory is called with fakes
function load(baja) {
  var captured;
  global.define = function (deps, factory) { captured = { deps: deps, factory: factory }; };
  global.define.amd = true;
  try { require(path.join(js, 'rpcClient.js')); } finally { delete global.define; delete require.cache[path.join(js, 'rpcClient.js')]; }
  assert.deepStrictEqual(captured.deps, ['baja!', 'nmodule/ModuleA/rc/js/rpcShape']);
  return captured.factory(baja, shape);
}

function fakeBaja(answer) {
  var calls = [];
  return { calls: calls, rpc: function (ord, method, arg) { calls.push({ ord: ord, method: method, arg: arg }); return answer(arg, method); } };
}

function names(n) { var out = []; for (var i = 0; i < n; i++) { out.push('p' + i); } return out; }

test('120 points are 3 calls, not 120, and the rows come back as one object', async function () {
  var baja = fakeBaja(function (arg) {
    var points = {};
    arg.forEach(function (p) { points[p] = { ok: true, value: 1 }; });
    var reply = { ok: true, count: arg.length, points: points };
    return Promise.resolve(reply);
  });
  var rows = await load(baja).readPoints('station:|slot:/Services/ModuleAEndpoint', names(120));
  assert.strictEqual(baja.calls.length, 3);
  assert.ok(baja.calls.every(function (c) { return c.method === 'readPoints' && c.ord === 'station:|slot:/Services/ModuleAEndpoint'; }));
  assert.deepStrictEqual(baja.calls.map(function (c) { return c.arg.length; }), [50, 50, 20]);
  assert.strictEqual(Object.keys(rows).length, 120);
});

test('a read of nothing makes no call', async function () {
  var baja = fakeBaja(function () { return Promise.reject(new Error('must not be called')); });
  assert.deepStrictEqual(await load(baja).readPoints('o', []), {});
  assert.strictEqual(baja.calls.length, 0);
});

test('a write sends one body; a bad one is refused before any call', async function () {
  var written = { ok: true, value: 3 };
  var baja = fakeBaja(function () { return Promise.resolve(written); });
  var client = load(baja);
  var reply = await client.writePoint('o', 'a/b', 'setpoint', 3);
  assert.deepStrictEqual(baja.calls, [{ ord: 'o', method: 'writePoint', arg: { path: 'a/b', slot: 'setpoint', value: 3 } }]);
  assert.strictEqual(reply.ok, true);
  await assert.rejects(client.writePoint('o', 'a/b', 'setpoint', NaN), /write/);
  assert.strictEqual(baja.calls.length, 1);
});

test('a refusal from the station rejects with its message', async function () {
  var baja = fakeBaja(function () { return Promise.reject(new Error('forbidden')); });
  await assert.rejects(load(baja).writePoint('o', 'a', 's', 1), /forbidden/);
  await assert.rejects(load(baja).readPoints('o', ['a']), /forbidden/);
});
