package readtools

import (
	"fmt"
	"sort"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The empty window and the counts of the security read of n4_read_audit (#1197).

// securityEmptyWindow sets total_records 0 and the window of a security read that came back empty,
// with a warning only when the answer cannot be trusted. It returns the ms the read took.
func (t *Tools) securityEmptyWindow(out *pyjson.Object, id, params string, timeout int) int {
	asked := msgAuditWholeHistory
	if params != "" {
		asked = params
	}
	oldest, failure, ms := t.auditOldest(id, timeout)
	window := obj("asked", asked, "oldest_record", nil)
	out.Set("total_records", 0)
	out.Set("window", window)
	switch {
	case failure != "":
		out.Set("warning", fmt.Sprintf(msgSecurityOldFail, failure))
	case oldest == "":
		out.Set("warning", msgSecurityEmpty)
	default:
		window.Set("oldest_record", oldest)
		window.Set("summary", fmt.Sprintf(msgSecurityNoRecord, asked, oldest))
		if start, ok := askedStart(params); ok {
			if at, ok := bql.ParseAbsTime(oldest); ok && start.Before(at) {
				out.Set("warning", fmt.Sprintf(msgSecurityBefore, startText(params), oldest))
			}
		}
	}
	return ms
}

// securityCounts adds the failed logins per user and the time-outs of the window (the user and
// period filters, not the operation filter). skip answers them 0 without a request: the rows
// query of the whole window came back empty.
func (t *Tools) securityCounts(out *pyjson.Object, id, params, user string, skip bool, timeout int) (int, error) {
	userCond := ""
	if user != "" {
		userCond, _ = bql.SecurityUserWhere(user)
	}
	if skip {
		out.Set("failures_by_user", list(nil))
		out.Set("failures_total", 0)
		out.Set("timeouts", 0)
		return 0, nil
	}
	ms, err := t.securityFailures(out, id, params, joinWhere(bql.SecurityFailureWhere, userCond), timeout)
	if err != nil {
		return 0, err
	}
	timeouts, note, countMs := t.countFixedWhere(id, params, joinWhere(bql.SecurityTimeoutWhere, userCond), timeout)
	out.Set("timeouts", timeouts)
	if note != "" {
		out.Set("timeouts_note", note)
	}
	return ms + countMs, nil
}

// securityFailures sets failures_by_user (most failures first, then by name), failures_total and,
// when it applies, failures_note; an AuthError fails the call, any other failed read is a null.
func (t *Tools) securityFailures(out *pyjson.Object, id, params, where string, timeout int) (int, error) {
	ord, err := bql.ComposeFilteredHistoryOrd(id, params, bql.SecurityFailuresQuery, where, bql.AuditOrder)
	var keyed []*pyjson.Object
	var cut bool
	var ms int
	if err == nil {
		var columns []string
		var rows []*pyjson.Object
		if columns, rows, cut, ms, err = t.fetchHistory(ord, securityFailureCap, timeout); err == nil {
			keyed, err = bql.ByPosition(columns, rows, []string{"user"})
		}
	}
	if err != nil {
		if failsCall(err) {
			return 0, err
		}
		out.Set("failures_by_user", nil)
		out.Set("failures_total", nil)
		out.Set("failures_note", fmt.Sprintf(msgFailuresUnread, err.Error()))
		return ms, nil
	}
	out.Set("failures_by_user", list(countByUser(keyed)))
	out.Set("failures_total", len(keyed))
	if cut {
		out.Set("failures_note", fmt.Sprintf(msgFailuresCut, securityFailureCap))
	}
	return ms, nil
}

// joinWhere is a and b, either may be empty.
func joinWhere(a, b string) string {
	if a == "" || b == "" {
		return a + b
	}
	return a + " and " + b
}

// countByUser is the users of rows with how many times each appears, most first, then by name.
func countByUser(rows []*pyjson.Object) []*pyjson.Object {
	counts, names := map[string]int{}, []string{}
	for _, row := range rows {
		u := cell(row, "user")
		if counts[u] == 0 {
			names = append(names, u)
		}
		counts[u]++
	}
	sort.SliceStable(names, func(i, j int) bool {
		if counts[names[i]] != counts[names[j]] {
			return counts[names[i]] > counts[names[j]]
		}
		return names[i] < names[j]
	})
	out := make([]*pyjson.Object, len(names))
	for i, n := range names {
		out[i] = obj("user", n, "failures", counts[n])
	}
	return out
}
