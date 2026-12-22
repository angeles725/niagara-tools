### Fixed — nine lint rules no longer FAIL correct code (issue #1813)

A FAIL now needs the file to show the defect; what a file cannot decide is a WARN, so a module that failed on one of
these may now pass with a WARN to read.

- `lint-delays`: FAIL only for a zero the file shows (a `BRelTime` of 0, a `Math.max` floor <= 0, a slot with
  `BFacets.MIN` 0 that the file never compares with zero). A variable, a helper or a slot with no MIN facet WARNs. The
  five-argument `schedulePeriodically` is judged on its period, not on its start time.
- `discarded-ticket`: a ticket passed to a call (`setTicket(Clock.schedule(...))`) is kept.
- `companion-flag`: a flag that the arming method, or a method that is no expiry handler, also sets false is skipped.
- `lint-recovery-path`: a safe-off with no `if` or `switch` in front of it, or one that only clears the slot it tests,
  WARNs.
- `lint-instance-type-order`: a class without `@NiagaraSingleton` whose superclass chain ends in the scanned tree
  without `BSingleton` is left alone.
- `lint-driver-scaffold`: a ping stub in an abstract class WARNs.
- `lint-auditor-tamper`: a read of `Nre.auditor` gives no row; a static import of it WARNs. Every assignment
  still FAILs.
- `lint-no-audit-visible`: a `READONLY` property with `NO_AUDIT` gives no row.
- `lint-timers` `timer-ticket`: every form is a WARN. The platform drops the ticket of a component that is not running
  (`NClockTicket.process`), so a missing cancel only matters when a stop and start come in quick succession.
