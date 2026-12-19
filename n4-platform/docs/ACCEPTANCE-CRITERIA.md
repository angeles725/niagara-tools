# How NEXT earns a passing result

A phase is complete only when its applicable mandatory checks pass with recorded evidence. Use `PASS`, `FAIL`, `BLOCKED` or `NOT APPLICABLE` per check. Give a reason for exclusions. Missing required data, timeouts and skipped prerequisites never become passes. Separate offline acceptance from untested live behavior.

## Comparison record

Record scenario, baseline and candidate commits, input hashes, target distribution, Java/Go/wrapper/plugin versions, exact sanitized invocation, environment class, cold/warm state, repetitions, exit, stdout/stderr or safe digests, applied effects, timeouts and evidence locations. Report wall time, CPU, process-tree memory, storage and model usage where relevant. Keep raw data in the [private lab](ISOLATION-POLICY.md).

## P2 — Engineering Lab

- Both sides run on isolated equivalent inputs. Compare `help`, `completion bash`, `exit-codes`, `exit-codes --markdown`, an invalid verb and `help` for each of `new`, `build`, `deploy`, `lint`, `state`, `doctor`, `verify`. Help must not invoke the underlying operation. All 12 results match byte-for-byte and by status. The invalid verb returns 2. Check the generated exit table against the tracked document.
- A deliberate mismatch is detected. A clean repeat can reconstruct the baseline without the original `.lab` files. Record success and failure cases for each available workload and identify unsupported toolchains explicitly.

## P3 — Engine Foundations

- The selected public operation reaches the existing implementation through one owner. CLI results and artifacts match the reference. Rejected inputs leave prior outputs and counters unchanged. No model, global install or live connection is required.
- Fixtures distinguish absent, intentionally empty and required profiles. An unrelated sibling cannot change the target. Preserve checks and report unknowns.

## P4 — Performance

- Compare cold and warm samples separately, alternating run order. Record sample counts, median and range; retain failures. Verify class output or explain deterministic differences, diagnostics, test counts and dependency coverage before comparing speed.
- Test missing JAR, same filename with different content, changed input, budget exhaustion and interrupted copy. A cache must not reuse stale or partial results. Accept optimizations only against the declared objective and resource limits; otherwise keep the baseline or report inconclusive.

## P5 — CLI Evolution

- Re-run P2 plus behavior fixtures for affected commands. Default text, raw status, shared status and effects stay compatible. Distinguish `build` 53 from `deploy` 53, simulated 40 from 41, and child signal from normal exit. Use synthetic children, never a station.
- New structured output parses, identifies version, operation, status, completeness and effects. Truncation is explicit. Diagnostics stay separate. No secret or machine-specific data appears. Help and generated tables match their source.

## P6 — Context Engineering

- A module-hosted browser dashboard request identifies the `rt` facade, `ux`, servlet registration, SPA resources, dependencies and checks without requiring the user to enumerate them. PX-only and existing-facade cases avoid unwanted additions. No implicit write or deployment.
- Test hit, miss, unavailable source, conflicting versions and insufficient budget. Preserve authoritative constraints, citations, disagreement and omitted sources. A missing query cannot justify absence. The offline build still works without the corpus.

## P7 — Agent Integration

- Compare the same tasks under Stable and NEXT from independent fresh inputs. Score correctness, missing safeguards, unnecessary changes, questions, completion time and cost. Record parent, child, retry and compaction usage once per request. Never double-count cached input or report unknown counters as zero.
- Architectural questions omit unrelated logs. Performance questions include reproducible measurements. An offline timeout triggers no live verifier action. Confirm no new global profiles or changed permissions.
- Deliver a decision and rollback path for each capability. No faster result can offset a lost check or unauthorized effect. Report missing lab certification separately. Migration remains a human decision.
