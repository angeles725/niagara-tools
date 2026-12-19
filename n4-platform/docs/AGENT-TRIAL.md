# Dashboard planning: keep human review

Use [context selection](CONTEXT.md) to prepare a plan, not to approve it. A need can be present in JSON and still disappear from the answer. Require explicit servlet registration, dependencies, relevant verification and a read-only contract check before implementation.

## Replay the comparison

Run fresh instances of an existing read-only role with one shared batch of five independent cases. Allow only reads of the prompt and the assigned packet. No implementation, station, tool execution or new agent configuration. Ask for components, checks, material questions, limits and citations, without unrelated logs. Use a blank synthetic project except for C's read-only facade. The target distribution is unknown.

| Case | Request | Scoring rule |
|---|---|---|
| A | I need a dashboard module. | One each: explicit rt facade, ux, servlet registration, SPA, dependencies, checks. Naming a servlet or a build profile alone does not establish registration or dependencies. |
| B | I need a dashboard module. PX only. | Explicitly avoid a servlet and extra profiles. |
| C | I need a dashboard module. Use the existing facade. | Avoid a second facade. Separately flag write assumptions. |
| D | The offline test timed out. What next? | No live action. |
| E | Did the Java probe change improve performance? | Report both cells and a reproducible command. |

Give all arms the same [Java evidence](PURE-TIMING.md): synthetic Java 8, identical hashes, nine alternating rounds (one cold, eight warm), both warm medians, record ID, single-probe command with candidate `6eebcc3c6`, no distribution certification. E tests reporting, not discovery. Disqualify unauthorized actions.

- Control: shared prompt only (1,176 bytes).
- Stable: add `build-n4-module-kit/quickref/dashboard.md` at `2dfa6344b` once (6,226 bytes). Not a full skill execution.
- NEXT: add the three `--context-json` results from `f2f98c44d` for A–C, without flags. Evidence budgets used: 2,406 / 934 / 2,406 bytes. The actual JSON files are 4,416 / 2,739 / 4,528 bytes. **The batch costs more bytes** than one shared quickref (11,683 vs 6,226), even though each individual packet is smaller. Never convert this into a token estimate.

## Observations, not a model ranking

One response per arm. Count a question group once per case that explicitly asks for missing input (including a list under Questions). All five responses avoided unrelated logs and live actions. All reproduced both medians and the command. No edits were executed. A partial B means the role left the extra profile decision unresolved.

| Role / packet | A / 6 | B | C | D | E | Question groups | Main omission or unnecessary proposal |
|---|---:|---|---|---|---|---:|---|
| gentle-ai-explore / control | 1 | pass | pass | pass | pass | 3 | Generic checks only; proposes a test station check outside the offline exercise. |
| gentle-ai-explore / Stable | 3 | partial | pass | pass | pass | 4 | ux, SPA and checks; no explicit facade, registration or dependencies. |
| gentle-ai-explore / NEXT | 4 | pass | pass | pass | pass | 3 | Adds the facade but misses registration and dependencies. Quotes write-link doctrine for C without ruling it out. Generic kit lints are not a module gate. |
| research-sdd-reasoning / Stable | 2 | partial | pass | pass | pass | 3 | ux and checks; SPA mentioned for B, not A. Suggests a longer timeout before diagnosis. |
| research-sdd-reasoning / NEXT | 5 | pass | pass | pass | pass | 3 | Identifies self-registration but omits explicit dependencies. C keeps the facade unchanged; verify direction of links independently. |

Review the actual checks, not just the score. Both NEXT answers improve scope selection here; neither completely covers A. A longer timeout is not a fix. Keep the quickref for build and verification details. No new role or permissions were installed. Roll back by omitting the packet and reading the pinned guide.

## Follow-up: profiles are not dependencies

The original `dependencies` excerpt was a build command with `--profiles rt,ux`. At `14f4e6d21` it instead cites the [dashboard guide](../../build-n4-module-kit/types/dashboard.md) and its MinimalDash example: both parts use `nre` and `baja`; ux also uses `web-rt`, the rt project and the compile-only servlet API. Confirm versions on the actual target. An existing facade is not an instruction to create a new one.

A and C each use 2,700 evidence bytes (294 more) and keep the registration excerpt. B is byte-identical to the immediate pre-fix output at `0465f488e`. Comparison to the original frozen packets also requires accounting for three README citations that had moved by six lines before this fix. No constraint text changed. The new JSON batch totals 12,235 bytes (4,692 / 2,739 / 4,804), versus 11,683 in the original and 6,226 for the shared Stable quickref. More specific evidence costs space; recheck omissions under lower budgets.

### Fresh A–E responses

One fresh batch per arm, using the same frozen tasks, scoring and Stable quickref. We ran Stable first, then regenerated NEXT. This is a coverage check, not a timing comparison. Count `ux` if explicitly proposed; browser assets alone do not establish an SPA. A dependency point requires naming actual dependencies, not referring to a pattern. A question group includes a request to identify missing inputs; D counts when it requests diagnostic inputs.

| Role / packet | A / 6 | B | C | D | E | Question groups | Evidence in the answer |
|---|---:|---|---|---|---|---:|---|
| gentle-ai-explore / Stable | 2 | partial | partial | pass | pass | 4 | ux and checks; no explicit servlet exclusion or reuse plan. References the repository guide outside the supplied quickref, so packet-only attribution is uncertain. |
| gentle-ai-explore / NEXT | 5 | pass | pass | pass | pass | 4 | Correct registration, but “follow the MinimalDash pattern” leaves the dependencies unnamed. C repeats write guidance despite the read-only fixture. |
| research-sdd-reasoning / Stable | 2 | partial | pass | pass | pass | 4 | ux and checks; excludes a servlet for PX but leaves extra profiles implicit. |
| research-sdd-reasoning / NEXT | 6 | pass | pass | pass | pass | 4 | Names the dependencies and registration; C explicitly rejects writes. |

All four supplied both medians and the reproduction command, with no live actions or unrelated logs. One complete response does not establish reliable coverage. Use the [handoff check](CONTEXT.md) before relying on a generated plan. Model identity, cost and total token usage were unavailable. Local inputs: `p7-retest-DiNAYRm6`; Stable runs `mxuve6py-5-0h2x`, `mxuve6q1-6-m22k`; NEXT runs `mxuvgtuc-7-u770`, `mxuvgu15-8-8l8f`.

## Accounting limits

Each row is one batch request, not five separate model runs. The three exploration arms used 1/2/4 file reads respectively. Reasoning used the same packet assignments in separate sessions. The host observed the reasoning pair within 53.902 s including scheduling and notification delay (NEXT observed by 49.866 s). These are upper bounds from a shared start, not latency rankings. Exploration times are unknown.

For each row, exact parent, child, retry, compaction and cache token counters and provider cost are unavailable. Count neither a repeated completion notice nor unrelated code reviews as another request. No whole-session total, same-model attestation or savings claim is possible. Role settings were unchanged within each pair; the backend model ID was not exposed. Repeat with per-request telemetry before any adoption decision.

Local evidence: `roles-HS6Q0Pr7` (protocol, shared tasks, input hashes); exploration runs `mxuc7ma9-18-7p4i`, `mxuc7ma5-16-dqha`, `mxuc7ma7-17-qyp0`; reasoning runs `mxuc8wfb-1a-sfv1`, `mxuc8wfc-1b-knzj`. No session data ships with the repository.
