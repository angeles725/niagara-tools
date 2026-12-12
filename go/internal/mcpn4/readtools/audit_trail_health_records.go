package readtools

import (
	"fmt"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The records side of n4_audit_trail_health: the count of one history, its newest records and
// what they show (a gap, an out-of-order record, a Clear, a record with no user).

// trailRec is one record read: its time (zero when unreadable) and its text columns.
type trailRec struct {
	at                          time.Time
	text                        string
	operation, user, slot, targ string
}

// readHistory reads one source's history and sets the findings of its records; the returned
// object is the source's history entry, every value the station did not give null with a note.
func (r *trailRun) readHistory(spec trailSpec, cfg trailCfg) (*pyjson.Object, error) {
	id, err := bql.ResolveHistoryId(spec.history, r.station)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	hist := obj("id", id, "records", nil, "oldest", nil, "newest", nil, "records_read", 0, "full", nil, "window", nil)
	var notes []string
	count, countNote, ms := r.t.countHistory(id, "", r.timeout)
	r.ms += ms
	if count == nil {
		notes = append(notes, "count: "+countNote)
	}
	hist.Set("records", count)
	ord, err := bql.ComposeFilteredHistoryOrd(id, "", spec.columns, "", trailOrder)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	columns, raw, cut, ms, err := r.t.fetchHistory(ord, trailMaxRecords, r.timeout)
	r.ms += ms
	var rows []*pyjson.Object
	if err == nil {
		rows, err = bql.ByPosition(columns, raw, spec.fields)
	}
	if err != nil {
		if _, fatal := r.t.sectionError(err); fatal != nil {
			return nil, fatal
		}
		notes = append(notes, "records: "+err.Error())
		hist.Set("note", strings.Join(notes, "; "))
		return hist, nil
	}
	recs := trailRecords(rows)
	r.rows += len(recs)
	hist.Set("records_read", len(recs))
	if n, ok := count.(int); ok && n > len(recs) {
		cut = true
	}
	oldest, newest := r.bounds(id, recs, cut, hist, &notes)
	if cut {
		total := len(recs)
		if n, ok := count.(int); ok {
			total = n
		}
		r.notes = append(r.notes, fmt.Sprintf(spec.history+": "+trailCut, len(recs), total))
	}
	r.windowFinding(spec, cfg, count, oldest, newest, hist)
	r.scan(spec, recs)
	if len(notes) > 0 {
		hist.Set("note", strings.Join(notes, "; "))
	}
	return hist, nil
}

// trailRecords keys the rows into records, newest first as read.
func trailRecords(rows []*pyjson.Object) []trailRec {
	out := make([]trailRec, 0, len(rows))
	for _, row := range rows {
		rec := trailRec{text: strings.TrimSpace(cellText(row, "timestamp")), operation: cellText(row, "operation"),
			user: strings.TrimSpace(cellText(row, "user")), slot: cellText(row, "slot"), targ: cellText(row, "target")}
		rec.at, _ = bql.ParseAbsTime(rec.text)
		out = append(out, rec)
	}
	return out
}

// bounds sets oldest and newest on hist: the ends of the records read, and when the read was cut
// the oldest from its own read.
func (r *trailRun) bounds(id string, recs []trailRec, cut bool, hist *pyjson.Object, notes *[]string) (oldest, newest time.Time) {
	if len(recs) == 0 {
		return
	}
	newest, oldest = recs[0].at, recs[len(recs)-1].at
	hist.Set("newest", bql.IsoOrNull(recs[0].text))
	hist.Set("oldest", bql.IsoOrNull(recs[len(recs)-1].text))
	if !cut {
		return
	}
	ord, err := bql.ComposeHistoryOrd(id, "", trailOldest)
	if err == nil {
		var rows []*pyjson.Object
		var columns []string
		var raw []*pyjson.Object
		columns, raw, _, _, err = r.t.fetchHistory(ord, 1, r.timeout)
		if err == nil {
			rows, err = bql.ByPosition(columns, raw, []string{"timestamp"})
		}
		if err == nil && len(rows) == 1 {
			text := strings.TrimSpace(cellText(rows[0], "timestamp"))
			oldest, _ = bql.ParseAbsTime(text)
			hist.Set("oldest", bql.IsoOrNull(text))
			return
		}
	}
	oldest = time.Time{}
	hist.Set("oldest", nil)
	*notes = append(*notes, "oldest record could not be read")
	return
}

// windowFinding sets full and window: when the count equals the capacity (by record count) the
// history is full, and with the roll policy the span newest minus oldest is what it really covers.
func (r *trailRun) windowFinding(spec trailSpec, cfg trailCfg, count any, oldest, newest time.Time, hist *pyjson.Object) {
	n, ok := count.(int)
	if !ok || !cfg.capOK || cfg.cap.RestrictBy != bql.CapacityRecords {
		return
	}
	full := int64(n) >= cfg.cap.Max
	hist.Set("full", full)
	switch {
	case !full:
	case cfg.policy == "stop":
		r.findings = append(r.findings, obj("source", spec.name, "finding", "full_policy_stop", "detail", trailFullStop))
	case cfg.policy == "roll" && !oldest.IsZero() && !newest.IsZero():
		w := spanText(newest.Sub(oldest))
		hist.Set("window", w)
		r.findings = append(r.findings, obj("source", spec.name, "finding", "window", "detail", trailWindowDetail,
			"window", w, "oldest", lookup(hist, "oldest"), "newest", lookup(hist, "newest")))
	}
}

// scan lists, newest first, the gaps, out-of-order records, Clear records and records with no user.
func (r *trailRun) scan(spec trailSpec, recs []trailRec) {
	add := func(list string, item *pyjson.Object) { r.lists[list] = append(r.lists[list], item) }
	for i, rec := range recs {
		if i+1 < len(recs) && !rec.at.IsZero() && !recs[i+1].at.IsZero() && rec.at.Sub(recs[i+1].at) > r.gap {
			add("gaps", obj("source", spec.history, "from", bql.IsoOrNull(recs[i+1].text), "to", bql.IsoOrNull(rec.text),
				"gap", spanText(rec.at.Sub(recs[i+1].at))))
		}
		if strings.Contains(strings.ToLower(rec.operation), "out of order, actual") {
			add("out_of_order", obj("source", spec.history, "timestamp", bql.IsoOrNull(rec.text), "operation", rec.operation))
		}
		if spec.service && rec.operation == "Invoked" && (rec.slot == "Clear" || strings.HasPrefix(rec.slot, "Clear before")) {
			add("clear_records", obj("source", spec.history, "timestamp", bql.IsoOrNull(rec.text), "slot", rec.slot,
				"target", rec.targ, "user", nilIfEmpty(rec.user)))
		}
		if rec.user == "" {
			add("empty_user", obj("source", spec.history, "timestamp", bql.IsoOrNull(rec.text), "operation", rec.operation))
		}
	}
}
