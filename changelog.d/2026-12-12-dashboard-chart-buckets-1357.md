### Added — `types/dashboard.md`: history chart buckets follow the record cadence; a lone sample draws; hover tooltip (#1357)

- "Charts on an HMI" gains the bucket rule (width at least 1.5 x the median record spacing, computed on the server, then the bucket-count cap; the 1 h window over 60 s records is the worked case) with a `bucketWidthMs` helper, the lone-sample dot, the hover tooltip contract of the `lan` view (`dd/mm/yyyy HH:MM · <series> <value> <unit>`, `—` when no value is near, hidden on mouse leave, bucket start or record time stated in the module) and the pure tests to write.
- The `hmi` panel keeps its touch crosshair. Pins: `tests/dashboard-frontend-patterns.bats` (CH1-CH5). The kit has no chart template, so the module's own tests carry the cases.
