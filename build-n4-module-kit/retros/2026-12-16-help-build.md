<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · help-build

**Session**: #1560 · packaging Workbench help
**Delta count**: 0

## What happened
The guide already named the type and view pages. Its scaffold exclusions lagged the type table and the
recipe omitted the staging and encoding rules. The redirect example now distinguishes the module that
owns the type from the one that hosts its page.

## Evidence
- Three entries have no component to document. [ev: go/internal/scaffoldmodule/types.go:36-43]
- The template stages the doc tree explicitly. [ev: build-n4-module-kit/templates/doc/files/ModuleA-doc/ModuleA-doc.gradle.kts:36-39]
- The guide cites the help processor's documented requirements. [ev: build-n4-module-kit/types/structure.md]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- A scaffold check can establish the shape of generated sources, not a running profile's help behavior.
