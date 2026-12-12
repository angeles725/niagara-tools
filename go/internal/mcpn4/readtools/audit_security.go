package readtools

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_read_audit with history="security" (#1197): the records of /<station>/SecurityHistory, which
// is where logins, failed logins, time-outs and changes to security slots are written and the
// AuditHistory is not. Read-only, fixed queries; every filter value is checked on its decoded
// form before any request. The columns are those of BSecurityAuditRecord (research corpus
// 4.14.0.162), not yet read on a live station.

// securityFields name the security record columns by position.
var securityFields = []string{"timestamp", "operation", "user", "message"}

// securityFailureCap is the most failed-login records read for the per-user count.
const securityFailureCap = 5000

// Messages of the security read, as data.
const (
	msgSecurityNote = "SecurityHistory keeps 500 records and rolls by default, so older logins and failures may be gone; " +
		"its records carry no signature or hash. Column names are from the 4.14.0.162 code, not yet read on a live station"
	msgSecurityUnread = "the security history %s could not be read: %s. The station writes it only while " +
		"Config/Services/AuditHistoryService/SecurityAuditHistorySource exists and is enabled; no record is returned"
	msgSecurityNoArg    = "%s names a column of the AuditHistory: history=\"security\" filters by user, operation and period only"
	msgSecurityAuditOp  = "operation %q is written to SecurityHistory only: ask for it with history=\"security\""
	msgFailuresCut      = "the failed-login count covers the newest %d records of the window"
	msgFailuresUnread   = "the failed logins could not be read (%s): the count is null"
	msgSecurityBefore   = "the window asked starts at %s, before the oldest record SecurityHistory still holds (%s): older records may have been rolled out, so this empty answer does not show there was none"
	msgSecurityOldFail  = "no record matches, but the oldest security record could not be read (%s): the reply cannot say how far back the history reaches"
	msgSecurityNoRecord = "no record matches this filter in %s; SecurityHistory reaches back to %s"
	msgSecurityEmpty    = "no record matches and SecurityHistory holds no record at all"
)

// securityRead is n4_read_audit for history="security".
func (t *Tools) securityRead(args *pyjson.Object) (*pyjson.Object, error) {
	for _, k := range []string{"target", "target_glob", "slot"} {
		if strArg(args, k, "") != "" {
			return nil, toolError(msgSecurityNoArg, k)
		}
	}
	user, operation := strArg(args, "user", ""), strArg(args, "operation", "")
	where, err := bql.SecurityWhere(user, operation)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	period := strArg(args, "period", "")
	params, err := bql.HistoryParams(period, strArg(args, "start", ""), strArg(args, "end", ""))
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	id, err := bql.ResolveHistoryId(bql.SecurityHistoryName, t.Ctx.Session.StationName)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	ord, err := bql.ComposeFilteredHistoryOrd(id, params, bql.SecurityRecordsQuery, where, bql.AuditOrder)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	timeout := intArg(args, "timeout_s", auditDefaultTimeout)
	columns, rows, truncated, ms, err := t.fetchHistory(ord, intArg(args, "limit", auditDefaultLimit), timeout)
	var keyed []*pyjson.Object
	if err == nil {
		keyed, err = bql.ByPosition(columns, rows, securityFields)
	}
	out := obj("history_id", id, "history", "security", "where", where)
	if err != nil {
		if e := unreadable(id, err); e == err {
			return nil, err
		}
		return t.securityUnread(out, id, err), nil
	}
	for _, row := range keyed {
		row.Set("timestamp", bql.IsoOrNull(cell(row, "timestamp")))
	}
	for _, k := range []string{"period", "start", "end"} {
		if v, ok := args.Get(k); ok {
			out.Set(k, v)
		}
	}
	if params != "" && period == "" {
		out.Set("range", params)
	}
	out.Set("rows", list(keyed))
	out.Set("row_count", len(rows))
	out.Set("order", "newest_first")
	out.Set("truncated", truncated)
	if len(rows) == 0 {
		ms += t.securityEmptyWindow(out, id, params, timeout)
	} else {
		total, note, countMs := t.countHistoryWhere(id, params, where, timeout)
		out.Set("total_records", total)
		if note != "" {
			out.Set("total_records_note", note)
		}
		ms += countMs
	}
	countsMs, err := t.securityCounts(out, id, params, user, len(rows) == 0 && operation == "", timeout)
	if err != nil {
		return nil, err
	}
	ms += countsMs
	out.Set("note", msgSecurityNote)
	out.Set("elapsed_ms", ms)
	return out, nil
}

// securityUnread is the reply of a station whose SecurityHistory could not be read: no record,
// null counts and a note, not an error.
func (t *Tools) securityUnread(out *pyjson.Object, id string, err error) *pyjson.Object {
	out.Set("rows", list(nil))
	out.Set("row_count", 0)
	out.Set("order", "newest_first")
	out.Set("truncated", false)
	out.Set("total_records", nil)
	out.Set("failures_by_user", nil)
	out.Set("failures_total", nil)
	out.Set("timeouts", nil)
	out.Set("note", fmt.Sprintf(msgSecurityUnread, id, err.Error()))
	return out
}
