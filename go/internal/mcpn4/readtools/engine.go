package readtools

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_station_health engine=true: the engine manager's scan, interscan and queue figures, and its
// hogs. Read-only: one GET of each page, sent only when the option is on; the reset links of the
// pages are never followed. A figure the page does not give is null with a *_note.

// engineTop is the top argument, refused before any request: given without engine=true, or out
// of 1 to engineTopMax.
func engineTop(args *pyjson.Object) (int, error) {
	_, given := args.Get(engineTopArg)
	if given && !boolArg(args, engineArg, false) {
		return 0, toolError("%s", engNeedsEngine)
	}
	top := intArg(args, engineTopArg, engineTopDef)
	if top < 1 || top > engineTopMax {
		return 0, toolError(engTopRange, engineTopMax, top)
	}
	return top, nil
}

// healthEngine is the engine section, or nil with the note saying why the summary page was not
// read; err is only an error that fails the whole call. The hogs page is read only when the
// summary page was.
func (t *Tools) healthEngine(top, timeout int) (any, string, error) {
	page, note, err := t.platformPage(engineSummary, timeout)
	if page == nil {
		return nil, note, err
	}
	rows := engineRows(page)
	scan, queues, found := engineScan(rows), engineQueues(rows), 0
	for _, r := range rows {
		if r.name == engCountRow || r.name == engAverageRow || r.name == engQueueRow {
			found++
		}
	}
	if found == 0 {
		return nil, fmt.Sprintf(engNoRows, engineSource), nil
	}
	out := obj("scan", scan, "queues", queues, "current", engineCurrent(rows))
	hogs, hogsNote, err := t.engineHogs(top, timeout)
	if err != nil {
		return nil, "", err
	}
	setItem(out, "hogs", hogs, hogsNote)
	out.Set("source", engineSource)
	out.Set("note", engineNoteText)
	return out, "", nil
}

// engineScan is the scan item: counts, averages and the top peak of the scan and of the gap
// between scans, each null with a note when its row is missing or unreadable.
func engineScan(rows []engineRow) *pyjson.Object {
	out := pyjson.NewObject()
	if v, ok := engineValue(rows, "", engSteadyRow); !ok || (v != "true" && v != "false") {
		setItem(out, "at_steady_state", nil, rowNote(engSteadyRow, v, ok, engNotBool))
	} else {
		out.Set("at_steady_state", v == "true")
	}
	engineSuspended(rows, out)
	if v, ok := engineValue(rows, "", engCountRow); !ok || !isInt(v) {
		setItem(out, "scan_count", nil, rowNote(engCountRow, v, ok, engNotInt))
	} else {
		out.Set("scan_count", atoi(v))
	}
	for _, f := range []struct{ key, row string }{{"average_ms", engAverageRow}, {"last10_average_ms", engLast10Row}} {
		v, ok := engineValue(rows, "", f.row)
		if n, good := engineMillis(v); ok && good {
			out.Set(f.key, n)
		} else {
			setItem(out, f.key, nil, rowNote(f.row, v, ok, engNotNumber))
		}
	}
	for _, f := range []struct{ key, row string }{{"peak", engPeakRow}, {"peak_interscan", engInterRow}} {
		v, ok := engineValue(rows, "", f.row)
		ms, at, none, good := enginePeak(v)
		switch {
		case ok && good && !none:
			out.Set(f.key, obj("ms", ms, "at", at))
		case ok && good:
			setItem(out, f.key, nil, engNoPeak)
		default:
			setItem(out, f.key, nil, rowNote(f.row, v, ok, engBadPeak))
		}
	}
	return out
}

// engineQueues is the size and peak of the action queue and of the three timer queues.
func engineQueues(rows []engineRow) *pyjson.Object {
	out := pyjson.NewObject()
	for _, q := range []struct{ key, section, row string }{{"actions", "", engActionsRow}, {"short_timers", "Short Timers", engQueueRow},
		{"medium_timers", "Medium Timers", engQueueRow}, {"long_timers", "Long Timers", engQueueRow}} {
		v, ok := engineValue(rows, q.section, q.row)
		if size, peak, good := engineQueue(v); ok && good {
			out.Set(q.key, obj("size", size, "peak", peak))
		} else {
			setItem(out, q.key, nil, rowNote(q.row, v, ok, engBadQueue))
		}
	}
	return out
}

// rowNote says why a row gave nothing: absent, or present with text the reader cannot use.
func rowNote(row, value string, present bool, unreadable string) string {
	if !present {
		return fmt.Sprintf(engNoRow, row)
	}
	return fmt.Sprintf(unreadable, row, value)
}
