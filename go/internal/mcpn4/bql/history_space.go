package bql

// HistoryProbeQuery reads the newest record of one history: its time, value and status. n4_histories_audit
// orphaned reads it for each history no extension holds (#1295): the time is last_record, and the status
// tells a trend history from one a service writes. The trend records (BTrendRecord) carry a status
// (docSource history-rt BTrendRecord.java:84; {ok} on a station); the log, audit and security audit
// records (BLogRecord, BAuditRecord, BSecurityAuditRecord, history-rt) have none, though BAuditRecord has a value.
const HistoryProbeQuery = "select timestamp.encodeToString, value.encodeToString, status order by timestamp desc"
