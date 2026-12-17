<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · stubcompile-jvm

**Session**: #1567 · Short-lived compiler processes
**Delta count**: 0

## What happened
A guide edit triggered the full local stub check. Rather than exclude guides, we kept all groups and measured
first-tier compilation and serial GC with a two-processor JVM view to bound per-process CPU use across groups.
On one JDK 21 host the original / tuned / tuned / original runs took 53.735 / 35.329 / 26.761 / 52.020 seconds.
Both output streams matched byte for byte. These timings are not a hosted CI estimate.

## Evidence
- The launcher must accept all three options and report a compiler version. [ev: go/internal/stubcompile/main.go]
- The fallback test compares status and both output streams. [ev: tests/stub-compile.bats]
- The Java 8 target remains independent of VM tuning. [ev: go/internal/stubcompile/javac.go]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Test option support before compilation. A rejected JVM option can justify fallback; a source error cannot.
- Run the pinned ShellCheck: 0.10 required explicit Bats stderr capture where 0.11 accepted an implicit reference.
