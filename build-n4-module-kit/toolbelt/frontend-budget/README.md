# frontend-budget — the front-end performance rules, measured

`toolbelt/frontend-budget.sh <ux-rc-dir> [--budget <file>]` loads the page of a `-ux` module's `src/rc` in a fake
browser and compares eight measured numbers with a budget. The rules it measures were checked only by regex lints
(`rc-scan` `setinterval-async`, `lint-spa-poll-rate.sh`); the MinimalDash fixture's own poll broke them (#1563) and no
lint noticed. This tool runs the page. [ev: issue #1578]

It is a node script with no npm dependency (`node` on PATH, `PREREQS.md`). It writes nothing, and never into
`<ux-rc-dir>`.

## What it simulates

- **The page:** `index.html` is read and its `<script>` elements run in order, in one `vm` context, as classic scripts.
  A `type="module"` script is not supported (the run fails with a `pageLoad` row); an external `src` is listed on stderr
  and not measured.
- **A fake clock** drives `setTimeout`, `setInterval` and `requestAnimationFrame` and `Date.now()`. Nothing waits: two
  simulated minutes take milliseconds, and a 5 s poll is exactly 5 s.
- **A fake document and window:** `hidden`, `visibilityState`, the `visibilitychange` event, `hashchange` and
  `popstate`, listeners that are counted, elements that take any write, `location`, storage.
- **A fake station:** `fetch` and `XMLHttpRequest` answer every route of `js/contract.json` with a body built from its
  declared fields (any other path answers `{}`), after a fixed latency, and honour an abort signal.
  An `XMLHttpRequest` that is aborted or times out fires `readystatechange`, `abort` or `timeout`, then `loadend`, as in a browser. `EventSource` and
  `WebSocket` exist only to be counted while open.

Two sessions run:

1. **Healthy station** (50 ms latency): visible for 2 min; hidden for 2 min; shown again; then three page changes
   (`hashchange` + `popstate`, 10 s each).
2. **Slow station** (15 s latency, 45 s): a read that outlives the poll period, to see whether a new read starts anyway.

## Metrics

Each row is `PASS|FAIL <metric> <value> (budget <= <limit>)`; a value over its limit fails. The kit default is in
parentheses after the name.

- `requestsPerMinuteVisible` (default 15): requests started in the 2 visible minutes, divided by 2. Rule:
  `types/dashboard.md` § Poll loop reliability; a `setTimeout` loop at ~5 s is 12 a minute, and 15 leaves a quarter of
  headroom. A module that polls faster on purpose raises it in its own file.
- `requestsPerMinuteHidden` (0): requests started in the 2 hidden minutes, divided by 2. Rule:
  `types/frontend-standard.md` § 5 Network and transfer and § LAN profile: pause on `visibilitychange` while
  `document.hidden`. A read already in flight when the page is hidden is not counted.
- `overlappingPolls` (0): the most requests to one path in flight at once, minus one, in either session. Rule:
  `types/dashboard.md` § Poll loop reliability: no overlapping polls, one `inFlight` guard, the next read scheduled
  after the last one settles.
- `intervalPolls` (0): `setInterval` timers whose callback started a request (in the same simulated instant, promise
  chains included). Rule: same section, never `setInterval(asyncFn)`. An interval that only paints (a 1 s tick) is not
  counted.
- `leakedSubscriptions` (0): open subscriptions after the page changes minus before. A subscription is a `document` or
  `window` listener, a live `setInterval` timer, or an open `EventSource`/`WebSocket`. Rule:
  `types/frontend-standard.md` § Component layout: a page subscribes only while it is visible, and leaving it
  releases what it took.
- `jsBytes` (307200): bytes of every script `index.html` runs, files and inline. Rule: `types/frontend-standard.md`
  § 5, When to bundle scripts: first-party scripts of first paint over 300 KB.
- `scriptFiles` (10): `<script src>` files of `index.html`. Same bullet: more than 10 first-party script files.
- `timeToFirstDataMs` (1500): simulated ms from page start to the first data response; `never` fails. No documented
  rule: the kit's own default for "the first data does not wait a poll period".

Two rows can also appear: `FAIL pageLoad <script> threw: <message>` (a script threw, or cannot be read; the page is
not measured) and `FAIL timers timer storm: ...` (more than 400000 timer firings, a runaway loop). Both exit 1: a
page that cannot be measured does not pass. An error thrown later inside a page callback is a `note:` on stderr.

## Budget file

`frontend-budget.defaults.json` (kit root) holds the eight defaults. A module puts `frontend-budget.json` in its
`src/rc`, or passes `--budget <file>` (it wins over the module file). Both carry only the keys they change; the rest
keep the kit default:

```json
{ "requestsPerMinuteVisible": 30, "timeToFirstDataMs": 3000 }
```

The first output lines say where the budget came from. An unknown key, a value that is not a number >= 0 or a file that
is not valid JSON is a usage error: a typo never loosens a budget silently. Do not put a budget file in the MinimalDash
fixture: it must pass on the kit defaults.

## Exit codes

0 every metric within budget · 1 a metric over budget, or the page did not load · 2 usage (a bad argument, no
`index.html`, an unreadable or invalid budget file) · 3 environment (`node` not on PATH, or a harness fault).

## Limits

- It sees what the page registers with its host. A callback kept in a module-private array (a store's `subscribers`)
  is invisible to `leakedSubscriptions`, which is why the page changes are judged by growth, not by an absolute count.
- Only `index.html` is loaded. A page that boots from another file, a lazy chunk (`import()`) or a bundler's runtime
  that needs a real DOM is outside it. A page that makes no request on its own, until an operator acts, reads `never`.
- The latency is fixed (50 ms; 15 s in the slow session), so it measures cadence and structure, not network speed.
- A DOM API the shim lacks makes a script throw: that is a `pageLoad` row, not a pass.

## Files

`run.js` (arguments, budget, report) · `measure.js` (the two sessions) · `sim.js` (one page: scripts, vm context) ·
`clock.js` · `dom.js` · `net.js`. Tests: `tests/frontend-budget.bats` (the fixture passes with exact rows; one seeded
regression on a copy of the fixture per metric). The CI gate that runs it over the fixture is
`go/internal/cisteps/frontendbudgetgate.go`.
