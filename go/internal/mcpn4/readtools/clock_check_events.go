package readtools

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The events of n4_clock_check: the Log History lines "System clock modified: <n>ms" of the logger
// sys.engine and the audit records Time Synch and UTC Time Synch, newest first. Two bounded history
// reads with fixed queries; a read that fails leaves its half out and says so.

var clockMs = regexp.MustCompile(`System clock modified:\s*(-?\d+)\s*ms`)

// clockEvents returns the events, the status (ok, partial, not_checked) and a note.
func (t *Tools) clockEvents(window string, maxEvents, timeout int) ([]any, string, string, error) {
	params, err := bql.HistoryParams("", window, "")
	if err != nil {
		return nil, "", "", toolError("%s", err.Error())
	}
	var events []*pyjson.Object
	var notes []string
	reads := []struct {
		name  string
		parse func(row *pyjson.Object) *pyjson.Object
		run   func() ([]*pyjson.Object, error)
	}{{"the log history", logEvent, func() ([]*pyjson.Object, error) { return t.clockLogRows(params, timeout) }},
		{"the audit history", auditEvent, func() ([]*pyjson.Object, error) { return t.clockAuditRows(params, timeout) }}}
	failed := 0
	for _, r := range reads {
		rows, err := r.run()
		if err != nil {
			section, fatal := t.sectionError(err)
			if fatal != nil {
				return nil, "", "", fatal
			}
			failed++
			notes = append(notes, fmt.Sprintf("%s could not be read (%s)", r.name, cellText(section, "error")))
			continue
		}
		for _, row := range rows {
			events = append(events, r.parse(row))
		}
	}
	if failed == len(reads) {
		return nil, "not_checked", clockJoin(notes) + ": the events are not checked", nil
	}
	sort.SliceStable(events, func(i, j int) bool { return cellText(events[i], "time") > cellText(events[j], "time") })
	out := make([]any, 0, min(len(events), maxEvents))
	for _, e := range events[:min(len(events), maxEvents)] {
		out = append(out, e)
	}
	if failed > 0 {
		return out, "partial", clockJoin(notes) + ": its events are missing", nil
	}
	return out, "ok", "", nil
}

func clockJoin(n []string) string {
	s := ""
	for i, x := range n {
		if i > 0 {
			s += "; "
		}
		s += x
	}
	return s
}

func (t *Tools) clockLogRows(params string, timeout int) ([]*pyjson.Object, error) {
	id, err := bql.ResolveHistoryId(bql.LogHistoryName, t.Ctx.Session.StationName)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	name, err := bql.LogNameWhere(clockLogger)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	return t.historyRows(id, params, clockLogQuery, name+" and "+clockLogLike, " order by timestamp desc", clockLogFields, timeout)
}

func (t *Tools) clockAuditRows(params string, timeout int) ([]*pyjson.Object, error) {
	id, err := bql.ResolveHistoryId(bql.AuditHistoryName, t.Ctx.Session.StationName)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	return t.historyRows(id, params, bql.AuditRecordsQuery, clockAuditWhere, bql.AuditOrder, bql.AuditRecordFields, timeout)
}

func (t *Tools) historyRows(id, params, query, where, order string, fields []string, timeout int) ([]*pyjson.Object, error) {
	ord, err := bql.ComposeFilteredHistoryOrd(id, params, query, where, order)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	columns, raw, _, _, err := t.fetchHistory(ord, clockMaxEvents, timeout)
	if err != nil {
		return nil, err
	}
	return bql.ByPosition(columns, raw, fields)
}

func logEvent(row *pyjson.Object) *pyjson.Object {
	var ms any
	if m := clockMs.FindStringSubmatch(cellText(row, "message")); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil {
			ms = n
		}
	}
	return obj("source", "log", "time", cellText(row, "timestamp"), "logger", clockLogger, "ms", ms, "message", cellText(row, "message"))
}

func auditEvent(row *pyjson.Object) *pyjson.Object {
	return obj("source", "audit", "time", cellText(row, "timestamp"), "operation", cellText(row, "slot"),
		"old_time", textOrNull(cellText(row, "old_value")), "new_time", textOrNull(cellText(row, "value")), "user", textOrNull(cellText(row, "user")))
}
