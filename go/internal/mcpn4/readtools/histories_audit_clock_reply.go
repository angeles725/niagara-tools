package readtools

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The reply side of the clock findings (histories_audit_clock.go).

// blockedByClock is the item of an extension in the out-of-order fault: the stamp the text names
// (time, null with time_text when it does not read as a time) and, computed, when it appends again.
func blockedByClock(e histExt) *pyjson.Object {
	out := obj("history_id", nilIfEmpty(e.id), "ext", e.path, "status", nilIfEmpty(e.status), "time", nil,
		"time_text", nil, "blocked_until", nil, "blocked_until_basis", nil)
	m := haClockStamp.FindStringSubmatch(e.fault)
	if m == nil {
		return out
	}
	at, ok := bql.ParseAbsTime(m[1])
	if !ok {
		out.Set("time_text", m[1])
		return out
	}
	out.Set("time", m[1])
	cov, every, known := isCov(e)
	switch {
	case !known:
	case cov:
		out.Set("blocked_until", at.Format("2006-01-02T15:04:05.000Z07:00"))
		out.Set("blocked_until_basis", haClockUntilCov)
	default:
		out.Set("blocked_until", at.Add(every/2).Format("2006-01-02T15:04:05.000Z07:00"))
		out.Set("blocked_until_basis", haClockUntilBasis)
	}
	return out
}

// clockReply adds the two lists, their counts and the note to the reply: null with a not_checked
// note (and no count) for a list that could not be checked.
func (r *haRun) clockReply(out, counts *pyjson.Object) {
	c := &r.clock
	out.Set("future_margin", c.marginText)
	if !c.read {
		why := haClockNoColumnsWhy
		if r.storage.toleranceRefused {
			why = haClockRefusedWhy
		}
		note := fmt.Sprintf(haClockNoColumns, why)
		for _, k := range []string{"blocked_by_clock", "future_last_record"} {
			out.Set(k, nil)
			out.Set(k+"_note", note)
		}
		return
	}
	out.Set("blocked_by_clock", list(haCapped(c.blocked)))
	counts.Set("blocked_by_clock", len(c.blocked))
	if c.futureWhy != "" {
		out.Set("future_last_record", nil)
		out.Set("future_last_record_note", c.futureWhy)
	} else {
		out.Set("future_last_record", list(haCapped(c.future)))
		counts.Set("future_last_record", len(c.future))
	}
	if len(c.blocked) > 0 || len(c.future) > 0 {
		out.Set("clock_note", haClockNote)
	}
}
