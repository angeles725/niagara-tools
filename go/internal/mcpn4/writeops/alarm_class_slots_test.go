package writeops_test

// permission_failed_class_slots of n4_ack_alarm, n4_alarm_note and n4_alarm_force_clear: the
// station names a refused class by its display name; the slot name is what alarm_class takes.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

const slotsKey = "permission_failed_class_slots"

// classTable is the alarm class query answered with each class's slot path and display name; two
// classes share the display name "Twin".
const classTable = "Slot Path,Display Name\n" +
	"slot:/Services/AlarmService/defaultAlarmClass,Default Alarm Class\n" +
	"slot:/Services/AlarmService/Critical,Critical\n" +
	"slot:/Services/AlarmService/twinA,Twin\n" +
	"slot:/Services/AlarmService/twinB,Twin\n"

var refusedByText = []any{"Default Alarm Class", "Critical", "Mystery", "Twin"}

const wantSlots = "[{'class': 'defaultAlarmClass', 'as_reported': 'Default Alarm Class'}, " +
	"{'class': 'Critical', 'as_reported': 'Critical'}, {'class': None, 'as_reported': 'Mystery'}, " +
	"{'class': None, 'as_reported': 'Twin'}]"

func classReads(ords []string) int {
	n := 0
	for _, o := range ords {
		if strings.Contains(o, "from alarm:AlarmClass") {
			n++
		}
	}
	return n
}

func TestRefusedClassesResolveToTheirSlotNames(t *testing.T) {
	for _, tool := range []string{"n4_alarm_note", "n4_alarm_force_clear"} {
		db := newOpsDB()
		db.refuse, db.classes = refusedByText, classTable
		kv := []any{"uuids", []any{u1}}
		if tool == "n4_alarm_note" {
			kv = append(kv, "notes", "hello")
		}
		_, out := newOpsRig(t, db, tierA, "station:|slot:/Services").both(t, tool, kv...)
		obs := get(out, "observed").(*pyjson.Object)
		if get(out, "verdict") != "mismatch" || pyjson.Repr(get(obs, slotsKey)) != wantSlots ||
			pyjson.Repr(get(obs, "permission_failed_classes")) != "['Default Alarm Class', 'Critical', 'Mystery', 'Twin']" ||
			classReads(db.ords) != 1 {
			t.Errorf("%s: %s (class reads %d)", tool, pyjson.Repr(obs), classReads(db.ords))
		}
	}
	db := newAlarmDB()
	db.failClasses, db.classes = refusedByText, classTable
	_, out := newAckRig(t, db).ackBoth(t, "uuids", []any{u1})
	obs := get(out, "observed").(*pyjson.Object)
	if get(out, "verdict") != "mismatch" || pyjson.Repr(get(obs, slotsKey)) != wantSlots || classReads(db.ords) != 1 {
		t.Errorf("n4_ack_alarm: %s (class reads %d)", pyjson.Repr(obs), classReads(db.ords))
	}
}

func TestRefusedClassesAreNullWhenTheStationCannotNameThem(t *testing.T) {
	db := newOpsDB()
	db.refuse = []any{"Default Alarm Class"} // classes "": the alarm class read has no rows
	_, out := newOpsRig(t, db, tierA, "station:|slot:/Services").both(t, "n4_alarm_force_clear", "uuids", []any{u1})
	obs := get(out, "observed").(*pyjson.Object)
	if get(out, "verdict") != "mismatch" || pyjson.Repr(get(obs, slotsKey)) != "[{'class': None, 'as_reported': 'Default Alarm Class'}]" {
		t.Errorf("unreadable class table: %s", pyjson.Repr(obs))
	}
}

func TestNoClassSlotsAndNoClassReadWhenNoClassIsRefused(t *testing.T) {
	db := newOpsDB()
	db.classes = classTable
	_, out := newOpsRig(t, db, tierA, "station:|slot:/Services").both(t, "n4_alarm_note", "uuids", []any{u1}, "notes", "hello")
	if _, has := get(out, "observed").(*pyjson.Object).Get(slotsKey); has || classReads(db.ords) != 0 {
		t.Errorf("note: %s (class reads %d)", pyjson.Repr(get(out, "observed")), classReads(db.ords))
	}
	ack := newAlarmDB()
	ack.classes = classTable
	_, out = newAckRig(t, ack).ackBoth(t, "uuids", []any{u1})
	if _, has := get(out, "observed").(*pyjson.Object).Get(slotsKey); has || classReads(ack.ords) != 0 {
		t.Errorf("ack: %s (class reads %d)", pyjson.Repr(get(out, "observed")), classReads(ack.ords))
	}
}
