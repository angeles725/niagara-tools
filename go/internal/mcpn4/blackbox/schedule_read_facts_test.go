package blackbox

// n4_read_schedule, the facts that decide whether an edit is safe (#1333): imported,
// cleanup_expired_events, week_of_month_max and editor_readonly, each read from what the station
// gave, null with a note otherwise.

import (
	"fmt"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// weekRegistry is the fixture's registry with the WeekOfMonthSchedule `set` slot carrying the
// range the station accepts: ordinals 0..max (the slot's `x`, the facets of the slot).
func weekRegistry(t testing.TB, max int) map[string]any {
	t.Helper()
	f := loadScheduleFixture(t)
	names := []string{}
	for i := 0; i <= max; i++ {
		names = append(names, fmt.Sprintf("w%d=%d", i, i))
	}
	entry := f.Types["schedule:WeekOfMonthSchedule"].(map[string]any)
	slot := entry["c"].([]any)[0].(map[string]any)
	slot["x"] = "range=E:{" + strings.Join(names, ",") + "}"
	return f.Types
}

func TestReadScheduleAddsTheFactsOfAPlainWeeklySchedule(t *testing.T) {
	t.Parallel()
	r := scheduleRig(t, true, nil)
	r.Station.SetRegistry(weekRegistry(t, 15))
	out := readSchedule(r, "BoolSch")
	if got := jsonOf(t, out["imported"]); got != canon(t, `{"value":false,"ext_type":null}`) {
		t.Errorf("imported = %s", got)
	}
	if out["cleanup_expired_events"] != true {
		t.Errorf("cleanup_expired_events = %v", out["cleanup_expired_events"])
	}
	if out["week_of_month_max"] != float64(15) {
		t.Errorf("week_of_month_max = %v", out["week_of_month_max"])
	}
	ro, _ := out["editor_readonly"].(map[string]any)
	if ro["value"] != nil || jsonOf(t, ro["reasons"]) != canon(t,
		`{"parent_slot_readonly":null,"no_operator_write":null,"has_ext_child":false}`) {
		t.Errorf("editor_readonly = %v", ro)
	}
	notes := fmt.Sprint(out["notes"])
	for _, want := range []string{"editor_readonly", "parent slot", "operator write"} {
		if !strings.Contains(notes, want) {
			t.Errorf("notes lack %q: %s", want, notes)
		}
	}
	if out["last_modified"] != "2026-11-15T22:13:47.960-06:00" || out["kind"] != "boolean" {
		t.Errorf("an existing field changed: %v %v", out["last_modified"], out["kind"])
	}
}

func TestReadScheduleSaysAnExtChildMeansImportedAndReadOnly(t *testing.T) {
	t.Parallel()
	r := scheduleRig(t, true, nil)
	r.Station.SetRegistry(weekRegistry(t, 12))
	r.Add(scheduleHandle(r, "BoolSch"), "ext", "niagaraDriver:NiagaraScheduleImportExt")
	out := readSchedule(r, "BoolSch")
	if got := jsonOf(t, out["imported"]); got != canon(t,
		`{"value":true,"ext_type":"niagaraDriver:NiagaraScheduleImportExt"}`) {
		t.Errorf("imported = %s", got)
	}
	ro, _ := out["editor_readonly"].(map[string]any)
	if ro["value"] != true || jsonOf(t, ro["reasons"]) != canon(t,
		`{"parent_slot_readonly":null,"no_operator_write":null,"has_ext_child":true}`) {
		t.Errorf("editor_readonly = %v", ro)
	}
}

func TestReadScheduleReadsTheWeekOfMonthRangeOfTheStation(t *testing.T) {
	t.Parallel()
	for _, max := range []int{12, 15} {
		r := scheduleRig(t, true, nil)
		r.Station.SetRegistry(weekRegistry(t, max))
		if got := readSchedule(r, "BoolSch")["week_of_month_max"]; got != float64(max) {
			t.Errorf("max %d: week_of_month_max = %v", max, got)
		}
	}
}

// The recorded registry does not describe the range: null with a note, never a guess.
func TestReadScheduleLeavesTheWeekRangeNullWhenTheRegistryDoesNotGiveIt(t *testing.T) {
	t.Parallel()
	r := scheduleRig(t, true, nil)
	out := readSchedule(r, "BoolSch")
	if v, ok := out["week_of_month_max"]; !ok || v != nil {
		t.Errorf("week_of_month_max = %v (present %v)", v, ok)
	}
	if !strings.Contains(fmt.Sprint(out["notes"]), "week_of_month_max") {
		t.Errorf("notes = %v", out["notes"])
	}
}

func TestReadScheduleReadsCleanupExpiredEventsOff(t *testing.T) {
	t.Parallel()
	r := scheduleRig(t, true, nil)
	r.Set(scheduleHandle(r, "BoolSch"), "cleanupExpiredEvents",
		map[string]any{"nm": "p", "n": "cleanupExpiredEvents", "t": "baja:Boolean", "v": "false"})
	// the fake leaves out a false Boolean that has no flags; the station keeps it as flagged (o1)
	r.Station.Do(func(st *boxstation.Station) {
		st.ByHandle("3").Child("BoolSch").Child("cleanupExpiredEvents").Flags = "o1"
	})
	if got := readSchedule(r, "BoolSch")["cleanup_expired_events"]; got != false {
		t.Errorf("cleanup_expired_events = %v", got)
	}
}

// A trigger schedule is no control schedule: the slot is not its own, so null with a note.
func TestReadScheduleSaysATriggerHasNoCleanupSlot(t *testing.T) {
	t.Parallel()
	r := scheduleRig(t, true, nil)
	out := readSchedule(r, "TrigSch")
	if v, ok := out["cleanup_expired_events"]; !ok || v != nil {
		t.Errorf("cleanup_expired_events = %v (present %v)", v, ok)
	}
	if !strings.Contains(fmt.Sprint(out["notes"]), "cleanup_expired_events") {
		t.Errorf("notes = %v", out["notes"])
	}
}

func TestReadScheduleStaysAReadWithoutAToken(t *testing.T) {
	t.Parallel()
	r := scheduleRig(t, true, nil)
	if _, ok := readSchedule(r, "BoolSch")["confirmation_token"]; ok {
		t.Error("a read issued a token")
	}
}

// scheduleHandle is the handle of the Folder child name.
func scheduleHandle(r *Rig, name string) (h string) {
	r.T.Helper()
	r.Station.Do(func(st *boxstation.Station) { h = st.ByHandle("3").Child(name).Handle })
	return h
}
