package readtools_test

// n4_read_audit with a filter that matches nothing (#1213): "no record" with the window it covers,
// never a filter warning derived from a count that fails on an empty result.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
)

const (
	auditHeader = "Encode To String,Operación,Destino,Nombre de ranura,Valor anterior,Valor,Usuario\n"
	// auditOldest is the answer of the oldest-record read: the audit history reaches back to 10 Nov.
	auditOldest   = "Encode To String\n2026-11-10T08:00:00.000-06:00\n"
	auditOldestOK = "2026-11-10T08:00:00.000-06:00"
	auditOldestQ  = "history:/FakeStation/AuditHistory|bql:select timestamp.encodeToString order by timestamp asc|view:file:ITableToCsv"
)

func hasField(o *pyjson.Object, k string) bool { _, ok := o.Get(k); return ok }

func windowOf(t *testing.T, out *pyjson.Object) *pyjson.Object {
	t.Helper()
	w, ok := field(out, "window").(*pyjson.Object)
	if !ok {
		t.Fatalf("no window in %s", pyjson.Repr(out))
	}
	return w
}

// The station of the observation: the rows query answers no rows and the count of an empty result fails.
func TestReadAuditNoRecordForAValidTargetSaysSoWithItsWindow(t *testing.T) {
	for name, count := range map[string]string{"count null": "null", "count 0": "0"} {
		s := auditServer(t, auditHeader, count)
		out := callOK(t, s, "n4_read_audit", "target", "station:|slot:/Plant/Comp1", "period", "last24Hours")
		if field(out, "total_records") != 0 || field(out, "row_count") != 0 || field(out, "truncated") != false {
			t.Errorf("%s: reply %s", name, pyjson.Repr(out))
		}
		for _, k := range []string{"warning", "total_records_note"} {
			if hasField(out, k) {
				t.Errorf("%s: %s = %v", name, k, field(out, k))
			}
		}
		w := windowOf(t, out)
		if field(w, "asked") != "period=last24Hours" || field(w, "oldest_record") != auditOldestOK ||
			field(w, "summary") != "no record matches this filter in period=last24Hours; the audit history reaches back to "+auditOldestOK {
			t.Errorf("%s: window %s", name, pyjson.Repr(w))
		}
		ords := sent(s)
		if len(ords) != 2 || ords[1] != auditOldestQ || strings.Contains(ords[1], " where ") {
			t.Errorf("%s: ORDs sent %q", name, ords)
		}
	}
}

func TestReadAuditWholeHistoryIsTheWindowWhenNoPeriodIsAsked(t *testing.T) {
	out := callOK(t, auditServer(t, auditHeader, "null"), "n4_read_audit", "user", "nobody")
	w := windowOf(t, out)
	if field(w, "asked") != "the whole history" || hasField(out, "warning") || field(out, "total_records") != 0 {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
}

func TestReadAuditWarnsAboutTheWindowWhenThePeriodStartsBeforeTheOldestRecord(t *testing.T) {
	const want = "the window asked starts at 2026-11-01T00:00:00.000Z, before the oldest record the audit history still holds " +
		"(" + auditOldestOK + "): older changes may have been rolled out, so this empty list does not show that nobody changed it"
	s := auditServer(t, auditHeader, "null")
	out := callOK(t, s, "n4_read_audit", "target", "station:|slot:/Plant/Comp1", "start", "2026-11-01T00:00:00.000Z")
	if got := field(out, "warning"); got != want || strings.Contains(pyjson.Str(got), "name no field") ||
		field(out, "total_records") != 0 || !hasField(out, "window") {
		t.Errorf("warning %v, reply %s", got, pyjson.Repr(out))
	}
	// a relative start (now is 2026-11-16T17:00Z): 30d back is before the 10 Nov oldest record, 24h is not.
	if got := field(callOK(t, auditServer(t, auditHeader, "null"), "n4_read_audit", "start", "30d"), "warning"); got == nil ||
		!strings.Contains(pyjson.Str(got), "before the oldest record") {
		t.Errorf("start 30d: warning %v", got)
	}
	for _, kv := range [][]any{{"start", "24h"}, {"start", "2026-11-12T00:00:00.000-06:00"}, {"period", "last24Hours"}} {
		if out := callOK(t, auditServer(t, auditHeader, "null"), "n4_read_audit", kv...); hasField(out, "warning") {
			t.Errorf("%v: warning %v", kv, field(out, "warning"))
		}
	}
	if out := callOK(t, auditServer(t, auditHeader, "null"), "n4_read_audit", "period", "last7Days"); !hasField(out, "window") {
		t.Errorf("period last7Days: %s", pyjson.Repr(out))
	}
}

func TestReadAuditSaysWhatItCannotBoundWhenTheOldestRecordIsUnknown(t *testing.T) {
	s := auditServer(t, auditHeader, "null")
	s.Station.OrdRoutes = append([]readtoolstest.OrdRoute{{Needle: "order by timestamp asc", Code: 500}}, s.Station.OrdRoutes...)
	out := callOK(t, s, "n4_read_audit", "user", "nobody")
	if w := field(out, "warning"); !strings.Contains(pyjson.Str(w), "oldest audit record could not be read") ||
		!strings.Contains(pyjson.Str(w), "HTTP 500") || field(windowOf(t, out), "oldest_record") != nil {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
	s = auditServer(t, auditHeader, "null")
	s.Station.OrdRoutes = append([]readtoolstest.OrdRoute{{Needle: "order by timestamp asc", Body: "Encode To String\n"}}, s.Station.OrdRoutes...)
	out = callOK(t, s, "n4_read_audit", "user", "nobody")
	if w := field(out, "warning"); !strings.Contains(pyjson.Str(w), "holds no record at all") ||
		!strings.Contains(pyjson.Str(w), "AuditHistoryService") || field(windowOf(t, out), "oldest_record") != nil {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
}

func TestReadAuditStillFailsLoudlyWhenTheRowsQueryFails(t *testing.T) {
	s := auditServer(t, auditHeader, "0")
	s.Station.OrdRoutes = append([]readtoolstest.OrdRoute{{Needle: "userName", Code: 500}}, s.Station.OrdRoutes...)
	text := callFail(t, s, "n4_read_audit", "user", "nobody")
	if !strings.Contains(text, "AuditHistoryService") || !strings.Contains(text, "HTTP 500") {
		t.Errorf("failure %s", text)
	}
}

// A read that returned rows keeps its count and has no window; only an empty one asks for the oldest record.
func TestReadAuditWithRowsHasNoWindowAndKeepsItsCount(t *testing.T) {
	s := auditServer(t, auditRecords, "3")
	out := callOK(t, s, "n4_read_audit", "user", "admin")
	if hasField(out, "window") || hasField(out, "warning") || field(out, "total_records") != 3 || len(sent(s)) != 2 {
		t.Errorf("reply %s, ORDs %q", pyjson.Repr(out), sent(s))
	}
}
