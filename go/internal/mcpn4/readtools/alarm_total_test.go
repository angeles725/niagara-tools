package readtools_test

// n4_read_alarms and n4_event_report #1433: when select count(*) answers no whole number, the
// total is filled from what is known for certain (the rows of a whole answer, or complete state
// counts), with total_source saying where it came from; never a guess.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
)

// countFails makes the station's select count(*) answer body (a table with no whole number) or
// the HTTP code.
func countFails(s *readtoolstest.Server, route readtoolstest.OrdRoute) {
	route.Needle = "select count(*)"
	s.Station.OrdRoutes = append([]readtoolstest.OrdRoute{route}, s.Station.OrdRoutes...)
}

func TestReadAlarmsTotalFromRowsWhenTheCountFailsAndNothingIsCut(t *testing.T) {
	for _, route := range []readtoolstest.OrdRoute{{Code: 400}, {Body: "count(toString)\nn/a\n"}} {
		s := alarmServer(t, 28)
		countFails(s, route)
		out := callOK(t, s, "n4_read_alarms", "ack_state", "unacked")
		note, _ := field(out, "total_note").(string)
		if field(out, "total") != 28 || field(out, "total_source") != "rows" || field(out, "truncated") != false ||
			field(out, "row_count") != 28 || !strings.Contains(note, "count") || !strings.Contains(note, "28 rows") {
			t.Errorf("%v: reply %s", route, pyjson.Repr(out))
		}
	}
}

func TestReadAlarmsTotalIsZeroFromNoRowsWhenTheCountFails(t *testing.T) {
	s := alarmServer(t, 0)
	countFails(s, readtoolstest.OrdRoute{Body: "count(toString)\nn/a\n"})
	out := callOK(t, s, "n4_read_alarms", "limit", pyjson.IntLiteral("1"))
	if field(out, "total") != 0 || field(out, "total_source") != "rows" || field(out, "row_count") != 0 {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
}

func TestReadAlarmsTotalFromCompleteStateCountsWhenCutAndTheCountFails(t *testing.T) {
	s := alarmServer(t, 60)
	countFails(s, readtoolstest.OrdRoute{Body: "count(toString)\nn/a\n"})
	out := callOK(t, s, "n4_read_alarms", "limit", pyjson.IntLiteral("5"), "state_counts", true)
	note, _ := field(out, "total_note").(string)
	if field(out, "total") != 60 || field(out, "total_source") != "state_counts" || field(out, "truncated") != true ||
		!strings.Contains(note, "state_counts") {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
}

func TestReadAlarmsTotalStaysNullWhenCutAndNothingIsCertain(t *testing.T) {
	for _, kv := range [][]any{{"limit", pyjson.IntLiteral("5")}, {"limit", pyjson.IntLiteral("5"), "state_counts", true}} {
		s := alarmServer(t, 60)
		countFails(s, readtoolstest.OrdRoute{Body: "count(toString)\nn/a\n"})
		if len(kv) == 4 { // the state read fails too: no complete state_counts
			s.Station.OrdRoutes = append([]readtoolstest.OrdRoute{{Needle: "sourceState.encodeToString", Code: 400}}, s.Station.OrdRoutes...)
		}
		out := callOK(t, s, "n4_read_alarms", kv...)
		note, _ := field(out, "total_note").(string)
		if v, ok := out.Get("total"); !ok || v != nil || field(out, "total_source") != nil || field(out, "truncated") != true ||
			!strings.Contains(note, "answered no whole number") {
			t.Errorf("%v: reply %s", kv, pyjson.Repr(out))
		}
	}
}

func TestReadAlarmsTotalSourceIsCountWhenTheCountWorks(t *testing.T) {
	s := alarmServer(t, 28)
	out := callOK(t, s, "n4_read_alarms", "limit", pyjson.IntLiteral("5"))
	if _, hasNote := out.Get("total_note"); field(out, "total") != 28 || field(out, "total_source") != "count" || hasNote {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
}

func TestEventReportTotalFromEventsWhenTheCountFailsAndNothingIsCut(t *testing.T) {
	s := eventServer(t, eventExts)
	countFails(s, readtoolstest.OrdRoute{Body: "count(toString)\nn/a\n"})
	out := callOK(t, s, "n4_event_report", "source", "station:|slot:/Plant/Comp1/AmpsAlarm")
	note, _ := field(out, "total_events_note").(string)
	if field(out, "total_events") != 2 || field(out, "total_events_source") != "rows" || field(out, "truncated") != false ||
		!strings.Contains(note, "2 events") {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
	s = eventServer(t, eventExts)
	out = callOK(t, s, "n4_event_report", "source", "station:|slot:/Plant/Comp1/AmpsAlarm")
	if field(out, "total_events_source") != "count" {
		t.Errorf("count worked: reply %s", pyjson.Repr(out))
	}
}
