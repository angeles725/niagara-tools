package blackbox

// #1337: a write is live in memory and on disk only at the next station save; its reply says
// persisted false and when the auto-save period would put it on disk.

import (
	"strings"
	"testing"
)

const savePeriodSlot = "stationAutoSaveFrequency"

func persisted(t *testing.T, out map[string]any) (any, any, string) {
	t.Helper()
	note, _ := out["persist_note"].(string)
	return out["persisted"], out["auto_save_minutes"], note
}

func TestSetSlotAndSetScheduleSayPersistedFalseAndTheAutoSavePeriod(t *testing.T) {
	t.Parallel()
	r, _, ord := calcRig(t)
	shxSystemService(r.Station, map[string][2]string{savePeriodSlot: {"baja:RelTime", "1800000"}})
	out := r.Srv.RunWrite("n4_set_slot", Args{"ord": ord, "slot": "out", "value": 5.5, "value_type": "baja:StatusNumeric"})
	p, minutes, note := persisted(t, out)
	if p != false || minutes != 30.0 || !strings.Contains(note, "live now; on disk after the next station save or the auto-save in 30 minutes") {
		t.Errorf("set_slot: %v", out)
	}
	s := scheduleWriteRig(t)
	shxSystemService(s.Station, map[string][2]string{savePeriodSlot: {"baja:RelTime", "7200000"}})
	out = s.Srv.RunWrite("n4_set_schedule", setSchedule("BoolSch", mondayRange()))
	p, minutes, note = persisted(t, out)
	if out["verdict"] != "verified" || p != false || minutes != 120.0 || !strings.Contains(note, "auto-save in 120 minutes") {
		t.Errorf("set_schedule: %v", out)
	}
}

// A station that does not answer the SystemService gives null and the reason, never a period.
func TestAnUnreadablePeriodIsNullWithANote(t *testing.T) {
	t.Parallel()
	r, _, ord := calcRig(t)
	out := r.Srv.RunWrite("n4_set_slot", Args{"ord": ord, "slot": "out", "value": 5.5, "value_type": "baja:StatusNumeric"})
	p, minutes, note := persisted(t, out)
	if _, has := out["auto_save_minutes"]; !has || p != false || minutes != nil || !strings.Contains(note, "could not be read") ||
		!strings.HasPrefix(note, "live now; on disk after the next station save") {
		t.Errorf("out = %v", out)
	}
}

// Nothing was written by a dry run: its reply has none of the three fields.
func TestADryRunReplyHasNoPersistenceFields(t *testing.T) {
	t.Parallel()
	r, _, ord := calcRig(t)
	shxSystemService(r.Station, map[string][2]string{savePeriodSlot: {"baja:RelTime", "1800000"}})
	plan := r.Srv.Dry("n4_set_slot", Args{"ord": ord, "slot": "out", "value": 5.5, "value_type": "baja:StatusNumeric"})
	for _, k := range []string{"persisted", "persist_note", "auto_save_minutes"} {
		if _, has := plan[k]; has {
			t.Errorf("the dry run has %s", k)
		}
	}
}

// n4_save_station reports its own persisted; the note is not added to it.
func TestTheSaveReplyKeepsItsOwnPersisted(t *testing.T) {
	t.Parallel()
	d := destructiveRig(t, nil)
	shxSystemService(d.Station, map[string][2]string{savePeriodSlot: {"baja:RelTime", "1800000"}})
	out := d.Srv.RunWrite("n4_save_station", nil)
	for _, k := range []string{"persist_note", "auto_save_minutes"} {
		if _, has := out[k]; has {
			t.Errorf("the save reply has %s", k)
		}
	}
	if out["persisted"] != "unknown" {
		t.Errorf("persisted = %v", out["persisted"])
	}
}
