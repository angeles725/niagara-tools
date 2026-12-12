package writeops

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// staleNote is what the check says about itself: it compares what the station holds now with
// what the caller read, and the station makes that and the write two steps.
const staleNote = "expect_last_modified narrows the window and does not close it: the station makes the check and " +
	"the write two steps, and a change made by a path that does not move lastModified is not seen"

// staleGuard is the optional expect_last_modified check of n4_set_schedule: the schedule's
// lastModified, as the plan has just loaded it (so at the dry run and again at the execution,
// before the first set), must equal the string n4_read_schedule returned. A different value is
// refused as stale_schedule naming both, before any token or journal entry exists. The dry run
// shows the same verdict. A trigger schedule is not a control schedule and has no such slot.
func staleGuard(s *scheduleState, args *pyjson.Object, p *plan.Planned) error {
	raw, given := args.Get("expect_last_modified")
	if !given {
		return nil
	}
	want, ok := raw.(string)
	if !ok || want == "" {
		return plan.ToolError("expect_last_modified: must be the string n4_read_schedule returned as last_modified")
	}
	if s.kind.Times {
		return plan.ToolError("expect_last_modified: a trigger schedule is not a control schedule and has no lastModified " +
			"slot, so the check cannot apply; leave it out")
	}
	current, _ := get(s.model, "last_modified").(string)
	if current != want {
		shown := pyjson.StrRepr(current)
		if current == "" {
			shown = "null"
		}
		return plan.ToolError("stale_schedule: " + str(args, "ord") + " changed since it was read: expected last_modified " +
			pyjson.StrRepr(want) + ", the station holds " + shown + " now; nothing was sent. Read it again and redo the edit")
	}
	check := obj("expected", want, "current", current, "match", true, "note", staleNote)
	p.Preview = obj("expect_last_modified", check) // volatile: shown by the dry run, never hashed
	replyKeys(p).Set("expect_last_modified", check)
	addNotes(p, staleNote)
	return nil
}
