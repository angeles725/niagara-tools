<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-17 · kit · compile-local-batch

**Session**: #1567 · Local classpath for compile-only checks
**Delta count**: 0

## What happened
A mirror on Linux can still read most of its jars through links to a Windows mount. Copy once per batch, not once per module. The copy is temporary, so another batch picks up changed jars.

## Evidence
MinimalPan with Slot-o-Matic output, JDK 8, baja.jar and nre.jar: linked/local/local/linked javac took 4.586/1.296/1.608/5.410 s; the copy took 0.935 s. All eight classes had identical hashes across runs and major version 52. This is not a Gradle benchmark. The documented batch compiled those five sources twice, removed its temporary tree and preserved the original symlink.

## Proposed kit deltas
None. The recipe and its executable examples ship together.

## Lessons
Measure copying separately. Use one Niagara version per batch. Compile-only cannot generate missing slot members.
