# Feature: <one line> (<feature-name>)

Template from the build-n4-module kit (`templates/feature-doc/feature-doc.md`). Copy it to the module repository as
`odd/tasks/<feature-name>.md` at the start of the design step (`BUILD-LOOP.md` §1) and fill every section below in
order. Delete this paragraph. The section order is the gate: no source is written until `## Behavior decisions` holds
an answer for every unstated behavior.

Locator: `odd/tasks/<feature-name>.md` · base `<branch or SHA>` · tier `<P0|P1|P2|P3>` and the evidence for it
(`BUILD-LOOP.md` §0.c).

## Specs
- S1. The user's request, quoted. What done looks like, in field terms.
- S2. <one rule per line, each testable>

## Behavior decisions
Every behavior the code must decide that the user has not stated. Ask before the first source write
(`BUILD-LOOP.md` §1): 2-4 concrete options, the recommended one first and marked, each with its field consequence,
plus a free "your own option". A writer that meets a behavior missing here stops and returns the question
(`ORCHESTRATION.md` §3.c). Write "none" only when the change has no control, protection, automatic action or
operator-facing UI behavior.

| # | Question | Options shown | Answer | Who | Date |
|---|----------|---------------|--------|-----|------|
| B1 | | | | | |

## Design shard
States and guards, invalid-sensor behavior, min-on / min-off, config bounds, boot-critical expressions, and the
latch, clear condition and HMI rendering of an automatic protective action (`ORCHESTRATION.md` §3.b). Or
`Design shard: waived (<reason>)`.
Restart table: per stateful element its slot and flags, the value at the first execution, what an input true at
boot does, and the loss window (`ORCHESTRATION.md` §3.b item 11). Or `Restart table: waived (<reason>)`.
Order dependence: does one element need another's result from the same cycle? Merge them or document the order
(`ORCHESTRATION.md` §3.b item 12).
Output across restart: per output what it does while the station is down, in the first minute after start and when
the logic has no valid input (`ORCHESTRATION.md` §3.b item 16).

## Tasks
| ID | S# | Scope | Route | Commit |
|----|----|-------|-------|--------|
| T1 | S1 | | inline / writer | |

## Consumer impact
Points an off-module consumer reads whose meaning changes (`METHODOLOGY.md` § Domain correctness). Or `none`.

| Point path | Old meaning | New meaning | Effective when |
|------------|-------------|-------------|----------------|

## Poll budget
For a module whose page polls (`setInterval`, a recurring `setTimeout`): per poll the interval in ms and the requests per
minute per open tab (60000 / interval), and whether the poll pauses while the tab is hidden. All HTTP on a station shares
30 Jetty workers, so the load grows with the open tabs, not with the module (`types/frontend-standard.md` § LAN profile;
`toolbelt/lint-spa-poll-rate.sh` WARNs an interval under 2000 ms). Or `none` (the module does not poll).

| Poll | Interval (ms) | Requests per minute per tab | Pauses when hidden |
|------|---------------|-----------------------------|--------------------|

## Checks skipped
Every check the session skipped under time pressure, and why (`BUILD-LOOP.md` §5). Or `none`.

## Assumptions still open
Behaviors decided without an explicit user answer, repeated in the close message as "Assumptions I made — confirm or
change" (`BUILD-LOOP.md` §7). An empty register says `none`.

## Health delta
The lab-station reading before and after installing N instances (`BUILD-LOOP.md` §6.d). A figure not read says
`not read`. No threshold: an unexplained regression stops the hand-off. Or `waived (<reason>)` for a change that adds
no instance, thread or periodic work.

N = <instances> · station <name> · tool `n4_station_health` (`engine=true`, `platform=true`).

| Reading | engine scan avg ms | engine scan peak ms | interscan peak ms | action-queue peak | heap low point kb | threads |
|---------|--------------------|---------------------|-------------------|-------------------|-------------------|---------|
| before <time> | | | | | | |
| after <time> | | | | | | |

Explained differences (cause per row), if any:

## Parked advisories
Review advisories that are not a fail-open or a regression of this feature (`ORCHESTRATION.md` §7). Or `none`.

## Log
Dated progress lines: the command run, its exit code and what it showed. Never the decisions table: those live above.
