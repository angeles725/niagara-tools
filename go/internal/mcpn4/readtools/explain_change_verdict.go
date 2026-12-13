package readtools

import (
	"fmt"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The verdict of n4_explain_change and the views of what backs it. Precedence: override-expiry (its end is a
// time inside the window), user, schedule, link, driver, unknown. A verdict is never given without a
// supporting item, and none is given when the audit history was not read.

// rowView is one audit row as the reply shows it.
func rowView(row *pyjson.Object) *pyjson.Object {
	out := obj("kind", "audit_row")
	for _, k := range []string{"timestamp", "operation", "slot", "user", "value", "old_value", "override"} {
		if v, ok := row.Get(k); ok {
			out.Set(k, v)
		}
	}
	return out
}

// split is the rows inside the window and, among all rows read, those of an override whose applied duration
// ends inside it.
func (r *ecRun) split() (inside, expiring []*pyjson.Object) {
	from, to := r.at.Add(-r.window), r.at.Add(r.window)
	for _, row := range r.rows {
		ts, ok := bql.ParseAbsTime(pyjson.Str(lookup(row, "timestamp")))
		if !ok {
			continue
		}
		if !ts.Before(from) && !ts.After(to) {
			inside = append(inside, row)
		}
		if ms, isNum := appliedMs(row); isNum {
			if end := ts.Add(time.Duration(ms) * time.Millisecond); !end.Before(from) && !end.After(to) && !ts.After(r.at) {
				view := rowView(row)
				view.Set("ends_at", end.Format(time.RFC3339Nano))
				expiring = append(expiring, view)
			}
		}
	}
	return inside, expiring
}

// appliedMs is the applied duration of an override row in ms; ok is false for a row with none or a permanent one.
func appliedMs(row *pyjson.Object) (int64, bool) {
	ov, ok := lookup(row, "override").(*pyjson.Object)
	if !ok {
		return 0, false
	}
	ms, ok := lookup(ov, "applied_duration").(int64)
	return ms, ok
}

// activeLinks are the links into the input that holds the active level.
func (r *ecRun) activeLinks() []link {
	var out []link
	for _, l := range r.links {
		if r.level > 0 && l.targetSlot == fmt.Sprintf("in%d", r.level) {
			out = append(out, l)
		}
	}
	return out
}

func (r *ecRun) linkSupport(ls []link) []any {
	items := []any{}
	for _, l := range ls {
		item := r.linkView(l)
		item.Set("kind", "link")
		items = append(items, item)
	}
	return items
}

// verdict is the verdict and its support.
func (r *ecRun) verdict() (string, []any) {
	none := []any{}
	if r.rowsErr != "" {
		r.notes = append(r.notes, "the audit history was not read ("+r.rowsErr+"): no verdict is given, a link is never the answer by elimination")
		return "unknown", none
	}
	inside, expiring := r.split()
	switch {
	case len(expiring) > 0:
		return "override-expiry", list(expiring)
	case len(inside) > 0:
		rows := make([]*pyjson.Object, len(inside))
		for i, row := range inside {
			rows[i] = rowView(row)
		}
		return "user", list(rows)
	case r.linksErr != "":
		r.notes = append(r.notes, "the links into the point were not read ("+r.linksErr+"): link, schedule and driver are not judged")
		return "unknown", none
	}
	if active := r.activeLinks(); len(active) > 0 {
		for _, l := range active {
			if scheduleOf(l.sourceOrd, r.handles) != nil {
				return "schedule", r.linkSupport(active)
			}
		}
		return "link", r.linkSupport(active)
	}
	if typ, _ := lookup(box.Node(r.nodes, "proxyExt"), "t").(string); len(r.links) == 0 && typ != "" && !strings.HasSuffix(typ, "NullProxyExt") {
		return "driver", []any{obj("kind", "proxy_ext", "type", typ)}
	}
	return "unknown", none
}

func (r *ecRun) linkView(l link) *pyjson.Object {
	var source any
	if sched := scheduleOf(l.sourceOrd, r.handles); sched != nil {
		source = sched
	} else if p, ok := l.sourcePath.(string); ok {
		source = "station:|slot:" + p
	}
	return obj("link", l.linkName, "slot", l.targetSlot, "source", source, "source_ord", l.sourceOrd, "source_slot", l.sourceSlot,
		"schedule", scheduleOf(l.sourceOrd, r.handles), "holds_active_level", r.level > 0 && l.targetSlot == fmt.Sprintf("in%d", r.level),
		"read_now", true)
}

// auditView is the audit_rows item: the rows inside the window, or not_checked with the reason.
func (r *ecRun) auditView() any {
	if r.rowsErr != "" {
		return obj("status", notChecked, "reason", r.rowsErr)
	}
	inside, _ := r.split()
	rows := make([]*pyjson.Object, len(inside))
	for i, row := range inside {
		rows[i] = rowView(row)
	}
	return list(rows)
}

// linksView is the links_in item: every link into the point, or not_checked with the reason.
func (r *ecRun) linksView() any {
	if r.linksErr != "" {
		return obj("status", notChecked, "reason", r.linksErr)
	}
	items := make([]*pyjson.Object, len(r.links))
	for i, l := range r.links {
		items[i] = r.linkView(l)
	}
	return list(items)
}

// scheduleOf16 is the schedule that feeds in16 now, nil when none does or it is not known.
func (r *ecRun) scheduleOf16() any {
	for _, l := range r.links {
		if l.targetSlot == "in16" {
			if s := scheduleOf(l.sourceOrd, r.handles); s != nil {
				return s
			}
		}
	}
	return nil
}
