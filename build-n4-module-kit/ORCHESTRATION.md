# Orchestration — research-sdd · gentle SDD · BUILD-LOOP, and how they hand off

**Contents**: §1 Roles · §2 Model table · §3 Delegation triggers · §4 Escalation gate · §5 Adopt-list · §6 Keep-from-kit · §7 Pipeline · §8 Per-run retro/ticket loop · §9 Incident journal

## 1. Roles

This kit is one of THREE tools a run may use. They are not alternatives to pick between once; a mature change
flows THROUGH all three. This file says WHEN each applies, WHICH model runs each phase, and HOW they hand off.

| Tool | Use it to | Produces | Marker of "done" |
|---|---|---|---|
| **research-sdd** | answer an open technical question against the framework (three sources: corpus + niagara-help + decompiled code) | a numbered `[CERT]`/`[INFER]` block ending in a **Kit implication** | a self-verify table with every claim marked; a named gap if not closed `[ev: live read of the research-sdd kit METHODOLOGY.md §3 Provenance markers, §8 Stopping criterion, §11 Self-verification contract]` |
| **gentle SDD** | turn a decided change into a durable, reviewable contract | `proposal → spec → design → tasks`, ledgered attempts | spec requirements have scenarios; tasks map to spec; verify passes `[ev: CLAUDE.md SDD workflow]` |
| **BUILD-LOOP** (this kit) | build / verify / deploy an actual N4 module | a signed Java-8 jar past the verify gate + a per-module `BUILD-STATE` envelope | `verify-module.sh` passes; the HARD close gate (§7) is satisfied `[ev: BUILD-LOOP.md §5/§7]` |

## 2. Model table

Gentle-SDD phase models are fixed by the `model:` frontmatter of the installed gentle-ai agent definitions
(`~/.claude/agents/sdd-*.md`, `jd-*.md`: user-level, outside this repo; the repo `CLAUDE.md` has no model table);
the generic-delegation default row is team practice `[ev: live read of the agent definitions model: frontmatter, 2026-10-24]`:

| Phase | Model | Why |
|---|---|---|
| sdd-explore | sonnet | structural reads, not architectural |
| sdd-research | sonnet | collects source-backed evidence |
| sdd-propose | **opus** | architectural decisions |
| sdd-spec | sonnet | structured writing |
| sdd-design | **opus** | architecture decisions |
| sdd-tasks | sonnet | mechanical breakdown |
| sdd-apply | sonnet | implementation |
| sdd-verify | sonnet | validation against spec |
| sdd-archive | haiku | copy + close |
| jd-judge-a / jd-judge-b / jd-fix-agent | sonnet | adversarial review + surgical fixes |
| default (generic delegation) | sonnet | fallback |

**research-sdd investigation lanes** (the corpus-block authoring that feeds the pipeline) run on **opus** — that
is a heavier reasoning task than gentle-SDD's `sdd-research` PHASE (sonnet), which only collects external
evidence. Do not conflate the two: `sdd-research` = a sonnet sub-agent phase; a research-sdd lane = an opus
authoring session. (the gentle-SDD `sdd-research` agent definition declared model sonnet when this was written; a home-directory agent file is not a kit pointer, and that one is no longer installed [INFER]) (opus for research-sdd lanes is campaign-8 team practice
with no written record [INFER])

## 3. Delegation triggers

Rule of thumb: **research-sdd finds the WHY, gentle SDD fixes the WHAT/contract, BUILD-LOOP produces the
artifact.** A one-line mechanical edit skips straight to BUILD-LOOP; a novel framework behavior starts in
research-sdd; a multi-file change with real ambiguity earns a gentle-SDD proposal first.
On a laptop running Workbench or a station, defer or cap heavy delegated batches: `METHODOLOGY.md` § Hands-on work.

### 3.a The blast-radius tier picks the topology
Classify the change with the tier table in `BUILD-LOOP.md` §0.c BEFORE the first write — file count alone never
picks the ceremony. P0 Cosmetic stays inline (no feature doc, no delegated writer); P1 Additive indicator gets one
writer with the recipe map; P2 Control and P3 Structural get the design-shard checklist (§3.b), full TDD and native
review. The tier, its evidence and its budget go in the feature doc's first line. `[ev: retro panccadia-commissioning-lessons Δ14]` `[ev: retro change-tier-time-budgets Δ1]`

### 3.b Design-shard checklist — a gate for a new state machine or a new facet/unit
Before writing a new control state machine, or a new facet/unit, the session produces a short design-shard
artifact in the feature doc — or an explicit waiver `Design shard: waived (<reason>)`, mirroring the
`Retro: none (trivial: <reason>)` pattern. A silent skip is not allowed. The checklist:
1. States, and the entry/exit guard of each (including a validity gate on every sensor read on entry).
2. Invalid-sensor behavior in every state.
3. min-on / min-off interplay — which units a bypass applies to (only the last one, never all).
4. Config bounds — every duration/limit slot has a safe floor; `<= 0` is rejected or means disabled, never "run".
5. Boot-critical expressions — a facet's `BUnit.getUnit(...)` id, a static initializer, anything that can fail at
   station load.
6. For an automatic protective action: the latch slot, its operator-owned clear condition and its HMI rendering
   (`METHODOLOGY.md` § Domain correctness). When HOA is a release path, the lock indicator must NOT disable the HOA
   buttons, and a structural test pins it (`types/dashboard.md` § Config panel UX). `[ev: issue #870]` (retro R1 ΔB8)
7. For a protection timer or limit the HMI shows: no slot stays that nothing reads. When a protection moves to
   another timer, the superseded slot leaves in the same change (a slot removal is a schema change:
   `BUILD-LOOP.md` §4.c) and its HMI field with it. A cached page still shows the old field and the operator
   keeps tuning a value the code ignores (a live slot kept a 10 min delay that nothing read).
   `[ev: issue #865]` (retro R1 ΔB1)
8. For a custom alarm recipient: answer the seven items of `types/driver-authoring.md` § 7.5.1 (deliver off the
   alarm thread, retry and mark only what was sent, report a failed delivery). `[ev: issue #1239]`
9. For an automatic change or an action whose argument is normalized: answer `types/logic.md` (an automatic change
   writes its own audit record) and `types/actions.md` § 4 (the `Invoked` record holds the argument as sent).
   `[ev: issue #1241]`
10. For code that reads or writes NiagaraNetwork proxy points: answer the five items of `types/driver-authoring.md`
    § 5 "Consuming NiagaraNetwork points" (read, ping and history timing, write replay, socket factory).
    `[ev: issue #1245]`
11. Restart table, for every stateful element the design adds or reuses (a latch, a one-shot, a counter, a timer, a
    totalizer, a loop, a flag or an accumulator of the module): the slot and its flags, its value at the first
    execution, what an input that is true at boot does, and the loss window if it accumulates. Or
    `Restart table: waived (<reason>)`. What the stock kitControl objects do is in `types/logic.md` LC7; seed the
    persisted state before the first cycle (`types/logic.md` LC10). The two-boot test (`--keep-home`, then
    `--reuse-home`, `types/moduleTest.md`) covers an orderly restart only: the design says how a power cut differs
    (`types/logic.md` "What does this module lose on a power cut?"). No lint checks this yet.
    `[ev: corpus B1478 §1478.1]` `[ev: issue #1242]`
12. Order dependence: does B need A's result from the same cycle? If so merge A and B, or document the required order.
    A design that depends on sibling start order or point-extension order (a staggered-start walk) says how the
    position stays the same after a reorder or a copy (`types/logic.md`, staggered startup). Both orders follow the
    slots (`EngineManager.java:82-86`, `[ev: corpus B1416 §1416.1]`; live `[ev: corpus B1464 §1464.2]`). A read by
    hand: no lint checks this yet. `[ev: issue #1272]`
13. For an RPC that applies a client copy of a component (an editor that saves a whole copy back): answer the six items
    of `types/security.md` § 2.8 (a version token compared inside the RPC, the browser's rules re-run on the station,
    the widget's read-only answer enforced, the Context or an own audit record, what happens to children the copy lacks,
    a failed merge never swallowed). No lint checks this yet. `[ev: corpus B1490 §1490.6]` `[ev: issue #1342]`
14. For an operation that can exhaust the heap (a large load, a discovery, a bulk import): answer the four rules of
    `types/diagnostics.md` § 6 (free heap against `maxMemory()`, no forced collection, the refusal logged with the
    numbers, the limit a documented slot and named in the refusal text). No lint checks rules 1, 3 and 4 yet.
    `[ev: corpus B1489 §1489.3.1]` `[ev: issue #1327]`
15. For a module that holds an output for a time (a pulse, an override, a hold): answer the five items of
    `types/logic-authoring.md` § Holding an output for a time (a record removed only after a successful release, a
    release at `stopped()`, the meaning of a persisted record after a restart, the Context or an audit event, which lab
    check proved which). No lint checks this yet. `[ev: issue #1262]`
16. Output across restart, for every output the module drives: what it does (a) while the station is down, (b) in the
    first minute after start, (c) when the logic has no valid input. The first field write comes 15 to 35 s after
    Station Started (40 s or more on NRIO), so a module that needs a defined output earlier relies on the device
    (`types/logic-authoring.md` § Output across restart, from code reading). No lint checks this yet.
    `[ev: corpus B1481 §1481.8]` `[ev: issue #1248]`
17. For a module or template that adds a history or alarm extension per instance: the design declares count x capacity x
    interval, the flash bytes (a numeric history takes `1664 + ceil(capacity / 340) x 4096`), the effect on the
    licence's `history.limit` (Audit and Log histories count too) and a tolerance for every numeric COV history (the
    default 0 records every change). The reviewer reads the arithmetic; `bog-audit.sh` CHECK21 lists a numeric COV
    history at tolerance 0 and, with `--controller`, an unlimited capacity in a saved station file. `types/platform.md`
    has the formula and the vendor limit. `[ev: corpus B1463 §1463.3]` `[ev: corpus B1474 §1474.7]` `[ev: issue #1211]`
18. For a driver: answer the six lines of the poll budget in `types/driver-authoring.md` § 6 (time per poll and items per
    bucket with the busy fraction, `(retries + 1) x timeout` against the fastest rate, down after N unanswered requests,
    no longer timeout to hide a slow device, packing, message counters as slots). A poll scheduler that cannot keep up
    sets no status, fault or alarm, so nothing flags an overloaded driver. No lint checks this yet.
    `[ev: corpus B1480 §1480.7]` `[ev: issue #1247]`
`[ev: retro panccadia-commissioning-lessons Δ7]`

### 3.c Writer prompt template — fixed clauses
- **Give the writer the map, not the mission:** the parent passes the recipe hops (`skill/SKILL.md` § Recipe) and
  the name of the sibling slot being mirrored, so the writer's first minutes go to the RED test, not to discovery. `[ev: retro change-tier-time-budgets Δ5]`
- **Writers return decision gaps; they never pick a behavior:** "If the code must choose a behavior that is not in
  the feature doc's Behavior decisions table, STOP and return the question with options; do not choose." The parent
  relays it to the user in the `BUILD-LOOP.md` §1 format. `[ev: retro behavior-decisions-ask-dont-assume Δ3]`
- **One feature doc, many writers:** when concurrent writers in the same checkout each add their own section to one
  shared `odd/tasks/<feature-name>.md`, resolve by APPEND per the fragment-merge rule (`METHODOLOGY.md` § Kit
  maintenance) — keep both sections, never overwrite — or name one doc owner per checkout who applies every writer's
  section text serially. `[ev: retro comppan-fase2-amps-alarms Δ8]`
- **Parallel SPA writers — the brief names the MODULE-MAP row of every path:** for each path a writer may
  create or edit, the brief names the `<module-root>/MODULE-MAP.md` row whose `Files` owns it (a glob row such as `frontend`
  owns `src/rc/**`), and a new file goes under a path an existing row already owns; a file no row owns, or two
  rows own, is an MM4 FAIL in a strict module (`types/structure.md` § Module map). Before reporting done, each
  writer runs `toolbelt/lint-module-map.sh <module-root>` and the WHOLE `npm test`, not only its own test files:
  writers that each passed their own tests still broke each other's pinned lists, and the merge of four SPA
  writers showed an MM4 FAIL on 19 files that only `build.sh` caught. The parent still runs the seam check
  (the full suite plus the gate) once after the merge (`BUILD-LOOP.md` § 2, Parallel writer checklist).
  `[ev: retro kit-gzip-bundle-writer-briefs Δ3]`
- **Registry-backed tools: the brief carries two facts a writer otherwise learns from a failure.** A writer that
  changes a read tool's description also owns its golden file `go/internal/mcpn4/testdata/tools/<tool>.json` (the
  `toolsgolden` tests join one file per read tool into the `tools/list` replies). A new tool also needs a
  `short_description` (200 characters at most) and a `profile` in `registry.json`, or the server refuses to start
  `[ev: issue #1543]`. Every non-test Go file stays at
  200 lines or fewer (`go/internal/filesize`, enforced by CI only, so a local run does not show it). Both go in the
  brief: a file one line over failed CI, and three writers stopped to ask where the golden file lives.
  `[ev: issue #915]` (retro R9 ΔB7)
- **Keep-both only for whole-line additions:** an automatic keep-both conflict resolution applies only to hunks where
  both sides add whole lines; a test file or an edited line needs a human merge, then a compile and a test run before
  the commit (a keep-both cut two test functions and PR #409 shipped a file that did not compile).
  `[ev: retro fail-open-pipeline-checks Δ2]`
- **Count what ran:** the writer runs `bats tests/*.bats` serially unless GNU `parallel` is installed. Without it,
  `bats -j` runs 0 tests and prints no `not ok` line. A parallel run reports its `ok` count next to `bats --count`,
  and the two must be equal. `[ev: retro retro-fold-campaign-close Δ2]`
- **Two shell traps that do nothing silently:** quote every pattern-substitution replacement,
  `${v//pat/"$rep"}` — under bash 5.2 `patsub_replacement` an unquoted `&` in the value expands to the matched text —
  and pin a value that contains `&` (`tests/shell-hygiene.bats` SH1 scans the kit scripts for an unquoted `$` or `&`
  replacement). In bats, never write `! cmd` as an assertion line: it cannot fail the test (shellcheck SC2314, which
  CI runs at every severity, flags it); use `run …; [ "$status" -ne 0 ]` or `if cmd; then return 1; fi`, and prove
  the negative branch with a mutation. Details: `CONTRIBUTING.md` §2. `[ev: retro polish-2026-10-02-close Δ3]`
  `[ev: retro polish-2026-10-02-close Δ4]`

### 3.d Shared working-tree git discipline
Several sessions may commit in the SAME checkout. Every writer: run `git status --short` first; stage only its own
paths (never `git add -A` / `git add .`); never reset, rebase, stash or checkout over files it did not change; on a
failed push, inspect `HEAD..origin/<branch>` before retrying, and never force over a peer's commits. `[ev: retro kit-meta-hygiene-2026-10-01 Δ1]`

## 4. Escalation gate

Boundaries between concurrent lanes are enforced by the multi-session rule: **check the tree before editing a
shared file — a dirty working tree is a peer's live work, off-limits.** `[ev: retro dashboardpan-2d-to-3d-port-multi-session-coordination-retro · METHODOLOGY.md §Multi-session coordination]`

The concurrent-lane roles here (coordinator / researcher / QA) are the build-n4-module half of a shared
three-session template. The research-sdd half lives in `angeles725/sdd-investigacion` issue #867
(*METHODOLOGY: three-session coordinator/researcher/QA template for kit changes*); the two halves are
cross-referenced — the §7 pipeline below is this side's concrete instance.

**Price an estimate from the likely native plan, not the worst case, and state its assumption.** Before quoting
time to the user, run `gentle-ai review assess` on the planned diff shape (or on a comparable past commit) and quote
the tier budget (`BUILD-LOOP.md` §0.c) plus "N lenses expected" — a medium candidate commonly runs one lens, not four
plus a correction. `[ev: retro change-tier-time-budgets Δ6]`

**A START with an unknown outcome is recovered through the lineage STATUS, never by a new START.** When the granted
START returns `candidate_context_unavailable`, the mutation outcome is unknown: the transaction may already be frozen.
Do not re-run START and do not report an approval. Run the lineage-bound STATUS for the same lineage and target and
continue only from the `next_transition` it returns. It may show the transaction reviewing and reoffer the lens
captures, which then complete and are acknowledged as usual. `[ev: retro polish-2026-10-02-close Δ5]`

**Start every review from the canonical preflight, never from the command `review assess` returns.** Run
`gentle-ai review status --cwd <repo> --contract gentle-ai.review-integration/v2 --agent <runtime> --next-transition`
(add `--base-ref <boundary> --committed-only` when the candidate is a commit range). The `next_transition.command`
that `gentle-ai review assess` prints carries no `--agent`, so a lineage started from it hands back capture tokens
without one and every capture fails `invalid_request`. If that already happened, re-run the canonical preflight: it
returns the same lineage's START, and its exact replay (`replayed`) binds the agent so the slots are reoffered with
`--agent`. `[ev: retro deferred-lints-2026-10-03-close Δ1]`

## 5. Adopt-list

1. **Research block → spec requirement.** A `[CERT]` block's **Kit implication** names the target kit file/§ and
   an `[ev: corpus B<n>]` token; that becomes a gentle-SDD spec requirement (with a scenario). `[ev: corpus B801/B806/B815 Kit-implication sections]`
3. **RED → apply (GREEN).** `sdd-apply` (sonnet) implements to green; the automated half of the gate is
   `verify-module.sh` — a jar that has not passed it does not go to a station. `[ev: BUILD-LOOP.md §5]`
4. **Apply → retro.** The run writes its retro via `new-retro.sh` (the per-run precondition, below), capturing the
   proposed kit delta as `propose-never-apply`. `[ev: retro research-sdd-retro-automation-and-campaign8-backlog-retro] [ev: retro campaign8-retro-loop]`

## 6. Keep-from-kit

2. **Spec → RED.** QA authors a test that FAILS on the current tree and BITES only on the real defect
   (mutation-proven), pinned to a named branch, not a stale hash. `[ev: METHODOLOGY.md K2, K13]`
5. **Retro → fold.** A PROMOTION PR folds the proposed delta into the kit core under the §7 close gate exit (c),
   and the folded doc line carries `[ev: retro <slug>]` — which `toolbelt/sweep-fold-audit.sh` harvests to justify flipping
   the retro's INDEX row to `folded`. `[ev: BUILD-LOOP.md §7; toolbelt/sweep-fold-audit.sh]`

## 7. Pipeline

The campaign-8 pipeline, each arrow a real artifact:

```
research-sdd [CERT] block  →  gentle-SDD spec requirement  →  QA RED test  →  sdd-apply (→GREEN)  →  retro  →  fold
     (Kit implication)          (proposal/spec/design)         (a biting,        (implementation)     (new-retro   (promotion into
                                                                mutation-proven                        .sh stub)    the kit core)
                                                                failing test)
```

**Shape the review candidate to the tier; never override native risk.** Native review owns lens selection — the kit
cannot and must not pick lenses. What the kit controls is the candidate: keep a P1 change one small additive commit
(no refactor or unrelated churn in it), so native assessment can rate it on its real risk, and batch a display-only
dashboard commit with its rt commit into ONE reviewed slice instead of two review cycles. `[ev: retro change-tier-time-budgets Δ4]`

**Route advisories away from an approved candidate.** The informational findings of an APPROVED review never go
into that candidate: an edit after approval invalidates its receipt and reopens the review. Record them in the
feature doc and on a follow-up issue. Only a finding that shows a fail-open (a check that can report PASS on a
real defect) or a regression introduced by the current feature becomes the next work unit. Every other finding
is parked: list it under the feature doc's `## Parked advisories` with its reason. Without that limit, each fix
draws new advisories and the feature never closes. `[ev: retro retro-fold-campaign-close Δ4]`
**Write the anti-cascade policy into the feature doc before the first advisory arrives.** An advisory-driven
feature states in its `## Authorization & delivery` section, up front, that only a fail-open or a regression
introduced by the feature becomes a sub-task. Every other advisory goes to `## Parked advisories` and, at close, to
ONE consolidated follow-up issue that keeps each finding's text next to its location (a lens/severity/location list
costs a full re-read of the reviewed head to reconstruct). Set after the cascade has started, the limit arrives
too late: the polish feature had already opened six sub-tasks. `[ev: retro polish-2026-10-02-close Δ1]`
**A review's fail-open sub-task rides in the next task's PR when it touches the same file or helper.** One review
per PR: fold the fix-forward (with its RED and observed mutation) into the next work unit's candidate when that unit
edits the same script or shared helper, and give it its own PR only at the end of the chain, where no next unit
exists. Record in the feature doc which one it was ("folded into the D3 PR" / "own PR"). `[ev: retro deferred-lints-2026-10-03-close Δ4]`

## 8. Per-run retro/ticket loop

Every run ENDS by writing its retro; the retro is a precondition for "done", not an at-STOP afterthought.

- `toolbelt/new-retro.sh <module|kit> <slug>` emits the retro stub (What happened / Evidence / Proposed kit deltas
  table / Lessons) whose header block IS its retro-index row (`pending`); the index itself is generated, not
  committed — read it with `toolbelt/kit-state.sh retro-index`. `[ev: retro campaign8-retro-loop]`
  `[ev: retro ledger-generated-not-committed]`
- A defect in a KIT CHECK or DOCTRINE (a lint that misses/over-fires, a stale rule) additionally opens
  `toolbelt/kit-ticket.sh "<one line>"` (labels `kit`/`from-run`/`campaign-9`). `[ev: retro campaign8-retro-loop]`
- `toolbelt/sweep-build-state.sh --age` at orient (BUILD-LOOP §0.a) surfaces the accrued retro DEBT so it cannot
  be skipped across a continuous chain. `[ev: retro campaign8-retro-loop]`
- **The writer hand-back reports elapsed time per phase** — discovery/mapping, RED, GREEN, build, docs — so the tier
  budgets (`BUILD-LOOP.md` §0.c) are tuned from measured phases, not from a harness total. `[ev: retro comppan-auto-lock-indicator Δ6]`

WHY this is a hard loop and not a manual habit: §-close retros fire only at STOP / focus-close, but a continuous
lead-delegated chain (one unit → next task → next unit) NEVER reaches a STOP, so the trigger never arms — observed
live at ~8:1 (units landed : retros written) until the operator asked why. The debt counter makes the retro
un-skippable, same shape as the verify gate. `[ev: retro research-sdd-retro-automation-and-campaign8-backlog-retro §A]`

## 9. Incident journal

A live fault that outlives one session (a recurring console error, a field device misbehaving, an outage) gets ONE
journal file per incident in the client repository's journal folder — not in the kit, and not scattered across
feature docs. Template, kept current as the incident evolves:

| Section | Content |
|---|---|
| Symptom | what was observed, where, by whom |
| Timeline | timestamped events (first seen, changes made, restarts) |
| Hypotheses | each candidate cause |
| Evidence | per hypothesis: what supports or refutes it, with log/console/oBIX references |
| Ruled out | hypotheses closed, and the evidence that closed them |
| Next step | the single next action |
| Owner | who acts next (own module / site / platform vendor) |

`[ev: retro site-fault-triage-and-incident-journal Δ3]`
