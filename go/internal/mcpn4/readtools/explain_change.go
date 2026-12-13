package readtools

import (
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_explain_change (#1221): one read that names the likely mechanism behind a value change of a point at a
// time. A record needs a user in the Context at the slot map, so a link, a schedule, an override that ran
// out or a driver read leave none and an empty audit read is not the end of the search. It joins what
// n4_read_audit, the link scan and n4_override_audit read, with no query of its own beyond theirs, into a
// verdict (user, link, schedule, override-expiry, driver or unknown) with the items that back it. A lead,
// never a proof. Read-only: no plan, no token, nothing journaled.

const (
	ecDefaultWindow = "1h"
	ecLookback      = 7 * 24 * time.Hour // how far before the window an override that ends inside it may have started
	ecTimeLayout    = "2006-01-02T15:04:05.000Z"
	ecCaveat        = "A lead, not a proof. The links, the schedule and the override are read now, not at the time asked: a link " +
		"added since then is listed all the same, and one removed since is missing. audit_rows are the records in the window; " +
		"changes made by links, schedules, timers, programs, driver reads, an override that expires, and ping write no record. " +
		"The reply says who the station named, never who physically acted when users are shared."
	ecRules = "override-expiry: an audit row of an override whose applied duration ends inside the window; user: an audit row " +
		"for the point in the window; schedule: a link into the input that holds the active level, from a schedule; link: " +
		"that link from anything else; driver: a proxy point with no audit row and no link into it; else unknown. " +
		"Without a read of the audit history the verdict is unknown."
)

// ecRun is one explanation.
type ecRun struct {
	t        *Tools
	ord      string
	path     string
	at       time.Time
	window   time.Duration
	notes    []any
	rows     []*pyjson.Object // the audit rows read, newest first
	rowsErr  string           // why the audit history was not read
	links    []link           // the links into the point
	linksErr string
	nodes    *pyjson.Object // the point's own load
	handles  map[string]string
	level    int // the active level, 0 when not known
	override any // the override item of the reply
}

// ExplainChange is n4_explain_change.
func (t *Tools) ExplainChange(args *pyjson.Object) (*pyjson.Object, error) {
	slot, err := bql.BaseSlot(strArg(args, "point", ""))
	if err != nil || slot == "/" {
		return nil, toolError("point must be a station slot ORD of a component such as station:|slot:/Folder/Point, got %s",
			pyjson.StrRepr(strArg(args, "point", "")))
	}
	at, ok := bql.ParseAbsTime(strArg(args, "at", ""))
	if !ok {
		return nil, toolError("at must be a time such as 2026-12-10T03:10:00.000-06:00 (BAbsTime, with its zone), got %s",
			pyjson.StrRepr(strArg(args, "at", "")))
	}
	text := strArg(args, "window", ecDefaultWindow)
	window, ok := bql.ParseSpan(text)
	if !ok || window <= 0 {
		return nil, toolError("window must be a span such as 30m, 1h or 1d, got %s", pyjson.StrRepr(text))
	}
	r := &ecRun{t: t, ord: bql.StationSlot + slot, path: slot, at: at, window: window, notes: []any{}}
	for _, step := range []func() error{r.readAudit, r.readLinks, r.readLevel} {
		if err := step(); err != nil {
			return nil, err
		}
	}
	verdict, support := r.verdict()
	t.recordRead("n4_explain_change", "point", args, len(r.rows))
	return obj("point", r.ord, "at", strArg(args, "at", ""), "window", text, "verdict", verdict, "support", support,
		"audit_rows", r.auditView(), "links_in", r.linksView(), "schedule", r.scheduleOf16(), "override", r.override,
		"rules", ecRules, "caveat", ecCaveat, "notes", r.notes), nil
}
