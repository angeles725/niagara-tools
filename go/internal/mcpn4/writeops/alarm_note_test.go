package writeops_test

// n4_alarm_note through the write engine [ev: retro lab-415-alarms-and-kit-module Δ8]: the plan,
// the one addNoteToAlarms call, its read-back and its refusals.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

const (
	tierA  = "4.14.0.162"
	notesQ = "alarm:|bql:select uuid, source, alarmData.notes where (uuid = '" + u1 + "' or uuid = '" + u3 + "')|view:file:ITableToCsv"
)

func TestAlarmNotePlansOneAddNoteToAlarmsCallAndNoInverse(t *testing.T) {
	db := newOpsDB()
	text, isErr, dry := newOpsRig(t, db, tierA, "station:|slot:/Services").call(t, "n4_alarm_note",
		"uuids", []any{u1, strings.ToUpper(u3)}, "notes", "checked on site")
	if isErr {
		t.Fatal(text)
	}
	p := get(dry, "plan").(*pyjson.Object)
	if got := pyjson.Repr(get(p, "ops")); got != "[{'channel': 'alarm', 'key': 'addNoteToAlarms', 'body': {'ids': ['"+u1+"', '"+u3+
		"'], 'notes': 'checked on site', 'a': False}}]" {
		t.Errorf("ops %s", got)
	}
	if got := pyjson.Repr(get(p, "inverse")); got != "[]" || !strings.Contains(pyjson.Repr(get(p, "notes")), "cannot be removed") {
		t.Errorf("inverse %s, notes %s", got, pyjson.Repr(get(p, "notes")))
	}
	if strings.Join(db.ords, "\n") != notesQ || len(db.calls) != 0 {
		t.Errorf("ords %q, calls %q", db.ords, db.calls)
	}
}

func TestAlarmNoteSendsTheNoteAndReadsItBack(t *testing.T) {
	db := newOpsDB()
	_, out := newOpsRig(t, db, tierA, "station:|slot:/Services").both(t, "n4_alarm_note", "uuids", []any{u1, u3}, "notes", "checked on site")
	if got := strings.Join(db.calls, "\n"); got != "alarm addNoteToAlarms {'ids': ['"+u1+"', '"+u3+"'], 'notes': 'checked on site', 'a': False}" {
		t.Errorf("calls %q", got)
	}
	obs := get(out, "observed").(*pyjson.Object)
	if get(out, "verdict") != "verified" || pyjson.Repr(get(out, "inverse")) != "[]" || pyjson.Repr(get(obs, "without_note")) != "[]" ||
		pyjson.Repr(get(obs, "permission_failed_classes")) != "[]" {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
	first := pyjson.Repr(get(get(obs, "records").([]any)[0].(*pyjson.Object), "latest"))
	if first != "'## 2026-12-11T10:00:00.000-06:00 - API ##checked on site'" {
		t.Errorf("latest %s", first)
	}
	if got := pyjson.Repr(get(out, "requested")); got != "{'uuids': ['"+u1+"', '"+u3+"'], 'notes': 'checked on site'}" {
		t.Errorf("requested %s", got)
	}
}

// A record that already holds the same text still needs one more copy to be verified, and a
// multi-line note is compared as the CSV read returns it (no newline).
func TestAlarmNoteCountsTheNoteAgainstWhatTheRecordHeld(t *testing.T) {
	db := newOpsDB()
	_, out := newOpsRig(t, db, tierA, "station:|slot:/Services").both(t, "n4_alarm_note", "uuids", []any{u3}, "notes", "seen")
	if get(out, "verdict") != "verified" || strings.Count(db.notes[u3], "seen") != 2 {
		t.Errorf("a repeated note: %s / %s", pyjson.Repr(get(out, "observed")), db.notes[u3])
	}
	db = newOpsDB()
	if _, out = newOpsRig(t, db, tierA, "station:|slot:/Services").both(t, "n4_alarm_note", "uuids", []any{u1}, "notes", "line one\nline two"); get(out, "verdict") != "verified" {
		t.Errorf("a two-line note: %s", pyjson.Repr(out))
	}
}

func TestAlarmNoteIsAMismatchWhenARecordHoldsNoNewNoteOrAClassIsRefused(t *testing.T) {
	db := newOpsDB()
	db.noApply = true
	_, out := newOpsRig(t, db, tierA, "station:|slot:/Services").both(t, "n4_alarm_note", "uuids", []any{u1, u3}, "notes", "seen")
	obs := get(out, "observed").(*pyjson.Object)
	if get(out, "verdict") != "mismatch" || pyjson.Repr(get(obs, "without_note")) != "['"+u1+"', '"+u3+"']" {
		t.Errorf("no note added: %s", pyjson.Repr(out))
	}
	db = newOpsDB()
	db.refuse = []any{"Critical"}
	_, out = newOpsRig(t, db, tierA, "station:|slot:/Services").both(t, "n4_alarm_note", "uuids", []any{u1}, "notes", "hello")
	if get(out, "verdict") != "mismatch" || pyjson.Repr(get(get(out, "observed").(*pyjson.Object), "permission_failed_classes")) != "['Critical']" {
		t.Errorf("a refused class: %s", pyjson.Repr(out))
	}
}

func TestAlarmNoteRefusesBeforeAnyCall(t *testing.T) {
	missing := "aa110470-0000-4000-8000-0000000000ff"
	many := make([]any, 101)
	for i := range many {
		many[i] = u1
	}
	long := strings.Repeat("x", 1001)
	for _, c := range []struct {
		uuids []any
		notes any
		want  string
	}{
		{[]any{u1, missing}, "n", "no alarm record has uuid " + missing},
		{[]any{u1, u4}, "n", "outside the write scope: " + u4 + " (source local:|station:|slot:/Drivers/BenchModbus/D066)"},
		{[]any{u5}, "n", "source is not a slot path: " + u5 + " (source local:|station:|h:12)"},
		{[]any{}, "n", "uuids must hold 1 to 100"},
		{many, "n", "uuids must hold 1 to 100"},
		{[]any{"aa11' or uuid != '"}, "n", "is not a uuid"},
		{[]any{u1, u1}, "n", "is given twice"},
		{[]any{u1}, "", "notes must be a non-empty string of at most 1000 characters"},
		{[]any{u1}, "  \n", "notes must be a non-empty string"},
		{[]any{u1}, long, "notes must be a non-empty string"},
	} {
		db := newOpsDB()
		text, isErr, _ := newOpsRig(t, db, tierA, "station:|slot:/Services").call(t, "n4_alarm_note", "uuids", c.uuids, "notes", c.notes)
		if !isErr || !strings.Contains(text, c.want) || len(db.calls) != 0 {
			t.Errorf("%.20v: %v %s (calls %q)", c.uuids, isErr, text, db.calls)
		}
	}
	db := newOpsDB()
	if text, isErr, _ := newOpsRig(t, opsReadsOnly{db}, tierA, "station:|slot:/Services").call(t, "n4_alarm_note", "uuids", []any{u1}, "notes", "n"); !isErr ||
		!strings.Contains(text, `cannot call the BOX channel "alarm" (key "addNoteToAlarms")`) || len(db.ords) != 0 {
		t.Errorf("no Call: %s (ords %q)", text, db.ords)
	}
}

// A 4.15 station is tier B: the dry run still plans, the execution is refused before any call.
func TestAlarmNoteIsGatedByTheVersionTier(t *testing.T) {
	db := newOpsDB()
	r := newOpsRig(t, db, "4.15.3.28", "station:|slot:/Services")
	text, isErr, dry := r.call(t, "n4_alarm_note", "uuids", []any{u1}, "notes", "n")
	if isErr || get(get(dry, "tier_gate").(*pyjson.Object), "would_block") != true {
		t.Fatalf("dry run: %v %s", isErr, text)
	}
	text, isErr, _ = r.call(t, "n4_alarm_note", "uuids", []any{u1}, "notes", "n", "dry_run", false, "confirmation_token", get(dry, "confirmation_token"))
	if !isErr || !strings.Contains(text, "version tier refuses writes") || len(db.calls) != 0 {
		t.Errorf("execute: %v %s (calls %q)", isErr, text, db.calls)
	}
}
