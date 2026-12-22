package blackbox

// n4_clock_check (#1284): was the station clock stepped since boot, by how much, and is the time
// source sane. Read-only.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	clkLogHeader = "Timestamp,Message\n"
	clkAudHeader = "Timestamp,Operation,Target,Slot,Old,New,User\n"
)

func clkCheck(r *Rig) map[string]any { return r.Srv.OK("n4_clock_check", nil) }

func TestClockCheckStationNeverSteppedIsZeroWithNoEvents(t *testing.T) {
	t.Parallel()
	r, sv := clkRig(t, clkBoot, clkNow)
	clkEvents(sv, clkLogHeader, clkAudHeader)
	out := clkCheck(r)
	step := out["step"].(map[string]any)
	if step["status"] != "ok" || step["stepped"] != false || step["boot_time"] != clkBoot || step["current_time"] != clkNow {
		t.Errorf("step = %v", step)
	}
	if got := step["step_since_boot_s"].(float64); got < 4 || got > 6 { // minutes printed: 14040 s against 14034.985 s of ticks
		t.Errorf("step_since_boot_s = %v", got)
	}
	if !reflect.DeepEqual(out["events"], []any{}) || out["events_status"] != "ok" || out["clock_floor"] != false {
		t.Errorf("events = %v (%v), floor = %v", out["events"], out["events_status"], out["clock_floor"])
	}
	gdrContains(t, "note", out["note"], "cannot say who changed its clock", "under 1 s is not announced", "DST")
	if out["time_zone"] != "America/Mexico_City" || out["system_time"] != "2026-11-16T00:44:10.000-06:00" {
		t.Errorf("time_zone = %v, system_time = %v", out["time_zone"], out["system_time"])
	}
}

func TestClockCheckAnHourAheadIsSteppedWithItsEvent(t *testing.T) {
	t.Parallel()
	r, sv := clkRig(t, clkBoot, "16 nov 2026 01:44 CST")
	clkEvents(sv, clkLogHeader+"2026-11-16T01:30:00.000-06:00,System clock modified: 3600000ms\n", clkAudHeader)
	out := clkCheck(r)
	step := out["step"].(map[string]any)
	if got := step["step_since_boot_s"].(float64); step["stepped"] != true || got < 3590 || got > 3620 {
		t.Errorf("step = %v", step)
	}
	gdrContains(t, "net note", step["note"], "net step", "cancel")
	ev := objects(out["events"])
	if len(ev) != 1 || ev[0]["ms"] != 3600000.0 || ev[0]["source"] != "log" || ev[0]["logger"] != "sys.engine" {
		t.Errorf("events = %v", ev)
	}
}

func TestClockCheckAuditTimeSynchRecordsAreEventsNewestFirst(t *testing.T) {
	t.Parallel()
	r, sv := clkRig(t, clkBoot, clkNow)
	clkEvents(sv, clkLogHeader+"2026-11-15T22:00:00.000-06:00,System clock modified: 5000ms\n",
		clkAudHeader+"2026-11-16T00:10:00.000-06:00,Changed,Station,UTC Time Synch,old,new,10.0.0.5\n")
	ev := objects(clkCheck(r)["events"])
	if len(ev) != 2 || ev[0]["source"] != "audit" || ev[0]["operation"] != "UTC Time Synch" || ev[0]["user"] != "10.0.0.5" ||
		ev[1]["source"] != "log" || ev[1]["ms"] != 5000.0 {
		t.Errorf("events = %v", ev)
	}
}

func TestClockCheckNtpIsNullWhenTheStationHasNoService(t *testing.T) {
	t.Parallel()
	r, _ := clkRig(t, clkBoot, clkNow)
	out := clkCheck(r)
	if v, has := out["ntp"]; !has || v != nil {
		t.Errorf("ntp = %v (present %v)", v, has)
	}
}

func TestClockCheckNtpReportsTheStationsOwnValues(t *testing.T) {
	t.Parallel()
	r, _ := clkRig(t, clkBoot, clkNow)
	clkNtp(r, "true", "true")
	ntp := clkCheck(r)["ntp"].(map[string]any)
	if ntp["present"] != true || ntp["enabled"] != true || ntp["sync_at_boot"] != true ||
		!reflect.DeepEqual(ntp["servers"], []any{map[string]any{"name": "server1", "value": "pool.ntp.org"}}) {
		t.Errorf("ntp = %v", ntp)
	}
}

func TestClockCheckYear1970IsBelowTheLicenceFloor(t *testing.T) {
	t.Parallel()
	r, _ := clkRig(t, "1 ene 1970 00:00 UTC", "1 ene 1970 00:03 UTC")
	out := clkCheck(r)
	if out["clock_floor"] != true {
		t.Errorf("clock_floor = %v", out["clock_floor"])
	}
	gdrContains(t, "floor note", out["clock_floor_note"], "licence file", "only at start")
}

// A page that cannot be read, or times that cannot be compared, are not_checked, never stepped false.
func TestClockCheckUnreadableTimesAreNotCheckedNeverNotStepped(t *testing.T) {
	t.Parallel()
	r, sv := clkRig(t, clkBoot, clkNow)
	shxServeSpy(sv, rtSysInfo, boxstation.SpyPage{Status: 403})
	step := clkCheck(r)["step"].(map[string]any)
	if step["status"] == "ok" || step["stepped"] != nil || step["step_since_boot_s"] != nil || step["reason"] == nil {
		t.Errorf("forbidden page: step = %v", step)
	}
	for name, times := range map[string][2]string{"zone differs (a DST change)": {"15 mar 2026 20:50 CST", "16 mar 2026 00:44 CDT"},
		"unparsable": {"yesterday", "today"}} {
		r2, _ := clkRig(t, times[0], times[1])
		step := clkCheck(r2)["step"].(map[string]any)
		if step["status"] != "not_checked" || step["stepped"] != nil || !strings.Contains(step["reason"].(string), "printed") {
			t.Errorf("%s: step = %v", name, step)
		}
	}
}

func TestClockCheckEventsAreNotCheckedWhenTheLogCannotBeRead(t *testing.T) {
	t.Parallel()
	r, _ := clkRig(t, clkBoot, clkNow) // no route answers the history reads: 404
	out := clkCheck(r)
	if out["events"] != nil || out["events_status"] != "not_checked" || out["events_note"] == nil {
		t.Errorf("events = %v (%v) note %v", out["events"], out["events_status"], out["events_note"])
	}
}
