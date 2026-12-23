# Edit one label locally with bajaux

Use [FieldEditor.js](FieldEditor.js) to let a user edit one primitive JavaScript string.
The host supplies the value and reads a draft. This widget does not register a Niagara
field editor, bind to a slot, or write to a station.

## Host example

Copy the file to `ModuleA-ux/src/rc/js/FieldEditor.js`. Import
`nmodule/ModuleA/rc/js/FieldEditor` as `FieldEditor` in the host's AMD factory.
Give each target its own instance and empty container. Use the public lifecycle,
not the `do…` hooks. In an async host function:

```js
const editor = new FieldEditor();
await editor.initialize(container); // host's jQuery container
try {
  await editor.load('Pump');
} catch (error) {
  await editor.destroy();
  throw error;
}
return {
  changed: () => editor.isModified(),
  preview: () => editor.read(),
  close: () => editor.destroy()
};
```

- On Preview, await `preview()`. Show validation errors and leave the editor open for correction.
  Both load and read require a nonblank string without CR or LF. Spaces around text are preserved.
- Typing marks a draft dirty only when it differs from the loaded label. Reading does **not**
  commit it or clear the flag. Another successful load discards the draft and sets a new baseline.
- The input follows the widget's state: `setReadonly(true)` makes it read-only (the text can still be selected) and
  `setEnabled(false)` disables it, whether the call comes before or after a load. Call these, not the `do…` hooks.
- On close, await `close()` to remove the listener and input. Do not reuse the destroyed instance.

## Check the example

From the repository root: `node --test tests/fixtures/field-editor/field-editor.test.cjs`.
Read-only and disabled are checked by the `P7` case of `tests/template-defects.bats`.
The AMD, Widget and DOM doubles check local behavior, not browser rendering or station integration.

Reference scope: Niagara 4.15.6.20, under `devguide-clean/jsdoc/`:
`webEditors-ux/fe_fe.js.txt:2567–2570,2649–2650,2722` documents the module ID/constructor
route; see also `bajaux-ux/Widget.js.txt:3153–3165,3429–3435` for the widget contract.
The example constructs the widget directly. Verify the host lifecycle on your target version.
