<!-- review-status: pending -->
<!-- module: NextProbe -->
<!-- deltas: 2 -->
# 2026-12-19 · NextProbe · nextprobe-native-trial

**Session**: NEXT isolated Supervisor 4.15 first-install trial
**Delta count**: 2

## What happened

NEXT built a first-install test module on Niagara 4.15.6.20. The initial build gates stopped on console output and missing structure; fixing the logger, map and transcript verifier cleared them. A first deployment guard refused while Windows teardown was not yet confirmed. With process exit confirmed, the same guard passed without modification. No station configuration edits, equipment links or trust changes were needed.

## Evidence

- Source `6c71cb50d`, evidence `41df987c5`, `n4-platform/docs/NEXTPROBE-415.md`. `[ev: 41df987c5]`
- Build report: 39 passes, eight skips, one advisory. Target-aware gate 17 passes, two skips. Staging returned to absence; installed Java bytecode matches rehearsal. No existing JAR to archive. `[ev: supervisor1.log]`
- Workbench registered NextProbe. Station console triage passed. NRE exited 0 with 0 C -> 32 F and 100 C -> 212 F on a detached component. Strict NRE log check failed: loader certificate-chain warning. Not a mounted trial, trusted-signer proof or station recovery exercise. `[ev: nre-0WKdkgmb.log]`

## Proposed kit deltas (propose-never-apply)

| Δ | Delta | Target file / § | Token |
|---|---|---|---|
| Δ1 | Record signature integrity, loader trust warnings and numeric verdict separately even on exit 0. | `build-verify.md` § Station deploy | `[ev: nre-0WKdkgmb.log]` |
| Δ2 | Distinguish shutdown marker from process exit; bound the Windows wait and refuse identity drift. | `build-verify.md` § Station deploy | `[ev: job-12.log]` |

## Lessons

- A rebuild can change buildMillis, the manifest and the signature without changing any class. Compare the installed bytes with the final signed build, and compare payloads across builds. A passing detached test must not be counted as an authenticated station test.

---
**Status**: PENDING — INDEX row generated from the header: `| 2026-12-19-nextprobe-native-trial.md | NextProbe | 2026-12-19 | pending | 2 |`
