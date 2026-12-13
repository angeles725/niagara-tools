package readtools_test

// n4_histories_audit clock findings (#1285): the history extensions a clock change has blocked
// (the extension in fault with the out-of-order text) and the histories whose last record is in
// the future of the station's own time. Both come from the one extension read (two more columns,
// status and faultCause) and, for the future check, one slot load of the SystemService systemTime.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

const (
	clockNow     = "2026-12-12T12:00:00.000-06:00"
	clockOutText = "Cannot append out-of-order or duplicate record. This could occur on a backwards system clock change. Next append can occur after "
)

// clockExt is an extension row with the 12 columns: path, type, enabled, id, capacity, policy,
// interval, last record, name, tolerance, status and faultCause.
func clockExt(name, typ, interval, last, status, fault string) string {
	cells := []string{"slot:/P/" + name + "/hist", "history:" + typ, "true", "/F/" + name, "1:500", "roll", interval, last, name, "0.0", status, fault}
	return strings.Join(cells, ",")
}

// clockRig serves the rows with 12 columns (columns 10 leaves the status and faultCause out) and a
// SystemService whose systemTime is now ("" leaves the slot out).
func clockRig(t *testing.T, columns int, now string, rows ...string) *readtoolstest.Server {
	t.Helper()
	st := readtoolstest.NewStation()
	st.NoAbout = true
	s := readtoolstest.NewServer(st, session.Config{})
	header := "Slot Path,Type,Enabled,Id,Encode To String,Encode To String,Encode To String,Encode To String,Encode To String,Encode To String,Status,Fault Cause"
	header = strings.Join(strings.Split(header, ",")[:columns], ",")
	cut := make([]string, len(rows))
	for i, r := range rows {
		cut[i] = strings.Join(strings.Split(r, ",")[:columns], ",")
	}
	rows = cut
	st.OrdRoutes = []readtoolstest.OrdRoute{
		{Needle: "control:ControlPoint", Body: "Slot Path\n"},
		{Needle: "history:HistoryExt", Body: header + "\n" + strings.Join(rows, "\n") + "\n"}}
	sys := [][]any{{"", "h", "s1"}}
	if now != "" {
		sys = append(sys, []any{"systemTime", "t", "baja:AbsTime", "v", now})
	}
	st.Trees = map[string]*pyjson.Object{systemOrd: nodes(sys...)}
	s.Connect(t)
	return s
}

func clockList(out *pyjson.Object, name string) []*pyjson.Object {
	var items []*pyjson.Object
	l, _ := field(out, name).([]any)
	for _, i := range l {
		items = append(items, i.(*pyjson.Object))
	}
	return items
}

func TestHistoriesAuditNamesTheExtensionsBlockedByAClockChange(t *testing.T) {
	s := clockRig(t, 12, clockNow,
		clockExt("blocked", "NumericIntervalHistoryExt", "false:900000", "2026-12-12T09:00:00.000-06:00", "{fault}", clockOutText+"2026-12-12T09:00:00.000-06:00"),
		clockExt("cov", "NumericCovHistoryExt", "true:0", "2026-12-12T09:00:00.000-06:00", "{fault}", clockOutText+"2026-12-12T09:00:00.000-06:00"),
		clockExt("garbled", "NumericIntervalHistoryExt", "false:900000", "2026-12-12T09:00:00.000-06:00", "{fault}", clockOutText+"sometime"),
		clockExt("polled", "NumericIntervalHistoryExt", "false:900000", "2020-01-01T00:00:00.000-06:00", "{fault}", "Point fault: device down"),
		clockExt("healthy", "NumericIntervalHistoryExt", "false:900000", "2026-12-12T11:55:00.000-06:00", "{ok}", ""))
	out := auditReply(t, s)
	items := clockList(out, "blocked_by_clock")
	if len(items) != 3 {
		t.Fatalf("blocked_by_clock = %s", pyjson.Repr(field(out, "blocked_by_clock")))
	}
	b := items[0]
	if field(b, "history_id") != "/F/blocked" || field(b, "ext") != "slot:/P/blocked/hist" || field(b, "status") != "{fault}" ||
		field(b, "time") != "2026-12-12T09:00:00.000-06:00" || field(b, "blocked_until") != "2026-12-12T09:07:30.000-06:00" ||
		field(b, "blocked_until_basis") != "computed: time + half the interval (an interval extension appends once the stamp passes the last stamp + interval / 2)" {
		t.Errorf("interval entry = %s", pyjson.Repr(b))
	}
	if c := items[1]; field(c, "time") != "2026-12-12T09:00:00.000-06:00" || field(c, "blocked_until") != "2026-12-12T09:00:00.000-06:00" {
		t.Errorf("COV entry = %s", pyjson.Repr(c))
	}
	if g := items[2]; field(g, "history_id") != "/F/garbled" || field(g, "time") != nil || field(g, "blocked_until") != nil ||
		field(g, "time_text") != "sometime" {
		t.Errorf("unparsable entry = %s", pyjson.Repr(g))
	}
	for _, id := range ids(field(out, "blocked_by_clock")) {
		if id == "/F/polled" || id == "/F/healthy" {
			t.Errorf("%s is in blocked_by_clock", id)
		}
	}
	if got := ids(field(out, "stale")); len(got) == 0 || !strings.Contains(strings.Join(got, ","), "/F/polled") {
		t.Errorf("the other fault should still be stale: %v", got)
	}
	if !strings.Contains(field(out, "clock_note").(string), "not a poll or wiring fault") ||
		!strings.Contains(field(out, "clock_note").(string), "recovers by itself") {
		t.Errorf("clock_note = %v", field(out, "clock_note"))
	}
	if sub(out, "counts", "blocked_by_clock") != 3 || sub(out, "counts", "future_last_record") != 0 {
		t.Errorf("counts = %s", pyjson.Repr(field(out, "counts")))
	}
}

func TestHistoriesAuditNamesTheHistoriesWhoseLastRecordIsInTheFutureOfTheStation(t *testing.T) {
	s := clockRig(t, 12, clockNow,
		clockExt("tomorrow", "NumericIntervalHistoryExt", "false:900000", "2026-12-13T12:00:00.000-06:00", "{ok}", ""),
		clockExt("soon", "NumericIntervalHistoryExt", "false:900000", "2026-12-12T12:02:00.000-06:00", "{ok}", ""),
		clockExt("healthy", "NumericIntervalHistoryExt", "false:900000", "2026-12-12T11:59:00.000-06:00", "{ok}", ""),
		clockExt("never", "NumericIntervalHistoryExt", "false:900000", "null", "{ok}", ""))
	out := auditReply(t, s)
	items := clockList(out, "future_last_record")
	if len(items) != 1 || field(items[0], "history_id") != "/F/tomorrow" || field(items[0], "ahead_s") != 86400 ||
		field(items[0], "last_record") != "2026-12-13T12:00:00.000-06:00" {
		t.Fatalf("future_last_record = %s", pyjson.Repr(field(out, "future_last_record")))
	}
	if field(out, "future_margin") != "5m" || !strings.Contains(field(out, "clock_note").(string), "will not") {
		t.Errorf("future_margin %v, clock_note %v", field(out, "future_margin"), field(out, "clock_note"))
	}
	out = auditReply(t, s, "future_margin", "1m")
	if got := ids(field(out, "future_last_record")); strings.Join(got, ",") != "/F/tomorrow,/F/soon" || field(out, "future_margin") != "1m" {
		t.Errorf("future_last_record with 1m = %v", got)
	}
}

func TestHistoriesAuditClockListsAreEmptyForHealthyHistoriesAndAddNoRequest(t *testing.T) {
	rows := []string{clockExt("healthy", "NumericIntervalHistoryExt", "false:900000", "2026-12-12T11:55:00.000-06:00", "{ok}", "")}
	with, without := auditReply(t, clockRig(t, 12, clockNow, rows...)), auditReply(t, clockRig(t, 10, clockNow, rows...))
	if len(clockList(with, "blocked_by_clock")) != 0 || field(with, "blocked_by_clock") == nil || len(clockList(with, "future_last_record")) != 0 ||
		field(with, "future_last_record") == nil || field(with, "clock_note") != nil {
		t.Errorf("clock lists = %s / %s", pyjson.Repr(field(with, "blocked_by_clock")), pyjson.Repr(field(with, "future_last_record")))
	}
	if field(with, "requests") != field(without, "requests") {
		t.Errorf("requests %v, without the columns %v", field(with, "requests"), field(without, "requests"))
	}
}

func TestHistoriesAuditSaysNotCheckedWhenTheColumnsOrTheClockAreMissing(t *testing.T) {
	rows := []string{clockExt("a", "NumericIntervalHistoryExt", "false:900000", "2026-12-13T12:00:00.000-06:00", "{fault}", clockOutText+"x")}
	noCols := auditReply(t, clockRig(t, 10, clockNow, rows...))
	for _, k := range []string{"blocked_by_clock", "future_last_record"} {
		note, _ := field(noCols, k+"_note").(string)
		if field(noCols, k) != nil || !strings.HasPrefix(note, "not_checked: ") {
			t.Errorf("%s = %v, note %q", k, field(noCols, k), note)
		}
	}
	if sub(noCols, "counts", "blocked_by_clock") != nil || sub(noCols, "counts", "future_last_record") != nil {
		t.Errorf("counts = %s", pyjson.Repr(field(noCols, "counts")))
	}
	noClock := auditReply(t, clockRig(t, 12, "", rows...))
	note, _ := field(noClock, "future_last_record_note").(string)
	if field(noClock, "future_last_record") != nil || !strings.HasPrefix(note, "not_checked: ") || len(clockList(noClock, "blocked_by_clock")) != 1 {
		t.Errorf("without systemTime: future %v note %q blocked %v", field(noClock, "future_last_record"), note, field(noClock, "blocked_by_clock"))
	}
}

func TestHistoriesAuditClockListsAreNotCheckedWhenTheStationRefusesTheColumns(t *testing.T) {
	out := auditReply(t, refusingRig(t))
	for _, k := range []string{"blocked_by_clock", "future_last_record"} {
		note, _ := field(out, k+"_note").(string)
		if field(out, k) != nil || !strings.Contains(note, "not_checked") || !strings.Contains(note, "refused") {
			t.Errorf("%s = %v, note %q", k, field(out, k), note)
		}
	}
}
