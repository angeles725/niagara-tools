### Added — a `clockChanged` test recipe and a clock-step and boot-date checklist (#1288)

- `types/moduleTest.md` "Recipe — test a clock step": mount the component in a station test, call
  `clockChanged(BRelTime.makeHours(1))` and then `makeHours(-1)` on it, and assert that the ticket it holds is a new
  one, is not expired and has a next fire time after now. A worked pair: the class with the override passes, the same
  class without it fails the first assertion. It says what it proves (the re-arm code) and what it does not (the
  engine's detection and the 1 s threshold), and shows the two package-private accessors the assertions need; no
  reflection.
- `types/logic.md` "Clock step and boot date": five items, each with its evidence line and the check that backs it
  (`lint-timers` rows `wall-elapsed`, `wall-clock-timer` and `wall-clock-age-purge`, the recipe, or design review):
  elapsed time from `Clock.ticks()`, a stored wall deadline capped at `started()`, `clockChanged` re-arms and does not
  throw, a history extension expects the drop of a step back, no purge by wall age.
- Not done here: the recipe was not compiled or run in the kit's station-test fixture (it needs a Niagara install).
