### Added — `scaffold-module.sh --type bajascript-data`: a BajaScript watch widget, batch resolve and subscribe (#1547)

- `templates/bajascript-data`: a data panel (`points` slot, read-only `pointList` RPC on BOX, `permissions = "r"`)
  in `-rt` and a bajaux widget in `-ux`, registered by an `@AgentOn` singleton (`BIJavaScript`, `JsInfo.make(BOrd)`),
  with no grunt.
- The widget follows the docDeveloper examples: `panel.rpc('pointList')` (serverSideCall), one `baja.BatchResolve`
  for all the points with one `Subscriber` (batchResolve, batching), and `unsubscribeAll()` then `detach()` in
  `doDestroy` (subscription); a destroy during the resolve releases what the batch subscribed.
- Baja-free `PanelPoints` (a slot ORD of the station only, at most 50 of 300 characters) with 8 pure tests, and
  `watchShape.js` with a node spec of the widget against a fake BajaScript (17 cases); the Baja classes only adapt.
- `scaffold-module-data.bats` pins the agent registration, one resolve per list, the teardown order and
  `lint-subscribe-js`, `lint-bajascript-calls`, `lint-niagara-rpc` and `report-module --lint-only` clean, with a
  named mutation for each rule.
