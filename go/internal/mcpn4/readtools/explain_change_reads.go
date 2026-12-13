package readtools

import (
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The reads of n4_explain_change: the audit rows through n4_read_audit's own read (one, from the lookback
// before the window to its end), the links into the point through the link scan, the schedule handles and the
// active level through n4_override_audit's reads. A read that fails is named and leaves the verdict unknown.

const (
	ecNoWritable = "the point is not among the writables the station lists below its parent: its active level is not known, " +
		"so no link is judged to be the one that holds it"
	ecAuditCut = "the audit read was cut at its row limit: older rows are missing"
)

// readAudit is the audit rows of the point from the lookback before the window to the window's end.
func (r *ecRun) readAudit() error {
	start, end := r.at.Add(-max(ecLookback, r.window)), r.at.Add(r.window)
	args := obj("target", r.ord, "start", start.UTC().Format(ecTimeLayout), "end", end.UTC().Format(ecTimeLayout),
		"limit", pyjson.IntLiteral("200"))
	out, err := r.t.auditRead(args)
	if err != nil {
		section, fatal := r.t.sectionError(err)
		if fatal != nil {
			return fatal
		}
		r.rowsErr = pyjson.Str(lookup(section, "error"))
		return nil
	}
	rows, _ := lookup(out, "rows").([]any)
	for _, row := range rows {
		r.rows = append(r.rows, row.(*pyjson.Object))
	}
	if lookup(out, "truncated") == true {
		r.notes = append(r.notes, ecAuditCut)
	}
	return nil
}

// readLinks is the links into the point (the link scan of its own load) and the schedule handles that say
// which of their sources is a schedule.
func (r *ecRun) readLinks() error {
	nodes, links, err := r.t.scanOrd(r.ord, 0)
	if err != nil {
		section, fatal := r.t.sectionError(err)
		if fatal != nil {
			return fatal
		}
		r.linksErr = pyjson.Str(lookup(section, "error"))
		return nil
	}
	r.nodes = nodes
	for _, l := range links {
		if l.targetLevel == 0 {
			r.links = append(r.links, l)
		}
	}
	if len(r.links) > 0 {
		oa := &oaRun{t: r.t, notes: []any{}}
		r.handles = oa.handles()
		r.notes = append(r.notes, oa.notes...)
	}
	return nil
}

// readLevel is the active level and the override now, read the way n4_override_audit reads the writables
// below the point's parent: the out text says the level, the expiry text says when it ends.
func (r *ecRun) readLevel() error {
	oa := &oaRun{t: r.t, levels: map[int]bool{}, max: OaDefaultMaxWritables, notes: []any{}, unread: []any{}, byLevel: map[string]int{}}
	parent := r.path[:strings.LastIndex(r.path, "/")]
	if parent == "" {
		parent = "/"
	}
	if err := oa.readWritables(bql.StationSlot + parent); err != nil {
		return err
	}
	r.notes = append(r.notes, oa.notes...)
	for _, w := range oa.writes {
		if w.path != "slot:"+r.path {
			continue
		}
		r.level = w.level
		item := obj("level", nil, "level_name", w.levelName, "out", w.out, "expires", w.expires, "expiration_at", nil, "read_now", true)
		if w.level > 0 {
			item.Set("level", w.level)
		}
		if r.nodes != nil {
			if e := readExpirySlots(r.nodes); e.atOK {
				item.Set("expiration_at", e.at.Format(time.RFC3339Nano))
			}
		}
		r.override = item
		return nil
	}
	if len(oa.unread) == len(bql.WritableTypes) {
		r.override = obj("status", notChecked, "reason", "no writable type could be read below the parent of the point")
		return nil
	}
	r.notes = append(r.notes, ecNoWritable)
	return nil
}
