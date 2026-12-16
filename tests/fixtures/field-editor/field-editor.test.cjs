'use strict';

const assert = require('node:assert/strict');
const { getEventListeners } = require('node:events');
const { readFileSync } = require('node:fs');
const { join } = require('node:path');
const { test } = require('node:test');
const { runInNewContext } = require('node:vm');

// Only the lifecycle calls and dirty flag used by this example, not a Niagara runtime.
class Widget {
  async initialize(dom) { return this.doInitialize(dom); }
  async load(value) { return this.doLoad(value); }
  async read() { return this.doRead(); }
  async destroy() { return this.doDestroy(); }
  setModified(flag) { this.dirty = flag; }
  isModified() { return this.dirty; }
}

function loadModule() {
  const file = join(__dirname, '../../../build-n4-module-kit/templates/field-editor/FieldEditor.js');
  let Editor;
  runInNewContext(readFileSync(file, 'utf8'), {
    define(deps, factory) {
      assert.deepEqual(Array.from(deps), ['bajaux/Widget']);
      Editor = factory(Widget);
    }
  }, { filename: file });
  return Editor;
}

async function mount(Editor) {
  const input = new EventTarget();
  const root = {
    ownerDocument: { createElement(tag) { assert.equal(tag, 'input'); return input; } },
    appendChild(child) { this.child = child; }
  };
  input.remove = () => { root.child = null; };
  const editor = new Editor();
  await editor.initialize([root]);
  assert.equal(root.child, input);
  function type(value) {
    input.value = value;
    input.dispatchEvent(new Event('input'));
  }
  return { editor, input, root, type };
}

test('read returns the exact local draft without committing; reload replaces it', async () => {
  const { editor, input, type } = await mount(loadModule());
  assert.equal(input.disabled, true);
  await editor.load('Pump');
  assert.equal(input.disabled, false);
  assert.equal(input.value, 'Pump');
  assert.equal(editor.isModified(), false);
  type(' <Fan> ');
  assert.equal(editor.isModified(), true);
  assert.equal(await editor.read(), ' <Fan> ');
  assert.equal(editor.isModified(), true);
  type('Pump');
  assert.equal(editor.isModified(), false);
  type('discard me');
  await editor.load('Meter');
  assert.equal(await editor.read(), 'Meter');
  assert.equal(editor.isModified(), false);
  await editor.destroy();
});

test('blank edits fail read; invalid loads leave the draft and baseline intact', async () => {
  const { editor, input, type } = await mount(loadModule());
  await editor.load('Room');
  type('  ');
  await assert.rejects(editor.read(), /Expected a nonblank single-line string/);
  for (const value of [null, 12, ['Room'], '', 'one\ntwo', 'one\rtwo']) {
    await assert.rejects(editor.load(value), /Expected a nonblank single-line string/);
    assert.equal(input.value, '  ');
    assert.equal(editor.isModified(), true);
  }
  type('Room');
  assert.equal(editor.isModified(), false);
  assert.equal(await editor.read(), 'Room');
  await editor.destroy();
});

test('each instance owns just its input and releases its listener on destroy', async () => {
  const Editor = loadModule();
  const a = await mount(Editor);
  const b = await mount(Editor);
  await a.editor.load('A');
  await b.editor.load('B');
  b.type('B2');
  assert.equal(await a.editor.read(), 'A');
  assert.equal(a.editor.isModified(), false);
  await a.editor.destroy();
  assert.equal(a.root.child, null);
  assert.equal(getEventListeners(a.input, 'input').length, 0);
  assert.equal(await b.editor.read(), 'B2');
  assert.equal(b.editor.isModified(), true);
  await b.editor.destroy();
});
