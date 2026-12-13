package readtools

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The reads of n4_unaudited_sources: one BQL per type of a group, the special events of the schedules
// that clean up, and one link scan whose target slots are looked up in the type registry.

const (
	unsMaxLoads  = 200
	unsLinkDepth = 3
	unsNoEvents  = "the special events were not read: %s"
	unsLoadCut   = "the special events of %d schedule(s) beyond the first %d were not read, so they are not listed"
	unsNoAction  = "a link whose target slot no type declares is not known to be an action"
)

// unsGroup reads every type of g; a type the station refuses is not_checked and named, the others
// are still counted (status partial), and a group none of whose types was read is not_checked.
func (t *Tools) unsGroup(scope string, g unsGroup, limit int) (*pyjson.Object, error) {
	u, err := t.typedUnion(scope, g.types, g.slots...)
	if err != nil {
		return nil, err
	}
	if u.all(g.types) {
		return obj("status", notChecked, "reason", u.reason, "count", nil, "not_checked_types", u.failed), nil
	}
	var items []*pyjson.Object
	for _, row := range u.rows {
		if g.keep == nil || g.keep(row) {
			items = append(items, obj("ord", "station:|"+cellText(row, "slotPath"), "type", cellText(row, "type"), "fact", g.fact))
		}
	}
	var note any
	if g.name == "schedules_cleanup" {
		if items, note, err = t.unsWithEvents(items); err != nil {
			return nil, err
		}
	}
	out := itemGroup(items, limit, u.cut)
	if len(u.failed) > 0 {
		out.Set("status", "partial")
		out.Set("not_checked_types", u.failed)
		out.Set("reason", u.reason)
	}
	if note != nil {
		out.Set("note", note)
	}
	return out, nil
}

// unsWithEvents keeps the schedules that hold a special event: the cleanup removes only those. A
// schedule that cannot be loaded is kept with the reason; the loads stop at unsMaxLoads, and the rest are
// counted in the note and not listed.
func (t *Tools) unsWithEvents(items []*pyjson.Object) ([]*pyjson.Object, any, error) {
	var kept []*pyjson.Object
	for i, it := range items {
		if i == unsMaxLoads {
			return kept, fmt.Sprintf(unsLoadCut, len(items)-i, unsMaxLoads), nil
		}
		nodes, _, err := t.timedLoad(pyjson.Str(lookup(it, "ord")), 3)
		if err != nil {
			section, fatal := t.sectionError(err)
			if fatal != nil {
				return nil, nil, fatal
			}
			it.Set("fact", fmt.Sprintf(unsNoEvents, pyjson.Str(lookup(section, "error"))))
			kept = append(kept, it)
			continue
		}
		if box.Children(nodes, "schedule/specialEvents").Len() > 0 {
			kept = append(kept, it)
		}
	}
	return kept, nil, nil
}

// unsLinks lists the links whose target slot is an action: the target component's type declares the slot
// with kind action ("a"). A link whose slot no type declares cannot be told apart from a dynamic
// property: it is counted in unjudged, never listed.
func (t *Tools) unsLinks(scope string, limit int) (*pyjson.Object, error) {
	nodes, links, err := t.scanOrd(scope, unsLinkDepth)
	if err != nil {
		return t.failed(err)
	}
	judge := t.newLinkTargets(nodes)
	if judge.contracts == nil {
		return notCheckedSection("this client cannot read the type registry"), nil
	}
	var items []*pyjson.Object
	unjudged := 0
	for _, l := range links {
		action, known := judge.isAction(l)
		switch {
		case !known:
			unjudged++
		case action:
			var source any
			if p, ok := l.sourcePath.(string); ok {
				source = "station:|slot:" + p
			}
			items = append(items, obj("ord", "station:|slot:"+l.targetPath, "slot", l.targetSlot, "link", l.linkName,
				"source", source, "source_ord", l.sourceOrd, "fact", "a link writes this action: it runs with no user in the context"))
		}
	}
	out := itemGroup(items, limit, false)
	out.Set("links_read", len(links))
	out.Set("unjudged", unjudged)
	out.Set("note", fmt.Sprintf("links are read %d level(s) below the base; %s (counted in unjudged)", unsLinkDepth, unsNoAction))
	return out, nil
}
