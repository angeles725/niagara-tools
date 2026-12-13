package readtools

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The reads of n4_totalizer_audit: the totalizers of each type by BQL and one load each, and the history
// extensions of the points the totalizers feed.

// totItem is one totalizer as read.
type totItem struct {
	path, kind string
	view       *pyjson.Object
	flags      *string // the invalid flags text, nil when the station did not answer
	reset      *string // the reset time text, nil when the station did not answer
}

// totHistory is one history extension of a point a totalizer feeds.
type totHistory struct {
	ord, totalizer, point, slot string
	facets                      string
	rollover                    any // true, false, or nil when its facets were not read
}

// totRun is one audit.
type totRun struct {
	t        *Tools
	limit    int
	items    []*totItem
	byPath   map[string]*totItem
	hist     []totHistory
	findings []*pyjson.Object
}

// firstSlot is the value of the first of names the load of an extension holds, and the name found.
func firstSlot(kids *pyjson.Object, names []string) (string, bool) {
	for _, name := range names {
		if box.Node(kids, name) != nil {
			return valueText(box.ChildValue(kids, name, nil)), true
		}
	}
	return "", false
}

// read is the view of one kind: its count and the first limit totalizers with their slots, or not_checked.
func (r *totRun) read(scope string, k totKind) (*pyjson.Object, error) {
	u, err := r.t.typedUnion(scope, []string{k.typ})
	if err != nil {
		return nil, err
	}
	if u.all([]string{k.typ}) {
		return obj("status", notChecked, "reason", u.reason, "count", nil, "type", k.typ), nil
	}
	var shown []*pyjson.Object
	for i, row := range u.rows {
		it := &totItem{path: strings.TrimPrefix(cellText(row, "slotPath"), "slot:"), kind: k.name}
		r.items, r.byPath[it.path] = append(r.items, it), it
		if i >= r.limit {
			continue
		}
		view, err := r.load(it, k)
		if err != nil {
			return nil, err
		}
		it.view = view
		shown = append(shown, view)
	}
	out := obj("status", "ok", "count", len(u.rows), "items", list(shown), "more", len(u.rows) > r.limit, "type", k.typ)
	if u.cut {
		out.Set("truncated", true)
	}
	return out, nil
}

// load reads one totalizer's slots; a slot not answered is null with a note.
func (r *totRun) load(it *totItem, k totKind) (*pyjson.Object, error) {
	view, notes := obj("ord", "station:|slot:"+it.path), []any{}
	nodes, _, err := r.t.timedLoad(bql.StationSlot+it.path, 1)
	if err != nil {
		section, fatal := r.t.sectionError(err)
		if fatal != nil {
			return nil, fatal
		}
		view.Set("error", lookup(section, "error"))
		return view, nil
	}
	kids := box.Children(nodes, "")
	for _, f := range k.fields {
		key, names := f[0].(string), f[1].([]string)
		text, ok := firstSlot(kids, names)
		switch {
		case !ok:
			view.Set(key, nil)
			notes = append(notes, fmt.Sprintf("%s: the station returned none of %s", key, strings.Join(names, ", ")))
		case key == "last_reset":
			view.Set(key, bql.IsoOrNull(text))
			it.reset = &text
		default:
			view.Set(key, text)
			if key == "invalid_flags" {
				it.flags = &text
			}
		}
	}
	if len(k.totals) > 0 {
		totals := pyjson.NewObject()
		for _, name := range k.totals {
			if box.Node(kids, name) != nil {
				totals.Set(name, valueText(box.ChildValue(kids, name, nil)))
			}
		}
		if totals.Len() == 0 {
			view.Set("totals", nil)
			notes = append(notes, "totals: the station returned none of "+strings.Join(k.totals, ", "))
		} else {
			view.Set("totals", totals)
		}
	}
	view.Set("notes", notes)
	return view, nil
}

// histories reads the history extensions of the points the totalizers feed (one link scan, one load per point)
// and sets whether each has a Min or Max rollover in its valueFacets.
func (r *totRun) histories(scope string) (*pyjson.Object, error) {
	_, links, err := r.t.scanOrd(scope, totLinkDepth)
	if err != nil {
		section, fatal := r.t.sectionError(err)
		if fatal != nil {
			return nil, fatal
		}
		return obj("status", notChecked, "reason", lookup(section, "error"), "items", []any{}), nil
	}
	seen, loads := map[string]bool{}, 0
	for _, l := range links {
		src, _ := l.sourcePath.(string)
		if r.byPath[src] == nil || seen[src+"\x00"+l.targetPath] || loads >= r.limit {
			continue
		}
		seen[src+"\x00"+l.targetPath] = true
		loads++
		if err := r.pointHistories(src, l); err != nil {
			return nil, err
		}
	}
	items := make([]any, len(r.hist))
	for i, h := range r.hist {
		items[i] = obj("history", h.ord, "totalizer", "station:|slot:"+h.totalizer, "point", "station:|slot:"+h.point,
			"source_slot", h.slot, "rollover", h.rollover, "facets", nilIfEmpty(h.facets))
	}
	return obj("status", "ok", "points_read", loads, "items", items), nil
}

// pointHistories adds the history extensions of the point l writes into.
func (r *totRun) pointHistories(src string, l link) error {
	nodes, _, err := r.t.timedLoad(bql.StationSlot+l.targetPath, 2)
	if err != nil {
		if _, fatal := r.t.sectionError(err); fatal != nil {
			return fatal
		}
		return nil
	}
	for _, name := range box.Children(nodes, "").Keys() {
		typ, _ := lookup(box.Node(nodes, name), "t").(string)
		if !strings.HasPrefix(typ, "history:") || !strings.Contains(typ, "Ext") {
			continue
		}
		h := totHistory{ord: "station:|slot:" + l.targetPath + "/" + name, totalizer: src, point: l.targetPath, slot: fmt.Sprint(l.sourceSlot)}
		if box.Node(box.Children(nodes, name), "valueFacets") != nil {
			h.facets = valueText(box.ChildValue(box.Children(nodes, name), "valueFacets", nil))
			h.rollover = rolloverSpecified(h.facets)
		}
		r.hist = append(r.hist, h)
	}
	return nil
}

// rolloverSpecified says whether a Facets text such as "min=d:0|max=d:1000|precision=i:1" holds a min or a max.
func rolloverSpecified(facets string) bool {
	for _, part := range strings.Split(facets, "|") {
		if key, _, ok := strings.Cut(part, "="); ok && (key == "min" || key == "max") {
			return true
		}
	}
	return false
}
