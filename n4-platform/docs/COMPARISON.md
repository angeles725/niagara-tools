# NEXT: keep Stable, pilot the offline tools

**Do not migrate yet.** NEXT can plan profiles, select cited dashboard evidence and replay offline checks. It does not certify a Niagara distribution or replace the installed skill. This comparison uses Stable `2dfa6344b600b1ce6c5eea40416b0395ae3d450b` and NEXT `3c67cbb07e37a26815bfe930e20e732fd5441bfc` on `feature/n4-engineering-platform`. The performance experiment and agent inputs have their own pinned revisions below.

## What changed since the original comparison

- [Real Java](REAL-JAVA.md): `9d034843f` compiles the two adapter cases that failed on Stable with the selected 4.15.6.20 layout. No production directories were changed. Linked `bin` mirrors remain outside this result.
- [Context](CONTEXT.md): `8e0d81c8f` filters accented signer references, skips immediately negated operational phrases and prioritizes operational checks. A four-topic request used 3,881 of 4,096 evidence bytes, including signing, install order and verification. At 2,816 bytes all seven priority excerpts fit; one byte less omitted the verification excerpt. Inspect omissions. Mixed dashboard requests still spend their budget on dashboard evidence first. This is selection, never authorization.
- [Measurement](METRICS.md): 18 reviewer calls reconciled to 505,323 tokens across five selected reviews, not total session consumption. Neither the role pilot nor the timing trial was repeated as a savings claim.

- [Supervisor 4.15](SUPERVISOR-415.md): a separate authorized run built, signed and installed both fixture parts and started the test station. [Console summaries](CONSOLE-SUMMARY.md) separate site signals from evidence of application behavior. [Request reconciliation](ATTRIBUTION.md) can flag missing or inconsistent counters but does not collect Pi events.

- [Local CI](CI-LOCAL.md): `scripts/ci-local.sh --next` at `390ded228` matched Stable on 12 dispatch contracts and 10 workloads, including compiler and dependency errors and interrupted compilation. All seven negative controls detected their perturbations. All workload medians were within the declared margins; this is parity, not a speedup. The final records are `.lab/dispatch-lc2v3f6a/record.json` and `.lab/workloads-2n00lsaq/record.json`. Both CLI fingerprints were `89c09a4b21d6262dbb5e8f5bcb3b56f70b82bb1172756c54dc3dcadf1becec05`.
- [MinimalDash](MINIMALDASH-LIVE-415.md) was placed, edited and saved. Both complete configuration graphs were restored offline and the older one reinstated in a disposable directory. A live HTTP response was not authenticated. [Two new requests](ATTRIBUTION.md#two-request-experiment) reconciled with host counters, not a full provider bill.

## Decisions and rollback

| Capability | Evidence and difference | Decision / rollback |
|---|---|---|
| Shell entry points, build and verification | [Baseline](BASELINE.md): dispatch, exit classes, compiler, lint, missing/corrupt dependencies and interruption. Synthetic fixtures only. | Keep Stable as default. Stop invoking NEXT to roll back. Never bypass verification or backups. |
| Profile planning | [Typed operation](PROFILE-PLAN.md) separates deterministic decisions from effects; 18/18 legacy comparisons at `dbff431bf`. Not a general engine rewrite. | Extend one operation at a time; use the pinned Stable build path if semantics diverge. |
| Java 8 pure tests | [Formal trial](PURE-TIMING.md) at `6eebcc3c6`: reuse one successful compiler probe within a build, not across builds. | Pilot only for a stable toolchain. Return to Stable for two probes. Do not retain copied classpaths: [stale copies and missing transitives](CLASSPATH-TRIAL.md). |
| Structured diagnostics | [Plan JSON](PLAN-JSON.md) adds an opt-in read-only result, planned vs applied effects and explicit unknowns. Not a complete execution or station API. | Extend behind explicit options. Omit the new option to use the legacy interface; a legacy build can have effects, so it is not a dry-run substitute. |
| Dashboard context | [Selector](CONTEXT.md) routes EN/ES requests to fixed local sources, constraints and a byte budget. PX and existing-facade controls narrow scope. | Pilot alongside full guides. Remove the option and read the pinned guide to roll back. Do not infer negation, target version or permissions. |
| Existing roles | [Paired pilot and follow-up](AGENT-TRIAL.md): after correcting dependency evidence, one NEXT answer named the dependencies and one still did not. No proven cost advantage. | Keep existing roles and human review. Stop supplying the packets if they mislead. No agent installation. |
| Real build, signing, live operations | [Offline build](GRADLE-415.md) stopped at signing. A separate [authorized Supervisor run](SUPERVISOR-415.md) built, signed and installed both parts and confirmed station startup. | The original JARs were removed and returned with matching digests and startup checks. Defer adoption: authenticated HTML and XHR, and boot from a restored copy, remain unverified. See [remaining gates](NEXT-GATES.md). |

## Final offline checks

At `3c67cbb07`, all 12 dispatch cases matched Stable, including stdout, stderr and exit code. The export ran 34 n4kit tests including both documentation checks and the exit table. All ten synthetic workloads passed (39.1 seconds for the workload run). Local records: `dispatch-l5810tl4/record.json` and `workloads-1w7tfmq8/record.json` under the ignored lab.

All three role packets matched the earlier experiment byte for byte. A misplaced `dashboard --budget 400` now exits 2 instead of ignoring the limit; `--budget 350 dashboard` exits 3 when only the constraints fit. Put options before the request. The follow-up differential preserved 31 cases; help, two misplaced flags and the no-excerpt case changed intentionally.

The architecture keeps the shell launchers and `n4kit` dispatcher. Go packages `buildmodule` and `modulecontext` produce plans and evidence; `puretest` owns compiler execution. Python drives offline comparisons only. No model or live station is part of the deterministic operations.

## What the measurements support

Nine alternating rounds with identical compiled classes and all 18 pairs matched. With synthetic adapters, warm wall median fell from 1.2835 to 1.172 seconds (−8.69%); without a home it rose from 0.7725 to 0.7755 (+3 ms). CPU medians were 4.069 → 3.8985 and 2.5835 → 2.6325 seconds respectively. The run used 218,382,336 bytes of retained lab space and reported 278,292 KiB maximum child RSS including builds, not process-tree peak memory. Neither peak disk use nor a general speedup was established. Unchanged executable metadata cannot detect every underlying wrapper change.

The selector itself calls no model. Its optional corpus adapter was tested with synthetic hit, miss, unavailable and version conflict; the CLI has no connected corpus. `complete=false` is expected. The budget counts evidence, not JSON overhead. Three NEXT envelopes total 11,683 bytes versus one 6,226-byte Stable quickref. The four reviewers of `f2f98c44d` reported 142,294 tokens combined, not the agent trial or overall session. The [offline metrics reader](METRICS.md) reproduced this subtotal from four normalized usage records (including 4,692 cache-read and 112,196 cache-write tokens, not added twice). Cost and total session usage remain unknown.

## Reproduce safely

Use the [isolated environment](../README.md) and the [isolation policy](ISOLATION-POLICY.md). From the NEXT root, with the documented prerequisites available, run one command at a time. Do not run other builds during timing.

```sh
/usr/bin/python3 -I -B n4-platform/dispatch.py --candidate 3c67cbb07
/usr/bin/python3 -I -B n4-platform/workloads.py --candidate 3c67cbb07
/usr/bin/python3 -I -B n4-platform/pure_timing.py --single-probe --candidate 6eebcc3c6 --rounds 9
```

Use the lab-built candidate binary for read-only examples. Set `N4KIT_ROOT` to the `build-n4-module-kit` directory, not the repository root. See the linked operation pages for flags and exits. Do not interpret empty evidence as success or a missing query as absence.

## Remaining gates

- Verify runtime behavior over trusted TLS and rehearse station recovery before adoption. Three matched pairs with 55 vendor JARs and a synthetic dependency did not reproduce #1748. Before `9d034843f`, the selected real layout exposed a separate adapter compile failure on both original revisions: `modules/*` omits `bin/ext` dependencies. Do not confuse this with a timeout or flatten the production layout.
- Repeat the role comparison with known model identities and measured parent, child, retry and compaction counters. Check explicit dependencies and servlet registration in the final plan, not only in the evidence packet.
- Review source drift, intermediate symlinks, literal phrase matching, evidence clipping and untested input boundaries before broader use. No hostile-filesystem guarantee is made.
- Preserve evidence until reviewed. Lab exports and caches accumulated about 19 GiB at an intermediate snapshot. Earlier hooks created one shared cache entry before isolation; seven worker logs were moved back into the lab. The [current policy](ISOLATION-POLICY.md#which-caches-can-be-shared) shares caches for ordinary Git operations only. Two early quota trials signaled possible WSL crash capture outside the lab; capture was not confirmed. Do not use those trials as evidence. Stable status remained unchanged; that does not certify zero external writes.

Adoption, packaging and deployment are separate decisions. No installed skill, global profile or customer project needs to change for this evaluation.

## Offline regression at `8e0d81c8f`

The five Python suites passed 105 tests (40 dispatch, 14 Java fixture, 6 metrics, 24 timing, 21 workloads). The workloads test initially refused a generic temporary directory; it passed with the dedicated lab directory required by [WORKLOADS](WORKLOADS.md). Both comparators passed: `dispatch-1mfm12c4` (12 contracts, identical fingerprints) and `workloads-ctahx6c_` (10 workloads). Go tests passed for `n4kit` with the table check enabled, `buildmodule` and `puretest`. These are focused checks, not a station acceptance test.

## Runtime evidence regression at `ca6e3a834`

All seven Python suites passed (124 tests): the previous 105 plus 14 console and five attribution tests. A separate five-second bounded run classified 500 malformed frame lines (8,002,518 input bytes) as unknown with zero frames. Eight real-source context packets retained the same payloads apart from validated line references; 32 budget checks, seven compatibility checks and three negative routing checks passed. The [Supervisor trial](SUPERVISOR-415.md) is a separate operational result, not a Stable versus NEXT speed claim.
