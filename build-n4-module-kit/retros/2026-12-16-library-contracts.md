<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · library-contracts

**Session**: #1178 · Library dependencies and runtime profiles
**Delta count**: 0

## What happened
The library guides asked consumers to hand-edit `module-include.xml`, while the build guide says the file
should not be edited by hand and that Niagara module dependencies belong in the Gradle `api` configuration.
They also said `autoload` makes a library visible to consumers and that a duplicate `uberjar`/`api`
declaration always shadows one copy. Neither claim was backed by the cited sources, so the guides now state
what the lints check and what to inspect in the built JAR.

## Evidence
- The headless check cites the SE runtime profile. [ev: build-n4-module-kit/types/structure.md] [ev: tests/lint-doc-citations.bats]
- The duplicate dependency warning cites the Gradle configurations and states that it compares coordinates. [ev: build-n4-module-kit/types/module-wiring.md]
- Consumer wiring cites the dependency rules in the module manifest. [ev: build-n4-module-kit/types/utility-lib.md]
- Placement advice checks the module part before the host. [ev: build-n4-module-kit/types/ml-libraries.md]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Check the module part and the generated manifest before reasoning about the host or the class loader.
