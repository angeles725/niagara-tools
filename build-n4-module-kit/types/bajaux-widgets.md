# Browser widgets with bajaux

Use this path for a browser view or field editor hosted by Niagara. For a Java Workbench editor, use
[Workbench widgets](wb-widgets.md). For a standalone browser app, start with [dashboard delivery](dashboard.md).

## Follow one edit from load to save

Suppose an editor shows a live reading beside an editable limit. A new reading must not erase a limit
that the operator has typed but not saved. Keep the latest station value separate from the draft.

| Hook | Responsibility in this editor |
|---|---|
| `doInitialize` | Build the controls once. Register callbacks and retain handles for cleanup. |
| `doLoad` | Bind the current target. On refresh, update the reading but protect a dirty limit. |
| `doChanged` | Respond to a **widget property** change, not a subscribed component's slot event. |
| `doRead` | Return the draft in the form the validators expect. Do not write to the station here. |
| `doSave` | Return the promise for the writes of the validated value. Report a rejection to the caller. |
| `doDestroy` | Release resources the widget owns. Ignore late results from previous loads. |

Call the public lifecycle methods; implement the hooks. Mark user edits with `setModified(true)`.
Check `isModified()` before refreshing editable fields. If the target changes, explicitly save, discard
or cancel navigation. Never carry a dirty draft across targets.

`save()` runs validation, which reads the draft and passes it through the Validator collection. The widget
clears the modified flag on success. A failed write must not look like success: do not catch a rejection
just to log it and return normally. When several writes share a promise, some may succeed before another
fails. Reconcile with the station before retrying; a promise group is not a transaction.

**Trace:** `[CERT-doc]` 4.15.6.20, `bajaux/ModifiedWidget.js:69-160` and `Widget.js.txt:3065-3097,3358-3485`.
Example paths here are relative to `devguide-examples/examples/`; JS reference filenames are relative to
`devguide-clean/jsdoc/bajaux-ux/` in the same release.

## Resolve together, subscribe by owner

For a table, collect the visible rows' ORDs first. Use `baja.BatchResolve` for the group rather than waiting
for each row before starting the next. Keep an identity for each row and a generation for the load. Discard
answers from an older generation after navigation or a filter change. Surface failed resolutions, not zeros.
Automatic batching can combine concurrent requests; it cannot make a serial dependency disappear.

| Owner | What to release |
|---|---|
| Widget root | The framework cleans up jQuery handlers on the root. Do not assume this for external targets. |
| Module code | Remove external listeners, timers and child bindings you created in `doDestroy`. |
| `subscriberMixIn` | Use `getSubscriber()` for its component events. Let normal widget teardown run. |
| Separate subscriber | End its subscriptions and detach its event handlers. Detaching alone is not enough. |

The mixin detaches handlers before calling the wrapped destroy method. It starts `unsubscribeAll()` on the
success path afterwards. Do not assume this step ran if destruction rejected, or that every unsubscribe
finished when `destroy()` resolved. Keep cleanup independent of a successful redraw or save.

**Kit policy:** subscribe only while the value is needed. An enabled widget with a mounted component is
not necessarily on screen. Tie subscription lifetime to the host's visibility events. The mixin can suspend
and restore subscriptions with `setEnabled`, but changing enabled state also affects interaction. Do not
use that switch as a substitute for access checks or as a way to make a live reading read-only.

**Trace:** `[CERT-doc]` `bajaScript/batchResolve.js:23-41`, `bajaScript/batching.js:2-3,52-81` and
`mixin_subscriberMixIn.js.txt:2148,2189-2246,2267-2275`.

## Compose editors and commands

- **Properties** configure widget behavior. Handle changes in `doChanged`. Use the subscriber's `changed`
  handler for live station data instead. Keep validation of a draft independent of both callbacks.
- **Spandrel** can compose field editors. Select an editor for the value type and let each editor own its
  read and validation path. Wait for children to initialize before using them and await saves before leaving.
- **Batch saves** require cooperation. Use `batchSaveMixin.saveWidgets` for participating editors. A widget
  accepting a batch must signal `COMMIT_READY` through the supplied progress callback once it has queued its
  work. Waiting for completion before signaling can leave the caller waiting to commit. Do not pass a batch
  blindly to an ordinary editor.
- **Commands** centralize availability and invocation. As a kit policy, hide data the user cannot read;
  disable edits when the user can read but not write. The station must still authorize every operation.
- **Confirmation** is a separate decision. `bajaScript/invokeAnAction.js:44-45` shows a direct invocation,
  not a confirmation flow. The web editor dialog helper checks `CONFIRM_REQUIRED` (`[CERT-doc]` 4.15.6.20,
  `devguide-clean/jsdoc/webEditors-ux/fe_feDialogs.js.txt:2592-2606`). For actions requiring confirmation,
  show the target and intended change before dispatch. Cancel must send nothing. Check the action metadata
  with `toolbelt/lint-confirm-required.sh` and see [action flags and clients](actions.md). The lint cannot
  prove a custom client prompts.

**Trace:** `[CERT-doc]` `bajaux/CommandsWidget.js:35-81`, `bajaux/PropertiesWidget.js:38-92`,
`bajaux/spandrel/usingFieldEditors.js:70-94` and `mixin_batchSaveMixin.js.txt:1977-2000,2049-2065`.

## Embed in Px and verify in the browser

For a widget inside an existing Px page, use `uxBuilder:WebWidgetWrapper` (Java class `BWebWidgetWrapper`).
Set its `js` ORD to the JavaScript widget. Check the target medium and agent eligibility for the intended
form factor. A Workbench preview does not prove browser support. `[ev: corpus B895 §895.1, §895.3]` (4.14.0.162).

Before accepting a build on the target version:

1. Edit the limit, trigger a live update and verify the reading changes but the draft survives.
2. Reject a save. Verify the error is visible, the draft remains and a later success clears dirty state.
3. Switch pages repeatedly. Check that hidden rows stop receiving updates and returning does not duplicate them.
4. Cancel a confirmed operation and check that no request was dispatched. Repeat with a read-only account.
5. Open the Px page in the intended browser profile. Check rendering, focus and teardown on navigation.
