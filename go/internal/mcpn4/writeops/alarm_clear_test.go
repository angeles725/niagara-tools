package writeops_test

// n4_alarm_force_clear through the write engine [ev: retro lab-415-alarms-and-kit-module Δ8]: the
// plan, the one forceClear call, its read-back, its refusals and its destructive mark.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/registry"
)

const clearQ = "alarm:|bql:select uuid, source, sourceState.encodeToString, ackState.encodeToString, alarmData.forceCleared " +
	"where (uuid = '" + u1 + "' or uuid = '" + u2 + "')|view:file:ITableToCsv"

func TestAlarmForceClearPlansOneForceClearCallAndNoInverse(t *testing.T) {
	db := newOpsDB()
	text, isErr, dry := newOpsRig(t, db, tierA, "station:|slot:/Services").call(t, "n4_alarm_force_clear",
		"uuids", []any{u1, strings.ToUpper(u2)})
	if isErr {
		t.Fatal(text)
	}
	p := get(dry, "plan").(*pyjson.Object)
	if got := pyjson.Repr(get(p, "ops")); got != "[{'channel': 'alarm', 'key': 'forceClear', 'body': {'ids': ['"+u1+"', '"+u2+"']}}]" {
		t.Errorf("ops %s", got)
	}
	notes := pyjson.Repr(get(p, "notes"))
	if got := pyjson.Repr(get(p, "inverse")); got != "[]" || !strings.Contains(notes, "cannot be undone") || !strings.Contains(notes, "adminWrite") {
		t.Errorf("inverse %s, notes %s", got, notes)
	}
	if strings.Join(db.ords, "\n") != clearQ || len(db.calls) != 0 {
		t.Errorf("ords %q, calls %q", db.ords, db.calls)
	}
}

func TestAlarmForceClearSendsTheCallAndReadsTheRecordsBack(t *testing.T) {
	db := newOpsDB()
	_, out := newOpsRig(t, db, tierA, "station:|slot:/Services").both(t, "n4_alarm_force_clear", "uuids", []any{u1, u2})
	if got := strings.Join(db.calls, "\n"); got != "alarm forceClear {'ids': ['"+u1+"', '"+u2+"']}" {
		t.Errorf("calls %q", got)
	}
	want := "{'records': [{'uuid': '" + u1 + "', 'source_state': 'normal', 'ack_state': 'acked', 'force_cleared_by': 'admin'}, " +
		"{'uuid': '" + u2 + "', 'source_state': 'normal', 'ack_state': 'acked', 'force_cleared_by': 'admin'}], " +
		"'not_closed': [], 'permission_failed_classes': []}"
	if get(out, "verdict") != "verified" || pyjson.Repr(get(out, "inverse")) != "[]" || pyjson.Repr(get(out, "observed")) != want {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
}

func TestAlarmForceClearIsAMismatchWhenARecordStaysOpenIsGoneOrAClassIsRefused(t *testing.T) {
	db := newOpsDB()
	db.noApply = true
	_, out := newOpsRig(t, db, tierA, "station:|slot:/Services").both(t, "n4_alarm_force_clear", "uuids", []any{u1, u2})
	if get(out, "verdict") != "mismatch" || pyjson.Repr(get(get(out, "observed").(*pyjson.Object), "not_closed")) != "['"+u1+"', '"+u2+"']" {
		t.Errorf("records left open: %s", pyjson.Repr(out))
	}
	db = newOpsDB()
	db.refuse = []any{"Critical"}
	_, out = newOpsRig(t, db, tierA, "station:|slot:/Services").both(t, "n4_alarm_force_clear", "uuids", []any{u1})
	if get(out, "verdict") != "mismatch" || pyjson.Repr(get(get(out, "observed").(*pyjson.Object), "permission_failed_classes")) != "['Critical']" {
		t.Errorf("a refused class: %s", pyjson.Repr(out))
	}
	db = newOpsDB()
	db.vanish = true // the station keeps a force-cleared record: one that is gone cannot be proven cleared
	_, out = newOpsRig(t, db, tierA, "station:|slot:/Services").both(t, "n4_alarm_force_clear", "uuids", []any{u1})
	if get(out, "verdict") != "mismatch" {
		t.Errorf("a record that vanished: %s", pyjson.Repr(out))
	}
}

func TestAlarmForceClearRefusesBeforeAnyCall(t *testing.T) {
	missing := "aa110470-0000-4000-8000-0000000000ff"
	many := make([]any, 101)
	for i := range many {
		many[i] = u1
	}
	for _, c := range []struct {
		uuids []any
		want  string
	}{
		{[]any{u1, missing, u3}, "no alarm record has uuid " + missing + "; already normal and acked, nothing to clear: " + u3},
		{[]any{u1, u4}, "outside the write scope: " + u4 + " (source local:|station:|slot:/Drivers/BenchModbus/D066)"},
		{[]any{u5}, "source is not a slot path: " + u5},
		{[]any{}, "uuids must hold 1 to 100"},
		{many, "uuids must hold 1 to 100"},
		{[]any{"aa11' or uuid != '"}, "is not a uuid"},
		{[]any{u1, u1}, "is given twice"},
	} {
		db := newOpsDB()
		text, isErr, _ := newOpsRig(t, db, tierA, "station:|slot:/Services").call(t, "n4_alarm_force_clear", "uuids", c.uuids)
		if !isErr || !strings.Contains(text, c.want) || len(db.calls) != 0 {
			t.Errorf("%.20v: %v %s (calls %q)", c.uuids, isErr, text, db.calls)
		}
	}
	db := newOpsDB()
	if text, isErr, _ := newOpsRig(t, opsReadsOnly{db}, tierA, "station:|slot:/Services").call(t, "n4_alarm_force_clear", "uuids", []any{u1}); !isErr ||
		!strings.Contains(text, `cannot call the BOX channel "alarm" (key "forceClear")`) || len(db.ords) != 0 {
		t.Errorf("no Call: %s (ords %q)", text, db.ords)
	}
}

func TestAlarmForceClearIsGatedByTheVersionTierAndMarkedDestructive(t *testing.T) {
	db := newOpsDB()
	r := newOpsRig(t, db, "4.15.3.28", "station:|slot:/Services")
	_, isErr, dry := r.call(t, "n4_alarm_force_clear", "uuids", []any{u1})
	text, isErr2, _ := r.call(t, "n4_alarm_force_clear", "uuids", []any{u1}, "dry_run", false, "confirmation_token", get(dry, "confirmation_token"))
	if isErr || !isErr2 || !strings.Contains(text, "version tier refuses writes") || len(db.calls) != 0 {
		t.Errorf("execute: %v %s (calls %q)", isErr2, text, db.calls)
	}
	for _, tl := range registry.Default().Write {
		if tl.Name != "n4_alarm_force_clear" {
			continue
		}
		ann, _ := tl.Descriptor.Get("annotations")
		if get(ann.(*pyjson.Object), "destructiveHint") != true {
			t.Errorf("annotations %s", pyjson.Repr(ann))
		}
		return
	}
	t.Error("n4_alarm_force_clear is not a registered write tool")
}
