### Added — `n4_station_health` device_detail: the client connection and a cause class of a down NiagaraStation (#1224)

- Each bad `niagaraDriver:NiagaraStation` in `devices_bad` gains `client_connection` `{use_foxs, port, last_failure_time, last_failure_cause, retry_period, next_attempt_time}` (a value the station did not give is `null`) and `cause_class`: `certificate`, `authentication`, `unreachable` or `other` (`null` with no cause text). The raw text stays in `last_failure_cause`.
- One more query, `select slotPath, useFoxs, port, lastFailureTime, lastFailureCause, retryPeriod, nextAttemptTime from fox:FoxClientConnection`, joined by the parent path and sent only when a bad NiagaraStation is listed. A failed query, or a station with no row, leaves both `null` and `device_detail_note` says which.
- The matching words live in one table (`causeClasses`), taken from the 4.14.0.162 code and not exhaustive.
- Not run on a station: the query and its column names, and the literal cause texts of an expired, untrusted, mismatched or changed certificate (gap B1479-G1).
