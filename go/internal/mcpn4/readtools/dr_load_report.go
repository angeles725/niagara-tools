package readtools

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_dr_load_report (#1308): which components and slots feed the DataRecoveryService most, and which
// are candidates for the Non-Critical flag. Every recorded change is a synchronous append to a small
// non-volatile store; the component recorder keeps a list of the recent events (limit 200,
// sys.dataRecovery.spy.limit, BDataRecoveryComponentRecorder.java:97-102 and :555, 4.14.0.162) and the
// spy page sysManagers/dataRecoveryManager shows it. Read-only: that page once per call (it holds the
// block monitor while it renders, so a repeat inside drWindowSeconds is refused), then one load of the
// component of each candidate. No plan, no token, nothing journaled.

const (
	drPage       = "sysManagers/dataRecoveryManager"
	drMinEvents  = 5  // fewer events in the window is not "written often"
	drMaxReads   = 20 // components read for their links, the best-ranked first
	drWindowNote = "the list is the last 200 events the recorder keeps (sys.dataRecovery.spy.limit), not a rate: a source busy " +
		"before the window, or between two reads, is not seen. Flagging a slot Non-Critical (the Non-Critical slot flag, 4.10 and later, " +
		"cleared by default) is a write that another tool makes, and it stops that slot being recovered after a power cut"
)

// DrLoadReport is n4_dr_load_report.
func (t *Tools) DrLoadReport(args *pyjson.Object) (*pyjson.Object, error) {
	timeout := intArg(args, "timeout_s", 60)
	if err := t.drRefuseRepeat(); err != nil {
		return nil, err
	}
	section, page, err := t.runtimeSpy(drPage, timeout)
	if err != nil {
		return nil, err
	}
	out := obj("page", drPage)
	if page == nil {
		return t.drNoPage(out, section), nil
	}
	events, found, alarm := drParse(page)
	if !found {
		out.Set("status", runtimeUnrecognized)
		out.Set("ranked", nil)
		out.Set("hint", "the page has no events table with a path column (a Slot Path or Path header); its tables are: "+
			strings.Join(drTitles(page), "; "))
		return out, nil
	}
	ranked := drRank(events)
	out.Set("status", spyOK)
	out.Set("events_read", len(events))
	out.Set("window_note", drWindowNote)
	if cut := pageRowsCut(page); cut != "" {
		out.Set("page_cut", cut)
	}
	list := []any{}
	for _, g := range ranked {
		list = append(list, obj("source", g.source, "slot_path", g.slot, "events", g.events, "bytes", g.bytes()))
	}
	out.Set("ranked", list)
	out.Set("alarm_events", drAlarm(alarm))
	cands, excluded, err := t.drCandidates(ranked)
	if err != nil {
		return nil, err
	}
	out.Set("non_critical_candidates", cands)
	out.Set("excluded", excluded)
	t.recordRead("n4_dr_load_report", "", args, len(events))
	return out, nil
}

// drNoPage is the reply of a page that was not read: not_applicable when the station has no such page
// (a Supervisor has no DataRecoveryService), else the typed status of the read.
func (t *Tools) drNoPage(out, section *pyjson.Object) *pyjson.Object {
	if lookup(section, "status") == spyNotFound {
		out.Set("status", "not_applicable")
		out.Set("reason", "the station has no "+drPage+" page: a Supervisor (a PC host) has no DataRecoveryService")
		out.Set("ranked", []any{})
		return out
	}
	for _, k := range section.Keys() {
		if k != "path" {
			out.Set(k, lookup(section, k))
		}
	}
	out.Set("ranked", nil)
	return out
}
