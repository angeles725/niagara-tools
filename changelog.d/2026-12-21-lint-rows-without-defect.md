### Fixed — lints: rows that are not defects are gone

- `lint-null-context-write` and `lint-lifecycle-guard` do not judge `-wb` parts: Workbench widgets are not station
  components (#1801).
- `lint-slot-name` does not report a missing name on a variable of a base class whose value is a subclass (`BStruct`,
  `BWidget`, `BControlPoint`, `BOffnormalAlgorithm` and three more). A class that extends one is still judged.
- `lint-dynamic-slot-store` `unescaped-name` accepts a literal that starts with a letter plus an integer index or a
  trailing `?`, `getTypeName()`, and a collection `add` whose first argument is an int.
- `lint-duplicate-helper` reports only methods with the same body; the "same name and parameter types" row is gone.
- `lint-timers` has no `jdk-thread` WARN; the `jdk-thread` FAIL stays.

### Changed — `report-module` runs two more FAIL gates

- `lint-action-handler` and `lint-post-permission` are report-module members. `lint-niagara-rpc` and
  `lint-confirm-required` stay manual, because they FAIL correct code; their cards say when to run them.
