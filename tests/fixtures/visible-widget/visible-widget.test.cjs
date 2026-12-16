'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const { setImmediate: tick } = require('node:timers/promises');

let factory;
global.define = (deps, create) => {
  assert.deepEqual(deps, ['baja!', 'bajaux/Widget']);
  factory = create;
};
try {
  require('../../../build-n4-module-kit/templates/visible-widget/VisibleWidget.js');
} finally {
  delete global.define;
}

function setup() {
  const requests = [];
  class Widget {
    setModified(value) { this.dirty = value; }
    isModified() { return !!this.dirty; }
    async validate() {
      const snapshot = this.doRead().trim();
      await this.validationGate;
      return snapshot;
    }
    async save(params) {
      const validValue = await this.validate();
      await this.doSave(validValue, params);
      this.setModified(false);
    }
  }
  class Subscriber {
    attach(event, handler) { this[event] = handler; }
    detach() { this.changed = null; }
    async unsubscribeAll() { this.active = false; }
  }
  class BatchResolve {
    constructor(ords) { this.ords = ords; }
    resolve({ subscriber }) {
      assert.ok(!this.used);
      this.used = true;
      return new Promise((resolve, reject) => {
        requests.push({ ords: this.ords, subscriber, finish(value, error) {
          subscriber.active = true; // even a failed batch may have subscribed some points
          if (error) reject(error);
          else {
            this.value = value;
            resolve({ getTargetObjects: () => this.ords.map(ord => ({ getOutDisplay: () => ord + this.value })) });
          }
        } });
      });
    }
  }
  const VisibleWidget = factory({ Subscriber, BatchResolve }, Widget);
  const widget = new VisibleWidget();
  const live = { text(value) { this.value = value; } };
  const input = {
    on(event, handler) { this[event] = handler; },
    val(value) { if (arguments.length) this.value = value; return this.value; }
  };
  widget.doInitialize({ html() {}, find: sel => sel === 'input' ? input : live });
  const target = { ords: ['a', 'b'], note: 'original', async save(note) { this.saved = note; } };
  return { widget, live, input, target, requests };
}

test('hidden loads do not subscribe; repeated shows share one batch until hidden', async () => {
  const { widget, target, requests, live } = setup();
  await widget.doLoad(target);
  assert.equal(requests.length, 0);
  const shows = [widget.setHostVisible(true), widget.setHostVisible(true)];
  await tick();
  assert.deepEqual(requests.map(r => r.ords), [['a', 'b']]);
  requests[0].finish('first');
  await Promise.all(shows);
  assert.equal(live.value, 'afirst, bfirst');
  await widget.setHostVisible(false);
  assert.equal(requests[0].subscriber.active, false);
  assert.equal(requests[0].subscriber.changed, null);
  assert.equal(live.value, '');
});

test('a failed hide waits for the next reveal to retry cleanup before subscribing', async () => {
  const { widget, target, requests } = setup();
  await widget.doLoad(target);
  const first = widget.setHostVisible(true);
  await tick();
  requests[0].finish('first');
  await first;
  let attempts = 0;
  let failRelease;
  const blocked = new Promise((_, reject) => { failRelease = reject; });
  requests[0].subscriber.unsubscribeAll = async () => {
    if (++attempts === 1) await blocked;
    assert.equal(requests.length, 1);
  };
  const earlier = widget.setHostVisible(true);
  await Promise.resolve(); // The earlier cleanup finished, but its reveal has not resumed.
  const hide = widget.setHostVisible(false);
  const reveal = widget.setHostVisible(true);
  await tick();
  assert.equal(requests.length, 1);
  failRelease(new Error('offline'));
  await Promise.all([earlier, assert.rejects(hide, /offline/), assert.rejects(reveal, /offline/)]);
  assert.equal(requests.length, 1);
  assert.equal(attempts, 1);
  await Promise.all([widget.setHostVisible(true), tick().then(() => requests[1].finish('next'))]);
  assert.equal(attempts, 2);
});

test('updates preserve the draft; only a successful dirty save allows a new target', async () => {
  const { widget, target, input, requests, live } = setup();
  await widget.setHostVisible(true);
  const render = widget.doChanged.bind(widget);
  let renders = 0;
  widget.doChanged = () => { renders++; render(); };
  const loading = widget.doLoad(target);
  await tick();
  requests[0].finish('live');
  await loading;
  await widget.saveNote();
  assert.equal(target.saved, undefined);
  input.val('draft');
  input.input();
  requests[0].value = 'updated';
  requests[0].subscriber.changed();
  assert.equal(live.value, 'aupdated, bupdated');
  assert.equal(renders, 2);
  assert.equal(widget.doRead(), 'draft');
  const fail = { ...target, async save() { throw new Error('not saved'); } };
  await widget.doLoad(fail);
  assert.equal(requests.length, 1);
  await assert.rejects(widget.doLoad({ ords: ['c'] }), /unsaved/i);
  await assert.rejects(widget.saveNote(), /not saved/);
  assert.equal(widget.doRead(), 'draft');
  assert.equal(widget.isModified(), true);
  await widget.doLoad(target);
  input.val('  newer  ');
  input.input();
  await widget.save();
  assert.equal(target.saved, 'newer');
  assert.equal(widget.isModified(), false);
  const switching = widget.doLoad({ ords: ['c'], note: 'new' });
  await tick();
  assert.equal(requests[0].subscriber.active, false);
  assert.equal(requests[0].subscriber.changed, null);
  assert.equal(live.value, '');
  assert.deepEqual(requests[1].ords, ['c']);
  requests[1].finish('fresh');
  await switching;
  assert.equal(live.value, 'cfresh');
  assert.equal(widget.doRead(), 'new');
});

for (const phase of ['validation', 'callback']) {
  test(`saveNote preserves an edit during ${phase} after public save resets dirty`, async () => {
    const { widget, target, input } = setup();
    let release;
    const gate = new Promise(resolve => { release = resolve; });
    if (phase === 'validation') widget.validationGate = gate;
    else target.save = note => gate.then(() => { target.saved = note; });
    await widget.doLoad(target);
    input.val('  draft  ');
    input.input();
    const saving = widget.saveNote();
    await tick();
    input.val('newer');
    input.input();
    release();
    await saving;
    assert.equal(target.saved, 'draft');
    assert.equal(widget.doRead(), 'newer');
    assert.equal(widget.isModified(), true);
    await widget.saveNote();
    assert.equal(target.saved, 'newer');
    assert.equal(widget.isModified(), false);
  });
}

for (const error of [null, new Error('partial')]) {
  test(`late ${error ? 'failure' : 'success'} cannot replace or release a newer subscription`, async () => {
    const { widget, target, requests, live } = setup();
    await widget.doLoad(target);
    const old = widget.setHostVisible(true);
    await tick();
    await widget.setHostVisible(false);
    const current = widget.setHostVisible(true);
    await tick();
    requests[1].finish('current');
    await current;
    requests[0].finish('old', error);
    await old;
    assert.equal(live.value, 'acurrent, bcurrent');
    assert.equal(requests[0].subscriber.active, false);
    assert.equal(requests[1].subscriber.active, true);
    await widget.doDestroy();
    assert.equal(requests[1].subscriber.active, false);
    assert.equal(requests[1].subscriber.changed, null);
  });
}

test('a failed late release does not strand another subscriber during destroy', async () => {
  const { widget, target, requests } = setup();
  await widget.doLoad(target);
  const old = widget.setHostVisible(true);
  await tick();
  await widget.setHostVisible(false);
  const current = widget.setHostVisible(true);
  await tick();
  requests[1].finish('current');
  await current;

  let rejectRelease;
  const retired = requests[0].subscriber;
  const original = retired.unsubscribeAll.bind(retired);
  retired.unsubscribeAll = () => new Promise((_, reject) => { rejectRelease = reject; });
  requests[0].finish('late');
  await tick();
  const destroying = widget.doDestroy();
  const errors = [old, destroying].map(promise => assert.rejects(promise, /offline/));
  rejectRelease(new Error('offline'));
  await Promise.all(errors);
  assert.equal(requests[1].subscriber.active, false);
  assert.equal(requests[1].subscriber.changed, null);
  assert.equal(retired.active, true);
  retired.unsubscribeAll = original;
  await widget.doDestroy();
  assert.equal(retired.active, false);
  assert.equal(requests.length, 2);
});

test('partial failure releases points; destroy also releases a late retry', async () => {
  const { widget, target, requests, live } = setup();
  await widget.doLoad(target);
  const first = widget.setHostVisible(true);
  await tick();
  requests[0].finish(null, new Error('failed'));
  await assert.rejects(first, /failed/);
  assert.equal(requests[0].subscriber.active, false);
  const retry = widget.setHostVisible(true);
  await tick();
  await widget.doDestroy();
  requests[1].finish('late');
  await retry;
  await widget.setHostVisible(true);
  assert.equal(requests.length, 2);
  assert.equal(requests[1].subscriber.active, false);
  assert.equal(live.value, '');
});

test('two failed releases share the first error and both retry on teardown', async () => {
  const { widget, target, requests } = setup();
  await widget.doLoad(target);
  const late = widget.setHostVisible(true);
  await tick();
  await widget.setHostVisible(false);
  const current = widget.setHostVisible(true);
  await tick();
  requests[1].finish('live');
  await current;

  const [old, live] = requests.map(r => r.subscriber);
  const first = new Error('late release');
  const second = new Error('live release');
  const calls = [];
  let rejectOld;
  old.unsubscribeAll = () => {
    calls.push('old');
    return new Promise((_, reject) => { rejectOld = reject; });
  };
  live.unsubscribeAll = async () => { calls.push('live'); throw second; };
  requests[0].finish('late');
  await tick();
  const destroying = widget.doDestroy();
  const failures = [late, destroying].map(p => assert.rejects(p, error => error === first));
  rejectOld(first);
  await Promise.all(failures);
  assert.deepEqual(calls, ['old', 'live']);
  assert.equal(old.active, true);
  assert.equal(live.active, true);

  old.unsubscribeAll = async () => { calls.push('old'); old.active = false; };
  live.unsubscribeAll = async () => { calls.push('live'); live.active = false; };
  await widget.doDestroy();
  await widget.doDestroy();
  assert.deepEqual(calls, ['old', 'live', 'old', 'live']);
  assert.equal(old.active, false);
  assert.equal(live.active, false);
});
