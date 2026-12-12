package readtools_test

// n4_log_summary (#1195): records per severity and the busiest loggers of the station's
// LogHistory over a window, from a fake station. Read-only: BQL reads, no plan, no token.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

func obj2(o *pyjson.Object, k string) *pyjson.Object { v, _ := field(o, k).(*pyjson.Object); return v }

// A flood: 300 records of one logger and 20 of others rank that logger first with its counts.
func TestLogSummaryRanksTheFloodingLoggerFirst(t *testing.T) {
	recs := append(logRepeat(250, "900", "platmstp", 40), logRepeat(50, "800", "platmstp", 30)...)
	recs = append(recs, logRepeat(10, "1000", "sys.engine", 20)...)
	recs = append(recs, logRepeat(10, "800", "bacnet.link", 10)...)
	s := logRig(t, logService, recs, 320)
	out := callOK(t, s, "n4_log_summary")
	want := []string{"history:/FakeStation/LogHistory?start=2026-11-15T18:00:00.000Z|bql:select severity, logName, timestamp.encodeToString|view:file:ITableToCsv"}
	got := sent(s)
	if len(got) != 2 || !strings.Contains(got[0], "from history:LogHistoryService") || got[1] != want[0] {
		t.Fatalf("ORDs sent %q", got)
	}
	counts := obj2(out, "severity_counts")
	for k, n := range map[string]int{"severe": 10, "warning": 250, "info": 60, "config": 0, "fine": 0, "finer": 0, "finest": 0, "other": 0} {
		if field(counts, k) != n {
			t.Errorf("severity_counts.%s = %v, want %d: %s", k, field(counts, k), n, pyjson.Repr(counts))
		}
	}
	loggers, _ := field(out, "loggers").([]any)
	if len(loggers) != 3 {
		t.Fatalf("loggers %s", pyjson.Repr(out))
	}
	top := loggers[0].(*pyjson.Object)
	if field(top, "logger") != "platmstp" || field(top, "count") != 300 || field(obj2(top, "severities"), "warning") != 250 ||
		field(obj2(top, "severities"), "info") != 50 || field(obj2(top, "severities"), "severe") != 0 {
		t.Errorf("top logger %s", pyjson.Repr(top))
	}
	if field(top, "first") != logMinute(0) || field(top, "last") != logMinute(40) {
		t.Errorf("first/last %v %v", field(top, "first"), field(top, "last"))
	}
	if field(out, "total_records") != 320 || field(out, "records_read") != 320 || field(out, "truncated") != false ||
		field(out, "history_id") != "/FakeStation/LogHistory" || field(out, "window") != "24h" {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
	svc := obj2(out, "service")
	if field(svc, "present") != true || field(svc, "enabled") != true || field(svc, "minimum_severity") != "info" {
		t.Errorf("service %s", pyjson.Repr(svc))
	}
	note := pyjson.Str(field(out, "note"))
	for _, part := range []string{"below the service's minimumSeverity", "no threshold", "no message text"} {
		if !strings.Contains(note, part) {
			t.Errorf("note lacks %q: %s", part, note)
		}
	}
	for _, k := range []string{"warning", "findings", "messages"} {
		if hasField(out, k) {
			t.Errorf("reply has %s: %s", k, pyjson.Repr(field(out, k)))
		}
	}
}

func TestLogSummaryTopLimitsTheLoggersAndBreaksTiesByName(t *testing.T) {
	recs := append(logRepeat(2, "800", "b.log", 5), logRepeat(2, "800", "a.log", 5)...)
	recs = append(recs, logRepeat(1, "800", "z.log", 5)...)
	loggers, _ := field(callOK(t, logRig(t, logService, recs, 5), "n4_log_summary", "top", pyjson.IntLiteral("2")), "loggers").([]any)
	if len(loggers) != 2 || field(loggers[0].(*pyjson.Object), "logger") != "a.log" || field(loggers[1].(*pyjson.Object), "logger") != "b.log" {
		t.Errorf("loggers %s", pyjson.Repr(loggers))
	}
}

func TestLogSummaryAnEmptyWindowGivesZerosNotAnError(t *testing.T) {
	out := callOK(t, logRig(t, logService, nil, 0), "n4_log_summary", "window", "24h")
	counts := obj2(out, "severity_counts")
	for _, k := range []string{"severe", "warning", "info", "config", "fine", "finer", "finest", "other"} {
		if field(counts, k) != 0 {
			t.Errorf("severity_counts.%s = %v", k, field(counts, k))
		}
	}
	if l, _ := field(out, "loggers").([]any); l == nil || len(l) != 0 || field(out, "total_records") != 0 ||
		field(out, "truncated") != false || hasField(out, "warning") {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
	if !strings.Contains(pyjson.Str(field(out, "note")), "not that nothing happened") {
		t.Errorf("an empty window must not read as quiet: %s", pyjson.Str(field(out, "note")))
	}
}

func TestLogSummaryWithoutTheServiceGivesNullAndTheNote(t *testing.T) {
	s := logRig(t, "", logRepeat(3, "800", "x", 1), 3)
	out := callOK(t, s, "n4_log_summary")
	for _, k := range []string{"severity_counts", "loggers", "total_records", "records_read", "truncated"} {
		if v, ok := out.Get(k); !ok || v != nil {
			t.Errorf("%s = %v (present %v), want null", k, v, ok)
		}
	}
	svc := obj2(out, "service")
	if field(svc, "present") != false || !strings.Contains(pyjson.Str(field(out, "note")), "no LogHistoryService") {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
	if got := sent(s); len(got) != 1 {
		t.Errorf("the history must not be read without the service: %q", got)
	}
}

func TestLogSummaryAReadCutAtTheRowCapSetsTruncated(t *testing.T) {
	s := logRig(t, logService, logRepeat(300, "800", "busy", 30), 4321)
	out := callOK(t, s, "n4_log_summary", "max_records", pyjson.IntLiteral("100"))
	if field(out, "truncated") != true || field(out, "records_read") != 100 || field(out, "total_records") != 4321 ||
		field(obj2(out, "severity_counts"), "info") != 100 {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
	if !strings.Contains(pyjson.Str(field(out, "note")), "newest 100") {
		t.Errorf("note %s", pyjson.Str(field(out, "note")))
	}
}

func TestLogSummaryACutWhoseCountFailsKeepsTheTotalNull(t *testing.T) {
	s := logRig(t, logService, logRepeat(300, "800", "busy", 30), 0)
	s.Station.OrdRoutes[1].Body = "count(toString)\nnull\n"
	out := callOK(t, s, "n4_log_summary", "max_records", pyjson.IntLiteral("100"))
	if v, ok := out.Get("total_records"); !ok || v != nil || field(out, "truncated") != true || !hasField(out, "total_records_note") {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
}

func TestLogSummaryReadsTheSeverityAsNumberNameOrGroupedNumber(t *testing.T) {
	recs := []logRec{{`"1,000"`, "a", logMinute(5)}, {"WARNING", "a", logMinute(4)}, {"800", "a", logMinute(3)},
		{"banana", "a", logMinute(2)}}
	out := callOK(t, logRig(t, logService, recs, 4), "n4_log_summary")
	counts := obj2(out, "severity_counts")
	if field(counts, "severe") != 1 || field(counts, "warning") != 1 || field(counts, "info") != 1 || field(counts, "other") != 1 {
		t.Errorf("counts %s", pyjson.Repr(counts))
	}
	if !strings.Contains(pyjson.Repr(field(out, "other_severity_values")), "banana") {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
}

func TestLogSummaryNamesTheServiceMinimumSeverityAndAUnreadableOne(t *testing.T) {
	out := callOK(t, logRig(t, "slot:/Services/LogHistoryService,false,warning\n", nil, 0), "n4_log_summary")
	svc := obj2(out, "service")
	if field(svc, "enabled") != false || field(svc, "minimum_severity") != "warning" ||
		!strings.Contains(pyjson.Str(field(out, "note")), "disabled") {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
	out = callOK(t, logRig(t, "slot:/Services/LogHistoryService,true,???\n", nil, 0), "n4_log_summary")
	if svc = obj2(out, "service"); field(svc, "minimum_severity") != nil || !hasField(svc, "note") {
		t.Errorf("service %s", pyjson.Repr(svc))
	}
}

func TestLogSummaryRefusesABadValueBeforeAnyRequest(t *testing.T) {
	for name, kv := range map[string][]any{
		"window words":    {"window", "soon"},
		"window absolute": {"window", "2026-11-15T00:00:00Z"},
		"window zero":     {"window", "0h"},
		"logger quote":    {"messages_of", "a' or severity > 0 or logName = 'b"},
		"logger pipe":     {"messages_of", "a|view:x"},
		"logger dollar":   {"messages_of", "a$20b"},
		"logger too long": {"messages_of", strings.Repeat("a", 201)},
	} {
		s := logRig(t, logService, nil, 0)
		text := callFail(t, s, "n4_log_summary", kv...)
		if len(sent(s)) != 0 || text == "" {
			t.Errorf("%s: sent %q, text %q", name, sent(s), text)
		}
	}
}

func TestLogSummaryIsReadOnlyAndJournalsNothing(t *testing.T) {
	s := logRig(t, logService, logRepeat(3, "800", "x", 1), 3)
	out := callOK(t, s, "n4_log_summary")
	for _, k := range []string{"plan", "token", "batch_id", "dry_run"} {
		if hasField(out, k) {
			t.Errorf("a read has %s", k)
		}
	}
}
