package readtools

// What n4_audit_trail_health reads and says (#1192), as data. Sources (niagara-research block 1471,
// 4.14.0.162): BAuditHistoryService.java:41-43 and BSecurityAuditHistorySource.java:37-39 (both
// histories take the type default, 500 records and roll), BAbstractAuditHistorySource.java:58 and
// :239-262 (enabled, the out-of-order note), LocalDbConnection.java:359-417 (the Clear records).

// trailSpec is one audit source: its component type (for the BQL read), the history it writes
// and the columns its records are read by (by position).
type trailSpec struct {
	name, typ, history string
	columns            string
	fields             []string
	service            bool // the AuditHistoryService itself, not its child
}

// trailSpecs are the two sources, the service first.
var trailSpecs = []trailSpec{
	{"AuditHistoryService", "history:AuditHistoryService", "AuditHistory",
		"select timestamp.encodeToString, operation, userName, slotName, target",
		[]string{"timestamp", "operation", "user", "slot", "target"}, true},
	{"SecurityAuditHistorySource", "history:SecurityAuditHistorySource", "SecurityHistory",
		"select timestamp.encodeToString, operation, userName",
		[]string{"timestamp", "operation", "user"}, false},
}

const (
	// trailBase is the folder holding the service; trailConfigQuery reads one source's settings.
	trailBase        = "station:|slot:/Services"
	trailConfigQuery = "select slotPath, enabled, historyConfig.capacity.encodeToString, " +
		"historyConfig.fullPolicy.encodeToString, lastRecord.timestamp.encodeToString from "
	trailOrder   = " order by timestamp desc"
	trailOldest  = "select timestamp.encodeToString order by timestamp asc"
	trailDefault = "24h"
	// trailMaxRecords caps the records read of one history (the newest ones).
	trailMaxRecords = 5000
	// trailDefaultCapacity is the type default of both histories: 1:500 and roll.
	trailDefaultCapacity = 500
	trailListCap         = 100
)

var trailConfigFields = []string{"path", "enabled", "capacity", "policy", "last"}

// Messages of n4_audit_trail_health.
const (
	trailBadSpan   = "gap_threshold must be a span such as 30m, 24h or 7d, got %s"
	trailStatement = "This reports configuration and records. It says nothing about whether the trail suffices for any " +
		"rule or regulation."
	trailGapNote = "A quiet station also produces gaps: a gap is a signal to look at (an auditor that was switched off " +
		"shows as one), not proof."
	trailOutOfOrderNote = "A record older than the one before it gets the last time stamp and the original time appended to " +
		"its operation text (matched on the English text \"Out of order, actual:\"; a station with another language " +
		"may word it differently)."
	trailClearNote = "An Invoked record whose slot is Clear or Clear before <time> is a clear of a history (the record's " +
		"target); an empty user means the clear ran with no user in its context."
	trailEmptyNote = "A record with no user name: written with no user in its context, which is not the same as an " +
		"unknown person."
	trailAbsent        = "no %s component answered below Services: the station keeps no record of what it audits or logs in"
	trailSourceAbsent  = "no %s component answered below Services"
	trailDisabledAudit = "enabled is false: the audit trail records nothing. Setting it to false leaves no record in " +
		"AuditHistory (read from the code, not yet run on a station)"
	trailDisabledSecurity = "enabled is false: the security trail records nothing. Disabling it leaves a Changed record in " +
		"AuditHistory and none in SecurityHistory (read from the code, not yet run on a station)"
	trailDefaultDetail = "capacity and full policy are the type default, 500 records and roll: the oldest records are overwritten"
	trailFullStop      = "the history holds its full capacity and its policy is stop: it records nothing more"
	trailWindowDetail  = "the history is full: the records cover this span, newest minus oldest"
	trailReadFailed    = "the %s read failed (%s): its values are null"
	trailCellUnread    = "the %s cell %q was not understood: null"
	trailCut           = "the newest %d of %d records were read: gaps, out-of-order, Clear and empty-user findings cover them only"
	trailCapped        = "%s lists the newest %d of %d"
)
