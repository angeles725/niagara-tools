### Fixed — the MinimalDash scaffold poll follows the poll rules; rc-scan flags setInterval over a promise (#1563)

- `fixtures/MinimalDash/.../store.js` self-schedules with `setTimeout` after each read settles, keeps one read in
  flight and pauses while the page is hidden (an immediate read when it is shown again). The scaffold copies it.
- rc-scan `setinterval-async` also flags `setInterval(<name>)` when `<name>` starts a `.then` chain or a `fetch(`.
- `tests/minimaldash-store.bats` drives the store with a fake clock and document; a golden case pins the new row.
