### Changed — guides: official-documentation citations for 23 more linted rules (#1178, second pass)

- Lints with a Doc citation in the lint index: 27 of 122 before, 50 after. New `[CERT-doc]` citations point into
  `niagara-help/versions/4.15.6.20/` (developer guide, bajadoc and the Drivers, StationSecurity and Bacnet guides).
- Newly cited: `lint-property-accessors`, `lint-slot-default-type`, `lint-action-handler`, `lint-bformat-call`,
  `lint-permissions-xml`, `lint-structure`, `lint-post-permission`, `lint-write-path`, `lint-no-audit-visible`,
  `lint-setter-action`, `lint-async-audit`, `lint-license-isoperational-gate`, `lint-cert-expiry-alarm`,
  `lint-job-submit-in-callback`, `lint-job-result-cap`, `lint-history-literal-name`, `lint-history-id-from-name`,
  `lint-poll-no-ping`, `lint-recoverable-recipient`, `lint-alarm-recipient-swallow`, `lint-bacnet-status-flags`,
  `lint-agent-on-shape`, `lint-agent-on-include-sync`. Each citation says what the page supports and what stays
  measured.
- One contradiction recorded: the Ping Monitor page says that in most drivers a poll with no response is noted as a ping
  failure at once; the framework's `BProxyExt.readFail` does not, so a custom driver must call `pingFail` itself.
- The "not documented" note of `lint-action-handler` is corrected: the developer guide does state the `do<Name>` method
  of a frozen action (`buildingComplexes.txt:105-113`); only the load errors and the handler order stay undocumented.
- `tests/lint-doc-citations.bats` now pins at least 50 cited lints, the 23 new names and at least 24 "not documented"
  notes.
  No `[ev: corpus]` block is newly cited, so `corpus-index.md` needs no row.
