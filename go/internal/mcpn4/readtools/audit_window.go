package readtools

import (
	"fmt"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The empty reply of n4_read_audit (#1213): a valid filter that matches nothing answers "no
// record" bounded by the window asked and the oldest record the audit history still holds. The
// rows query that came back empty is the evidence; a count over an empty result fails on some
// stations and is not asked.

// auditOldestQuery reads the timestamp of the oldest record, over the whole history.
const auditOldestQuery = "select timestamp.encodeToString order by timestamp asc"

// Messages of the empty audit reply, as data.
const (
	msgAuditWholeHistory = "the whole history"
	msgAuditNoRecord     = "no record matches this filter in %s; the audit history reaches back to %s"
	msgAuditBeforeOldest = "the window asked starts at %s, before the oldest record the audit history still holds (%s): " +
		"older changes may have been rolled out, so this empty list does not show that nobody changed it"
	msgAuditOldestFailed = "no record matches, but the oldest audit record could not be read (%s): " +
		"the reply cannot say how far back the history reaches"
	msgAuditHistoryEmpty = "no record matches and the audit history holds no record at all: the station writes it only " +
		"while Config/Services/AuditHistoryService is enabled"
)

// auditEmptyWindow sets total_records 0 and the "window" of an audit read whose rows query
// succeeded with no rows, and a "warning" only for what can be wrong: the oldest record could
// not be read, the history is empty, or the window starts before its oldest record.
func (t *Tools) auditEmptyWindow(out *pyjson.Object, id, params string, timeout int) int {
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
		out.Set("warning", fmt.Sprintf(msgAuditOldestFailed, failure))
	case oldest == "":
		out.Set("warning", msgAuditHistoryEmpty)
	default:
		window.Set("oldest_record", oldest)
		window.Set("summary", fmt.Sprintf(msgAuditNoRecord, asked, oldest))
		if start, ok := askedStart(params); ok {
			if at, ok := bql.ParseAbsTime(oldest); ok && start.Before(at) {
				out.Set("warning", fmt.Sprintf(msgAuditBeforeOldest, startText(params), oldest))
			}
		}
	}
	return ms
}

// auditOldest is the timestamp of the oldest audit record ("" for an empty history), or the
// reason it could not be read.
func (t *Tools) auditOldest(id string, timeout int) (oldest, failure string, ms int) {
	ord, err := bql.ComposeHistoryOrd(id, "", auditOldestQuery)
	if err != nil {
		return "", err.Error(), 0
	}
	columns, rows, _, ms, err := t.fetchHistory(ord, 1, timeout)
	if err != nil {
		return "", err.Error(), ms
	}
	keyed, err := bql.ByPosition(columns, rows, []string{"timestamp"})
	if err != nil {
		return "", err.Error(), ms
	}
	if len(keyed) == 0 {
		return "", "", ms
	}
	text, _ := bql.IsoOrNull(cell(keyed[0], "timestamp")).(string)
	return text, "", ms
}

// startText is the "start=" bound of params ("" when it has none).
func startText(params string) string {
	for _, part := range strings.Split(params, ";") {
		if v, ok := strings.CutPrefix(part, "start="); ok {
			return v
		}
	}
	return ""
}

// askedStart is the instant the asked window begins, when params fixes it: a start bound, or the
// period last24Hours. Calendar periods (today, lastWeek...) begin in the station's zone, which
// is unknown here, so they give no start and no warning.
func askedStart(params string) (time.Time, bool) {
	if params == "period=last24Hours" {
		return bql.Now().Add(-24 * time.Hour), true
	}
	if v := startText(params); v != "" {
		return bql.ParseAbsTime(v)
	}
	return time.Time{}, false
}
