/*
 * rpcShape.test.js — the pure half of the RPC caller: how a long list is cut into calls, how replies merge, what a write
 * may carry. No station, no browser: node --test <Module>-rt/srcTest/rc/*.test.js
 */
'use strict';
var test = require('node:test');
var assert = require('node:assert');
var path = require('path');
var shape = require(path.join(__dirname, '..', '..', 'src', 'rc', 'js', 'rpcShape.js'));

function names(n) {
  var out = [];
  for (var i = 0; i < n; i++) { out.push('p' + i); }
  return out;
}

test('the call size is the bound the Java endpoint enforces', function () {
  assert.strictEqual(shape.MAX_PATHS, 50);
});

test('a long list is cut into calls of at most MAX_PATHS, in order, none lost', function () {
  var cut = shape.chunks(names(120));
  assert.deepStrictEqual(cut.map(function (c) { return c.length; }), [50, 50, 20]);
  assert.deepStrictEqual([].concat.apply([], cut), names(120));
  assert.deepStrictEqual(shape.chunks(names(50)).length, 1);
  assert.deepStrictEqual(shape.chunks(names(51)).length, 2);
  assert.deepStrictEqual(shape.chunks([]), []);
});

test('chunks refuses a list that is not an array and a size that is not a positive count', function () {
  assert.throws(function () { shape.chunks('a/b'); }, /array/);
  assert.throws(function () { shape.chunks(['a'], 0); }, /size/);
  assert.throws(function () { shape.chunks(['a'], shape.MAX_PATHS + 1); }, /size/);
});

test('replies merge into one row per path; a later reply does not lose an earlier row', function () {
  var rows = shape.mergeReads([
    { ok: true, count: 1, points: { a: { ok: true, value: 1 } } },
    { ok: true, count: 2, points: { b: { ok: true, value: 2 }, c: { ok: false, error: 'not-found' } } }
  ]);
  assert.deepStrictEqual(Object.keys(rows), ['a', 'b', 'c']);
  assert.strictEqual(rows.c.error, 'not-found');
});

test('a reply that is not the endpoint\'s shape is an error, not an empty result', function () {
  assert.throws(function () { shape.mergeReads([null]); }, /unexpected reply/);
  assert.throws(function () { shape.mergeReads([{ ok: true }]); }, /unexpected reply/);
  assert.throws(function () { shape.mergeReads([{ points: 'x' }]); }, /unexpected reply/);
});

test('a write body carries a path, a slot and one finite number, and nothing else', function () {
  assert.deepStrictEqual(shape.writeBody('Plant/Fan1', 'setpoint', 21.5), { path: 'Plant/Fan1', slot: 'setpoint', value: 21.5 });
  [['', 's', 1], ['a', '', 1], ['a', 's', '1'], ['a', 's', NaN], ['a', 's', Infinity], ['a', 's', null], [5, 's', 1]].forEach(function (args) {
    assert.throws(function () { shape.writeBody(args[0], args[1], args[2]); }, /write/);
  });
});

test('an error of any kind reads as one short line', function () {
  assert.strictEqual(shape.describeError(new Error('boom')), 'boom');
  assert.strictEqual(shape.describeError('plain'), 'plain');
  assert.strictEqual(shape.describeError({ message: 'obj' }), 'obj');
  assert.strictEqual(shape.describeError(undefined), 'the call failed');
  assert.strictEqual(shape.describeError(new Error('a\nb')), 'a b');
});
