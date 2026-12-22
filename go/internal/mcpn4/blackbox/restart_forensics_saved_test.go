package blackbox

// The stationManager page of a 4.15.6.20 station prints lastSuccessfulSaveTime the way the sysInfo page prints its times:
// localized text with the zone name and no seconds ("13 dic 2026 23:11 CST"), not an ISO time (#1309). The reader took
// the ISO form only, so last_save.time was always null and the loss window never computed. The station's own clock (its
// systemTime, with its offset) gives the offset the printed time is read in.

import (
	"reflect"
	"strings"
	"testing"
)

func TestRestartForensicsReadsTheLocalizedLastSaveTimeInTheStationsOffset(t *testing.T) {
	t.Parallel()
	r, sv := rfRig(t, "4.15.6.20")
	shxServeSpy(sv, rfManager, rfStatsPage("15 nov 2026 18:30 CST"))
	out := rfRun(r)
	save := out["last_save"].(map[string]any)
	if save["raw"] != "15 nov 2026 18:30 CST" || save["time"] != "2026-11-15T18:30:00.000-06:00" || save["note"] != nil {
		t.Errorf("last_save = %v", save)
	}
	want := map[string]any{"from": "2026-11-15T18:30:00.000-06:00", "to": "2026-11-15T20:49:00.000-06:00", "seconds": 8340.0}
	got, _ := out["loss_window"].(map[string]any)
	if got == nil || got["from"] != want["from"] || got["to"] != want["to"] || got["seconds"] != want["seconds"] {
		t.Errorf("loss_window = %v, want %v", out["loss_window"], want)
	}
}

func TestRestartForensicsReadsAnEnglishMonthAndKeepsAnUnreadableLastSaveNull(t *testing.T) {
	t.Parallel()
	r, sv := rfRig(t, "4.15.6.20")
	shxServeSpy(sv, rfManager, rfStatsPage("15 Nov 2026 18:30 CST"))
	if save := rfRun(r)["last_save"].(map[string]any); save["time"] != "2026-11-15T18:30:00.000-06:00" {
		t.Errorf("English month: last_save = %v", save)
	}
	shxServeSpy(sv, rfManager, rfStatsPage("sometime last week"))
	out := rfRun(r)
	save := out["last_save"].(map[string]any)
	if save["time"] != nil || save["raw"] != "sometime last week" || save["note"] == nil {
		t.Errorf("last_save = %v", save)
	}
	if lw := out["loss_window"]; !reflect.DeepEqual(lw, nil) {
		t.Errorf("loss_window = %v", lw)
	}
}

// SecurityHistory keeps 500 records and rolls: on the lab station the Startup of the last boot was gone within the hour,
// pushed out by the Login records of the tool calls made since. An empty answer says so instead of "the newest event is
// not a Startup".
func TestRestartForensicsSaysTheSecurityHistoryMayHaveRolledWhenItHoldsNoStartupOrShutdown(t *testing.T) {
	t.Parallel()
	r, _ := rfRig(t, "4.15.6.20")
	events := rfRun(r)["audit_events"].(map[string]any)
	note, _ := events["note"].(string)
	if len(events["records"].([]any)) != 0 || !strings.Contains(note, "holds no Startup or Shutdown") || !strings.Contains(note, "rolls") {
		t.Errorf("audit_events = %v", events)
	}
}
