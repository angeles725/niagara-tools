### Added — ws-placement template: the Baja adapter of the wire-sheet relayout and its link test (#1353)

- `WsRelayoutRun` (Baja-free): plan, one `setAnnotation` per move, a `ws-relayout:` log line per move and a summary.
- `BajaWsSheet`: reads each child's `wsAnnotation` and SUMMARY slots, sets or adds it READONLY; run from `atSteadyState()`.
- `WsRelayoutRunTest` (5 pure tests): set-only moves, links kept, a second run moves 0, a failed move is a warning.
- `station-test/BWsRelayoutLinkTest`: one relayout in a test station keeps the component, handle and links.
- logic-authoring.md § Relayout of existing nodes names the files, the log lines and the steady-state trigger.
