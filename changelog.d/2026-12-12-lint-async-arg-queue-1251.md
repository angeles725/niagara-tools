### Added — lint-async-arg-queue

- New `toolbelt/lint-async-arg-queue.sh [--strict] <src-root>...` (WARN, advisory; issue #1251), a sibling of `lint-async-audit` and
  `lint-async-blocking`: WARNs, on its name line, an action declared through `@NiagaraAction` with `Flags.ASYNC` (named flags, a static
  import included) and a `parameterType`, in a class with no `post(Action, ...)` override. The engine's action queue keeps the first
  pending invocation of a (component, action) pair and drops later ones whatever their argument, so 21, 22 and 23 before the next
  engine pass run once, with 21, and a failure is only logged. An async action with no parameter, a hidden timer callback with none,
  a synchronous action with an argument and a class that overrides `post()` are clean. Rule package
  `go/internal/lint/rules/asyncargqueue`; `types/actions.md` (the two coalescing winners) names the lint; the first-wins rule is marked
  "Not documented by Tridium" there; `tests/lint-async-arg-queue.bats` AAQ1-AAQ3.
- `report-module` runs `lint-async-arg-queue` (WARN rows relayed, no verdict row) on every artifact's `src/`.
