package readtools_test

// n4_audit_trail_health (#1192): what the records of the two histories show: a gap, an out-of-order
// record, a Clear, a record with no user, and a history that cannot be read.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

func trailOn(t *testing.T, audit, sec trailHist, kv ...any) *pyjson.Object {
	t.Helper()
	s := trailRig(t, trailSource(svcPath, "true", "1:5000", "roll"), trailSource(secPath, "true", "1:5000", "roll"), audit, sec)
	return callOK(t, s, "n4_audit_trail_health", kv...)
}

func TestAuditTrailHealthListsAGapLongerThanTheThreshold(t *testing.T) {
	audit := trailHist{records: []trailRec{{at: trailTime(12, 8), op: "Changed", user: "admin"}, {at: trailTime(9, 8), op: "Changed", user: "admin"}, {at: trailTime(9, 7), op: "Changed", user: "admin"}}}
	out := trailOn(t, audit, quiet(2))
	want := "[{'source': 'AuditHistory', 'from': '" + trailTime(9, 8) + "', 'to': '" + trailTime(12, 8) + "', 'gap': '3d'}]"
	if got := pyjson.Repr(field(out, "gaps")); got != want {
		t.Errorf("gaps %s\nwant %s", got, want)
	}
	if note, _ := field(out, "gap_note").(string); !strings.Contains(note, "quiet station") || !strings.Contains(note, "not proof") {
		t.Errorf("gap_note %q", note)
	}
	if got := pyjson.Repr(field(trailOn(t, audit, quiet(2), "gap_threshold", "4d"), "gaps")); got != "[]" {
		t.Errorf("with 4d: %s", got)
	}
}

func TestAuditTrailHealthListsAnOutOfOrderRecord(t *testing.T) {
	audit := trailHist{records: []trailRec{{at: trailTime(12, 8), op: "Changed (Out of order, actual: 2026-11-10 08:00)", user: "admin", slot: "x", target: "slot:/A"}, {at: trailTime(12, 7), op: "Changed", user: "admin"}}}
	out := trailOn(t, audit, quiet(2))
	if got := pyjson.Repr(field(out, "out_of_order")); got != "[{'source': 'AuditHistory', 'timestamp': '"+trailTime(12, 8)+"', 'operation': 'Changed (Out of order, actual: 2026-11-10 08:00)'}]" {
		t.Errorf("out_of_order %s", got)
	}
}

func TestAuditTrailHealthListsAClearRecord(t *testing.T) {
	audit := trailHist{records: []trailRec{{at: trailTime(12, 8), op: "Invoked", user: "", slot: "Clear", target: "history:/FakeStation/AuditHistory"},
		{at: trailTime(12, 7), op: "Invoked", user: "admin", slot: "Clear before 2026-11-01", target: "history:/FakeStation/Foo"},
		{at: trailTime(12, 6), op: "Invoked", user: "admin", slot: "Reset", target: "slot:/A"}}}
	out := trailOn(t, audit, quiet(2))
	if got := pyjson.Repr(field(out, "clear_records")); got != "[{'source': 'AuditHistory', 'timestamp': '"+trailTime(12, 8)+"', 'slot': 'Clear', 'target': 'history:/FakeStation/AuditHistory', 'user': None}, "+
		"{'source': 'AuditHistory', 'timestamp': '"+trailTime(12, 7)+"', 'slot': 'Clear before 2026-11-01', 'target': 'history:/FakeStation/Foo', 'user': 'admin'}]" {
		t.Errorf("clear_records %s", got)
	}
}

func TestAuditTrailHealthListsARecordWithNoUser(t *testing.T) {
	sec := trailHist{records: []trailRec{{at: trailTime(12, 8), op: "Login", user: ""}, {at: trailTime(12, 7), op: "Login", user: "admin"}}}
	out := trailOn(t, quiet(2), sec)
	if got := pyjson.Repr(field(out, "empty_user")); got != "[{'source': 'SecurityHistory', 'timestamp': '"+trailTime(12, 8)+"', 'operation': 'Login'}]" {
		t.Errorf("empty_user %s", got)
	}
}

func TestAuditTrailHealthGivesAnUnreadableHistoryAsNullAndKeepsTheRest(t *testing.T) {
	out := trailOn(t, trailHist{fail: 500, records: quiet(2).records}, quiet(2))
	sources := field(out, "sources").([]any)
	audit, sec := sources[0].(*pyjson.Object), sources[1].(*pyjson.Object)
	if v, ok := field(audit, "history").(*pyjson.Object).Get("records"); !ok || v != nil {
		t.Errorf("audit history %s", pyjson.Repr(field(audit, "history")))
	}
	if note, _ := field(field(audit, "history").(*pyjson.Object), "note").(string); !strings.Contains(note, "count") {
		t.Errorf("note %q", note)
	}
	if field(field(sec, "history").(*pyjson.Object), "records") != 2 || field(audit, "enabled") != true || field(audit, "full_policy") != "roll" {
		t.Errorf("the rest is lost: %s", pyjson.Repr(out))
	}
}

func TestAuditTrailHealthGivesAnUnreadableSourceAsNull(t *testing.T) {
	s := trailRig(t, "garbage", trailSource(secPath, "true", "1:5000", "roll"), quiet(2), quiet(2))
	out := callOK(t, s, "n4_audit_trail_health")
	svc := field(out, "sources").([]any)[0].(*pyjson.Object)
	if field(svc, "enabled") != nil || field(svc, "capacity") != nil || field(svc, "note") == nil {
		t.Errorf("service %s", pyjson.Repr(svc))
	}
}

func TestAuditTrailHealthSaysWhenOnlyTheNewestRecordsWereRead(t *testing.T) {
	audit := quiet(3)
	audit.count = 6000
	out := trailOn(t, audit, quiet(2))
	notes := pyjson.Repr(field(out, "notes"))
	if !strings.Contains(notes, "AuditHistory: the newest 3 of 6000 records were read") {
		t.Errorf("notes %s", notes)
	}
	if got := field(field(out, "sources").([]any)[0].(*pyjson.Object), "history").(*pyjson.Object); field(got, "records") != 6000 || field(got, "records_read") != 3 {
		t.Errorf("history %s", pyjson.Repr(got))
	}
}
