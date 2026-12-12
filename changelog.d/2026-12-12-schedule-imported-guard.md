### Added — n4_set_schedule refuses an imported schedule unless `allow_imported: true` (#1334)

- A schedule with a child named `ext` (an import extension; the test the stock editor uses for its read-only answer, and
  `n4_read_schedule`'s `imported`) is owned by another station, which overwrites a local edit at its next change or pull.
  `n4_set_schedule` refuses every write on it (`weekly`, `default_output`, `add_special_event`, `remove_special_event`,
  `add_date`, `remove_date`, `times`) at the dry run, before any token and with nothing sent, saying "this schedule is
  imported; its master overwrites a local edit at its next change or pull". `allow_imported: true` writes anyway and
  repeats the sentence in the plan and reply notes. A plain schedule is unchanged. The live behaviour of a write on an
  imported schedule has not been observed; the README says so.
