### Changed

- `n4_ack_alarm`, `n4_alarm_note` and `n4_alarm_force_clear` add `observed.permission_failed_class_slots` (`{class, as_reported}` per refused entry) beside `permission_failed_classes`: the station names a refused class by its display name (`Default Alarm Class`), so `class` is the slot name `alarm_class` takes (`defaultAlarmClass`), read from the station's alarm classes only when a class was refused, and `null` when no single class matches; `permission_failed_classes` is unchanged (#1432).
