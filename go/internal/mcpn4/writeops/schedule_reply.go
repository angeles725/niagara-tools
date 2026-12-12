package writeops

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// replyKeys are the keys the executing reply of the plan adds at its top level (plan.Planned.ReplyKeys).
func replyKeys(p *plan.Planned) *pyjson.Object {
	if p.ReplyKeys == nil {
		p.ReplyKeys = pyjson.NewObject()
	}
	return p.ReplyKeys
}

// replyNotes adds notes to the executing reply's "notes" list, after any it holds.
func replyNotes(p *plan.Planned, notes ...string) {
	if len(notes) == 0 {
		return
	}
	keys := replyKeys(p)
	list, _ := get(keys, "notes").([]any)
	for _, n := range notes {
		list = append(list, n)
	}
	keys.Set("notes", list)
}

// addNotes adds notes to the plan (shown by the dry run, part of what the token authorizes) and
// to the executing reply.
func addNotes(p *plan.Planned, notes ...string) {
	for _, n := range notes {
		p.Notes = append(p.Notes, n)
	}
	replyNotes(p, notes...)
}
