### Added — n4_read_schedule: the facts that decide whether an edit is safe (#1333)

- `n4_read_schedule` adds `imported` (`{value, ext_type}`: true when the schedule has a child named `ext`, the test
  the stock editor uses), `cleanup_expired_events` (the slot; the station deletes an expired one-time event right
  after a write when it is true), `week_of_month_max` (the highest week-of-month value the station's rule accepts,
  from its type registry: 12 on 4.14, 15 on 4.15) and `editor_readonly` (`{value, reasons}`: the ext child is read,
  the parent slot's flags and the account's permissions are not in the load and stay `null`). A value the tool
  cannot read is `null` with a line in `notes`, never a guess. Fields that exist are unchanged; one load, read-only.
