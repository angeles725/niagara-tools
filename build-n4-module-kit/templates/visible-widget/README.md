# Watch visible points and edit a local note

Copy `VisibleWidget.js` into your ux module's `src/rc/js/` and import it by AMD ID.
This is a standalone example, not a scaffold option. After `await widget.initialize(dom)`,
load the model before exposing the input:

```js
const model = {
  ords: ['station:|slot:/Plant/Temp', 'station:|slot:/Plant/Flow'],
  note: '',
  async save(text) { this.note = text; } // memory only; no station writes
};
await widget.load(model);
await widget.setHostVisible(true);
```

- **Host:** start hidden. Call `setHostVisible(false)` on hide and `true` on every reveal;
  `setEnabled` is not visibility. Await `widget.destroy()` on removal. Handle promise errors.
- **Points:** supply a nonempty, immutable ordered list of ORD strings for points with
  `getOutDisplay()`. One batch owns one subscriber. Hiding releases it; late results release
  their own subscriptions again. A failed batch rejects while current; show again to retry.
  If one release fails, cleanup still attempts every other retired subscriber before reporting
  the first error to everyone waiting on that cleanup. A later cleanup retries failed releases
  before a new batch starts. A visibility change, teardown or late batch result can trigger it.
- **Notes:** the ordered ORDs identify the target. Refreshing it preserves dirty text;
  changing it while dirty rejects. Serialize saves and navigation: await `widget.saveNote()`
  and check `widget.isModified()` before switching or leaving. The callback receives the
  validated snapshot. Unlike calling `save()` directly, the wrapper restores dirty state for
  edits during validation or saving. Rejection leaves the note dirty. The host owns persistence.

From the repo root: `node --test tests/fixtures/visible-widget/visible-widget.test.cjs`.
The doubles model the public save sequence and lifecycle hooks, not a browser or live station.
