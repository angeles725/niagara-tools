### Added — the open kit deltas of the client-e-dashboard-live-check retro (issues #1366-#1399)

- `lint-lexicon-ascii` FAILs a `Type.slot` lexicon key (rule LA9): Niagara resolves a slot's display name by the bare
  slot name, so such a key is never read. Per-type keys (`displayName`, `icon`, `label`, `accelerator`, `description`),
  lower-case dotted keys and three-segment keys pass; the service-job template's keys are now bare (#1381).
- `n4-probe pulse --expect-release D` reports how far the measured release was from D and refuses D under 3 s, because a
  Clock ticket can be ~3 s late (#1398).
- `toolbelt/manual-shots.sh <spec>` takes an operator manual's screenshots from one spec file, one `preview-shot.sh` call
  per shot; a failed shot is named and the run exits 1 after the others (#1374).
- `toolbelt/live-write-check.sh --spec <spec.json>` runs a dashboard's live write suite on a fixture it makes through
  mcp-n4 and rolls back in a trap (failure and interruption too), failing unless the end state equals the start state.
  Dry run by default; a real run needs `--i-own-this-station <name>` (#1366, #1368).
- `build.sh --compile-only` runs javac against `<home>/modules/*` and `<home>/bin/ext/*` with no gradle, signing or jar,
  a compile error being exit 30 (#1394); `build.sh --sign-with-user-profile` runs a mirror build's gradle route under
  the real `HOME` so the plugin signs with the operator's own profile, then the usual gate (#986).

### Changed

- `types/dashboard.md` § Real alarms: acknowledging needs operatorWrite on the record's alarm class, as measured with an
  operator-only user (#1383).
