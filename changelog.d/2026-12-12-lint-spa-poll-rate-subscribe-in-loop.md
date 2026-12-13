### Added — what a consumer costs the station: poll rate and subscriptions in a loop

- New `toolbelt/lint-spa-poll-rate.sh [--strict] [--min-interval-ms <n>] <ux-src-root>` (WARN, advisory; issue #1207):
  a `setInterval`, or a `setTimeout` that re-arms its own function, under the floor (default 2000 ms) in a file with no
  `visibilitychange` handler that pauses it. The row gives the requests per minute per open tab. A delay that is a
  number, a product of numbers, a const of the file, or a member such as `cfg.pollMs` whose property has one numeric
  value under `rc/` is read; any other delay is its own row, "interval not readable", never a pass. Reads `*.js` and
  the `<script>` text of `*.html` through the shared JS scanner (`go/internal/jssrc`). Rule package
  `go/internal/lint/rules/spapollrate`; `tests/lint-spa-poll-rate.bats` SPRT1-SPRT4.
- New `toolbelt/lint-subscribe-in-loop.sh [--strict] <src-root>...` (WARN, advisory; issue #1207): a `subscribe(` call
  inside a `for`, `while`, `do` or `forEach(` loop with no cap. A loop bounded by a number, an UPPER_CASE constant or a
  `max`/`limit`/`cap`/`bound` name, by `limit(`, `subList(` or `min(`, with a counted break in its body, or with a
  `// subscribe-bound: <reason>` comment passes. A single `subscribe(` outside a loop is never judged. Rule package
  `go/internal/lint/rules/subscribeloop`; `tests/lint-subscribe-in-loop.bats` SIL1-SIL4.
- `types/frontend-standard.md` § LAN profile names the poll lint and the per-tab rate; `types/logic-authoring.md`
  (subscribe symmetry rule, after its documentation citation so `lint-doc-citations.bats` keeps the 6-line window)
  names the loop lint and why N sessions are N subscribers; the feature-document template has a
  `## Poll budget` section (requests per minute per open tab) and `skill/SKILL.md` lists it among the steps the reviewer
  judges.
- `report-module` runs `lint-spa-poll-rate` (on the `-ux` part's `rc/`) and `lint-subscribe-in-loop` (on every
  artifact's `src/`), WARN rows relayed, no verdict row.
