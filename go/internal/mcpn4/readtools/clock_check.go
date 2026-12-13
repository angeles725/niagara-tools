package readtools

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_clock_check: was the station clock stepped since boot, by how much, and is the time source sane.
// One sysInfo read, one platform services load and two bounded history reads; read-only (no plan, no
// token, nothing journaled, nothing written).

// ClockCheck is n4_clock_check.
func (t *Tools) ClockCheck(args *pyjson.Object) (*pyjson.Object, error) {
	timeout := intArg(args, "timeout_s", 60)
	window := strArg(args, "window", clockWindow)
	if _, ok := bql.ParseSpan(window); !ok {
		return nil, toolError("window must be a span such as 30d, 12h or 90m, got %s", pyjson.StrRepr(window))
	}
	sys, upSecs, upKnown, err := t.runtimeUptime(timeout)
	if err != nil {
		return nil, err
	}
	step, now := clockStep(sys, upSecs, upKnown)
	zone, systemTime, ntp, platformNote, err := t.clockPlatform(timeout)
	if err != nil {
		return nil, err
	}
	events, status, note, err := t.clockEvents(window, intArg(args, "max_events", clockMaxEvents), timeout)
	if err != nil {
		return nil, err
	}
	var floor any
	if now != nil {
		floor = now.at.Year() < clockFloorYear
	}
	out := obj("station", t.Ctx.Session.StationName, "step", step, "clock_floor", floor, "time_zone", zone, "system_time", systemTime,
		"ntp", ntp, "events", clockEventsOrNil(events), "events_status", status, "window", window, "note", clockNote)
	if floor == true {
		out.Set("clock_floor_note", clockFloorNote)
	}
	if platformNote != "" {
		out.Set("platform_note", platformNote)
	}
	if note != "" {
		out.Set("events_note", note)
	}
	t.recordRead("n4_clock_check", "", args, len(events))
	return out, nil
}

// clockEventsOrNil is the events list, or nil (null) when they were not checked.
func clockEventsOrNil(events []any) any {
	if events == nil {
		return nil
	}
	return events
}
