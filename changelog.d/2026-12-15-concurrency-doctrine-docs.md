### Changed — concurrency docs: coalescing queues, `NO_RUN`, subscription diagnosis

- `types/actions.md` names the queue behind each coalescing winner. The engine's `ActionQueue`, which the default
  `post()` feeds, keeps the FIRST pending post per (component, action); a module's own `CoalesceQueue` of `Invocation`s
  keeps the LAST. The two statements in § 2 no longer read as a contradiction. The engine queue also drops a post of
  the action that is running (#1559 item 9, #1561 item 1).
- `types/logic.md` adds "keep `started()` and `stopped()` short" and what `Flags.NO_RUN` skips: the child's `started()`,
  its links and its timers (#1559 item 7).
- `types/logic-authoring.md` adds a subscription-cost and leak diagnosis checklist (component spy page, LeaseManager spy
  page, `fox.broker` log), with the devguide lines for the three subscribed causes and the lease (#1559 items 1, 2, 4).
- The null-Context bullet of the `ASYNC` action, the `changed()` thread table, the null-Context permission warning and
  the link-check correction (#1561) were checked on this tree and are already present; nothing was re-written.
