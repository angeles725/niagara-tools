### Added — week-of-month values 13 to 15 exist on 4.15 only (#1335)

- `n4_set_schedule` (`add_special_event`, `add_date`): a `week_and_day` or `custom` rule that uses a week-of-month value
  above the station's own range maximum (`week_of_month_max`, read from its type registry; no version is compared) is
  refused before anything is sent, with one message naming the value and the maximum. A write that uses 13 to 15 on a
  station that accepts them says "not exportable to a station older than 4.15.5" in the plan notes and the reply's
  `notes`; with no range from the registry nothing is refused and the notes say the values were not checked.
- `n4_list_schedule_kinds`: the `week` and `weeks` fields carry `value_details`, marking `before_last7`,
  `before_last14` and `before_last21` (13, 14, 15) with `since: "4.15"` and a description. The README replaces the
  unversioned list with a table of `getMax()` per version.
- The executing reply of a write can carry `notes` set by the plan (`plan.Planned.ReplyKeys`).
