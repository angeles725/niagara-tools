package readtools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_log_summary (#1195): the station log as counts: records per severity and the busiest
// loggers of LogHistory over a window, in one read-only call. Fixed BQL reads only (no plan, no
// token, nothing journaled), every caller value checked before any request. It returns no message
// text unless messages_of names one logger, and raises no warning: no source gives a threshold.

// LogSummary is n4_log_summary.
func (t *Tools) LogSummary(args *pyjson.Object) (*pyjson.Object, error) {
	window := strArg(args, "window", logDefaultWindow)
	if _, ok := bql.ParseSpan(window); !ok {
		return nil, toolError(logBadWindow, pyjson.StrRepr(window))
	}
	params, err := bql.HistoryParams("", window, "")
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	messagesOf, where := strArg(args, "messages_of", ""), ""
	if _, ok := args.Get("messages_of"); ok {
		if where, err = bql.LogNameWhere(messagesOf); err != nil {
			return nil, toolError("%s", err.Error())
		}
	}
	id, err := bql.ResolveHistoryId(bql.LogHistoryName, t.Ctx.Session.StationName)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	timeout := intArg(args, "timeout_s", 60)
	out := obj("history_id", id, "window", window)
	svc, ms, note, err := t.logService(timeout)
	if err != nil {
		return nil, err
	}
	out.Set("service", svc.reply)
	if svc.absent {
		t.logNoRead(out, svc, ms)
		t.recordRead("n4_log_summary", "", args, 0)
		return out, nil
	}
	maxRecords := intArg(args, "max_records", logDefaultRecords)
	ord, err := bql.ComposeHistoryOrd(id, params, bql.LogRecordsQuery)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	columns, raw, cut, readMs, err := t.fetchHistory(ord, maxRecords, timeout)
	if err != nil {
		return nil, unreadable(id, err)
	}
	rows, err := bql.ByPosition(columns, raw, []string{"severity", "logger", "time"})
	if err != nil {
		return nil, unreadable(id, err)
	}
	counts := newLogCounts()
	for _, row := range rows {
		counts.add(row)
	}
	out.Set("severity_counts", perLevel(counts.by, counts.other))
	if len(counts.unknown) > 0 {
		out.Set("other_severity_values", strs(counts.unknown))
	}
	out.Set("loggers", counts.top(intArg(args, "top", logDefaultTop)))
	out.Set("records_read", len(rows))
	out.Set("truncated", cut)
	total := any(len(rows))
	var totalText string // read only when the table was cut
	if cut {
		var countNote string
		var countMs int
		total, countNote, countMs = t.countHistory(id, params, timeout)
		readMs += countMs
		totalText = "an unknown number"
		if n, ok := total.(int); ok {
			totalText = strconv.Itoa(n)
		}
		if countNote != "" {
			out.Set("total_records_note", countNote)
		}
		note = append(note, fmt.Sprintf(logNoteCut, len(rows), totalText))
	}
	out.Set("total_records", total)
	if len(rows) == 0 {
		note = append(note, logNoteEmpty)
	}
	if where != "" {
		msgs, msgMs, err := t.logMessages(id, params, where, messagesOf, args, timeout)
		if err != nil {
			return nil, err
		}
		out.Set("messages", msgs)
		readMs += msgMs
	}
	out.Set("note", strings.Join(append(note, logNoteNoWarning, logNoteNoText), " "))
	out.Set("elapsed_ms", ms+readMs)
	t.recordRead("n4_log_summary", "", args, len(rows))
	return out, nil
}

// logNoRead fills the reply of a station without the service: null counts and the note.
func (t *Tools) logNoRead(out *pyjson.Object, svc logSvc, ms int) {
	for _, k := range []string{"severity_counts", "loggers", "total_records", "records_read", "truncated"} {
		out.Set(k, nil)
	}
	out.Set("note", logNoteAbsent)
	out.Set("elapsed_ms", ms)
}
