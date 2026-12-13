### Added — lint-output-image-default and the first-write-after-restart note in the driver guide (#1249)

- New `toolbelt/lint-output-image-default.sh [--strict] <src-root>` (WARN, advisory; issue #1249): a field that is a
  primitive array (`new T[n]` or a `{...}` list) or an int bit field named like an output image, initialised to a
  constant, and passed whole to a send or write call from a ticket handler, a poll callback or `run()`, with no written
  mark tested before the send and no seeding of the field. One row per field, on the field.
  `// output-image-ok: <reason>` above the field waives a row. The header says the heuristic and its limits.
- `types/driver-authoring.md` § 4: the start write comes 5 s plus one tuning pass after steady state; Write On Start
  false drops a value computed during start; an output image is seeded from the device or marks each channel unknown,
  never zero. The text carries the code citations and says which parts were not measured (gaps B1481-G1, G2).
- Rule package `rules/outputimagedefault`; `tests/lint-output-image-default.bats` OID1-OID4.
- `report-module` runs it (WARN rows relayed, no verdict row) on every artifact's `src/`.
- The `write()` of the proxy extension in the driver scaffold (`fixtures/MinimalDriver`) carries the same note as a
  comment; the generated code does not change (`tests/scaffold-module-driver-first-write.bats`).
