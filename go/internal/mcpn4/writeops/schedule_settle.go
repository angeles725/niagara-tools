package writeops

import (
	"math"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/schedule"
)

const (
	defaultSettle = 10.0 // seconds a write waits for the schedule to recalculate
	maxSettle     = 30.0
	settleGap     = 250 * time.Millisecond // between two polls
	pollDepth     = 2                      // reaches out/value and nextValue/value
)

// A var so the poll stays testable: the clock and the sleep between two polls.
var (
	settleNow   = time.Now
	settleSleep = time.Sleep
)

// readingNote is what out_after is: a reading of the station, not what the rule must give.
const readingNote = "out_after is a reading of the schedule after the write, not a proof of the rule's result"

// settleSeconds is the settle_seconds argument: 0 to 30, default 10.
func settleSeconds(args *pyjson.Object) (float64, bool) {
	raw, given := args.Get("settle_seconds")
	if !given {
		return defaultSettle, true
	}
	n, ok := raw.(pyjson.Number)
	if !ok {
		return 0, false
	}
	f, err := n.Float64()
	return f, err == nil && f >= 0 && f <= maxSettle && !math.IsNaN(f)
}

// settleGuard checks settle_seconds at the plan, keeps lastModified as the plan found it (the
// write must leave a later one: reply key last_modified_before) and, when allow_expired adds an
// event the station's own cleanup will delete, says so.
func settleGuard(s *scheduleState, args *pyjson.Object, p *plan.Planned) error {
	if _, ok := settleSeconds(args); !ok {
		return plan.ToolError("settle_seconds: must be a number from 0 to 30 (seconds to wait for the schedule to settle after the write; default 10)")
	}
	replyKeys(p).Set("last_modified_before", get(s.model, "last_modified"))
	if names := expiredAdded(args); len(names) > 0 && cleanupOn(s) {
		addNotes(p, "allow_expired adds "+joinQuoted(names)+", which ended before today: cleanupExpiredEvents is true, so the "+
			"station is expected to delete it right after the write, with no audit record; the read-back then says "+
			"removed_by_cleanup instead of a mismatch")
	}
	return nil
}

// settleReply polls what the schedule outputs after the write and puts out_after (the five
// values: last_modified, out, out_source, next_time, next_value) and settled in the reply. The
// first reading is the read-back's own; each poll is one read of the schedule, taken after a
// gap, until the station's lastModified is later than the plan found it and two consecutive
// readings agree, or settle_seconds have passed. A schedule that is merely slow is settled
// false with its last reading, never a failure. A trigger schedule has no output.
func settleReply(c plan.Client, args *pyjson.Object, p *plan.Planned, s *scheduleState) {
	keys := replyKeys(p)
	if s.kind.ValueType == "" {
		keys.Set("out_after", nil)
		keys.Set("settled", nil)
		return
	}
	seconds, _ := settleSeconds(args)
	last, settled := schedule.Reading(s.model), false
	before, _ := get(keys, "last_modified_before").(string)
	deadline := settleNow().Add(time.Duration(seconds * float64(time.Second)))
	for polls := int(seconds * float64(time.Second) / float64(settleGap)); polls > 0 && settleNow().Before(deadline); polls-- {
		settleSleep(settleGap)
		nodes, err := c.LoadTree(str(args, "ord"), pollDepth, box.LoadOptions{})
		if err != nil {
			replyNotes(p, "settle: a poll could not read the schedule ("+err.Error()+"); out_after is the last reading")
			break
		}
		model, err := schedule.ReadOutputs(nodes, s.def)
		if err != nil {
			replyNotes(p, "settle: a poll could not decode the schedule ("+err.Error()+"); out_after is the last reading")
			break
		}
		reading := schedule.Reading(model)
		agree := canonicalText(reading) == canonicalText(last)
		last = reading
		if agree && movedSince(before, get(reading, "last_modified")) {
			settled = true
			break
		}
	}
	keys.Set("out_after", last)
	keys.Set("settled", settled)
	replyNotes(p, readingNote)
}

// movedSince is whether lastModified is later than before (both as the station encodes them); a
// before the plan could not read leaves any lastModified as fresh.
func movedSince(before string, now any) bool {
	text, ok := now.(string)
	if !ok {
		return false
	}
	const layout = "2006-01-02T15:04:05.000Z07:00"
	was, err := time.Parse(layout, before)
	if err != nil {
		return true
	}
	at, err := time.Parse(layout, text)
	return err == nil && at.After(was)
}

func canonicalText(v any) string {
	b, _ := pyjson.Marshal(v, pyjson.Canonical)
	return string(b)
}
