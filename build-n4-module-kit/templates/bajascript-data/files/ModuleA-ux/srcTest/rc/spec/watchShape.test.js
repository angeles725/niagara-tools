/*
 * watchShape.test.js — the pure half of the watch widget: what the page accepts from the server's point list, how a row
 * reads, how rows become HTML. No station, no browser: node --test <Module>-ux/srcTest/rc/spec/*.test.js
 */
'use strict';
var test = require('node:test');
var assert = require('node:assert');
var path = require('path');
var shape = require(path.join(__dirname, '..', '..', '..', 'src', 'rc', 'js', 'watchShape.js'));

function ords(n) {
  var out = [];
  for (var i = 0; i < n; i++) { out.push('station:|slot:/p' + i); }
  return out;
}

test('the caps are the bounds the Java side enforces', function () {
  assert.strictEqual(shape.MAX_ORDS, 50);
  assert.strictEqual(shape.MAX_ORD_LENGTH, 300);
});

test('an ORD is refused one character over its length cap and kept at the cap', function () {
  var base = 'station:|slot:/';
  var atCap = base + new Array(shape.MAX_ORD_LENGTH - base.length + 1).join('a');
  assert.strictEqual(atCap.length, shape.MAX_ORD_LENGTH);
  assert.deepStrictEqual(shape.pickOrds({ ok: true, ords: [atCap] }), [atCap]);
  assert.throws(function () { shape.pickOrds({ ok: true, ords: [atCap + 'a'] }); }, /unexpected reply/);
});

test('a good reply gives its ORDs in order', function () {
  assert.deepStrictEqual(shape.pickOrds({ ok: true, count: 2, rejected: 0, ords: ords(2) }), ords(2));
  assert.deepStrictEqual(shape.pickOrds({ ok: true, ords: [] }), []);
});

test('a reply of any other shape is an error, never an empty watch', function () {
  [null, undefined, 'x', {}, { ok: false, ords: [] }, { ok: true }, { ok: true, ords: 'a' }, { ok: true, ords: [5] }].forEach(function (bad) {
    assert.throws(function () { shape.pickOrds(bad); }, /unexpected reply/);
  });
});

test('an ORD that is not a slot ORD of the station is refused here too, whatever the server sent', function () {
  ['slot:/a', 'station:|slot:/a|bql:select 1', 'http://x', 'station:|file:^a'].forEach(function (bad) {
    assert.throws(function () { shape.pickOrds({ ok: true, ords: [bad] }); }, /unexpected reply/);
  });
});

test('a list over the cap is cut at the cap', function () {
  assert.strictEqual(shape.pickOrds({ ok: true, ords: ords(shape.MAX_ORDS + 5) }).length, shape.MAX_ORDS);
});

test('a row reads as label and value, and the label is the last name of the ORD', function () {
  assert.strictEqual(shape.labelOf('station:|slot:/Plant/Fan1'), 'Fan1');
  assert.strictEqual(shape.labelOf('station:|slot:/Plant/Fan$201'), 'Fan 1');
  assert.strictEqual(shape.rowText('Fan1', '21.5 °C'), 'Fan1: 21.5 °C');
});

test('rows become list items with every piece escaped by the function it is given', function () {
  var esc = function (s) { return String(s).replace(/</g, '&lt;'); };
  assert.strictEqual(shape.rowsHtml(['a: 1', '<b>: 2'], esc), '<li>a: 1</li><li>&lt;b>: 2</li>');
  assert.strictEqual(shape.rowsHtml([], esc), '');
});

test('an error of any kind reads as one short line', function () {
  assert.strictEqual(shape.describeError(new Error('boom')), 'boom');
  assert.strictEqual(shape.describeError({ message: 'a\nb' }), 'a b');
  assert.strictEqual(shape.describeError(undefined), 'the call failed');
});
