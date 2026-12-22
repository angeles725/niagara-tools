package blackbox

// n4_station_health platform=true, from the one SystemService load: the controller's own fault
// flags with their thresholds, the filesystems, the engine watchdog and the auto-save (#1189).

import (
	"reflect"
	"strings"
	"testing"
)

func pfQnxRig(t *testing.T) *Rig {
	r, _ := pfRig(t, licRecorded(t))
	pfService(r, svcQnx, append(append([]svcSlot{}, svcBase...), append(svcController, svcRamDisk...)...), pfWith(pfRoomyMemory, map[string][2]string{
		"lowDiskSpace": {"baja:Boolean", "true"}, "freeHeap": {"baja:Integer", "40"}}))
	pfFilesystems(r, [3]string{"flash", "1000000", "400000"})
	return r
}

// A QNX controller whose lowDiskSpace is true: one warning naming the flag and its threshold; a
// flag the load left out is its declared default (false), never missing.
func TestPlatformFaultsOfAControllerWithLowDiskSpace(t *testing.T) {
	t.Parallel()
	r := pfQnxRig(t)
	loads := pfCountSystemLoads(r.Station)
	p := pfPlatform(t, r, pfArgs(nil))
	if p["service_type"] != svcQnx || p["host_class"] != "controller" {
		t.Errorf("service_type %v, host_class %v", p["service_type"], p["host_class"])
	}
	disk := pfFlag(t, p, "lowDiskSpace")
	if disk == nil || disk["value"] != true || !reflect.DeepEqual(disk["threshold"], map[string]any{"minFreeDiskPercentage": 10.0}) {
		t.Errorf("lowDiskSpace = %v", disk)
	}
	if heap := pfFlag(t, p, "lowHeap"); heap == nil || heap["value"] != false ||
		!reflect.DeepEqual(heap["threshold"], map[string]any{"minFreeHeap": 16.0}) || pfMap(heap["measured"])["freeHeap"] != 40.0 {
		t.Errorf("lowHeap = %v", heap)
	}
	faults := pfMap(p["faults"])
	if faults["applicable"] != true || len(objects(faults["flags"])) != 7 || len(pfList(faults["absent"])) != 0 {
		t.Errorf("faults = %v", faults)
	}
	if len(pfOwnWarnings(p)) != 1 || !pfWarned(p, "lowDiskSpace", "minFreeDiskPercentage", "10") {
		t.Errorf("warnings = %v", p["warnings"])
	}
	if *loads != 1 { // no request beyond the load the system section makes
		t.Errorf("SystemService loads = %d, want 1", *loads)
	}
}

// A JACE-9000 class service has no RAM-disk slot: the flag is absent, not false, and nothing fails.
func TestPlatformFaultsOfAServiceWithoutRamDiskSlots(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	pfService(r, svcNpsdk, append(append([]svcSlot{}, svcBase...), svcController...), pfRoomyMemory)
	pfFilesystems(r, [3]string{"flash", "1000000", "400000"})
	p := pfPlatform(t, r, pfArgs(nil))
	if pfFlag(t, p, "lowRamDiskSpace") != nil || pfFlag(t, p, "lowHeap") == nil {
		t.Errorf("faults = %v", p["faults"])
	}
	faults := pfMap(p["faults"])
	if !reflect.DeepEqual(faults["absent"], []any{"lowRamDiskSpace"}) || len(objects(faults["flags"])) != 6 {
		t.Errorf("faults = %v", faults)
	}
	if _, failed := p["faults_note"]; failed || len(pfOwnWarnings(p)) != 0 || p["host_class"] != "controller" {
		t.Errorf("warnings %v, note %v, host_class %v", p["warnings"], p["faults_note"], p["host_class"])
	}
}

// A Windows Supervisor: no threshold slots (not applicable, not an error), its filesystems
// listed, and the 10 % free warning says the 10 % is the controller default.
func TestPlatformFaultsAndFilesystemsOfASupervisor(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	pfService(r, svcWin32, svcBase, pfRoomyMemory)
	pfFilesystems(r, [3]string{"C$3a$5c", "500000000", "30000000"}, [3]string{"D$3a$5c", "100000000", "50000000"})
	p := pfPlatform(t, r, pfArgs(nil))
	want := map[string]any{"applicable": false, "note": "not applicable: this host has no threshold slots"}
	if !reflect.DeepEqual(p["faults"], want) || p["host_class"] != "supervisor" || p["service_type"] != svcWin32 {
		t.Errorf("faults = %v, host_class %v", p["faults"], p["host_class"])
	}
	fs := objects(p["filesystems"])
	if len(fs) != 2 || fs[0]["name"] != `C:\` || fs[0]["total_kb"] != 500000000.0 || fs[0]["free_kb"] != 30000000.0 ||
		fs[0]["free_percent"] != 6.0 || fs[0]["used_percent"] != 94.0 || fs[1]["free_percent"] != 50.0 {
		t.Errorf("filesystems = %v", p["filesystems"])
	}
	if pfWarnCount(p, `C:\`, "controller default", "Supervisor") != 1 || pfWarned(p, `D:\`) || len(pfOwnWarnings(p)) != 1 {
		t.Errorf("warnings = %v", p["warnings"])
	}
}

// On a controller the same filesystem warning does not call itself a Supervisor's.
func TestPlatformFilesystemWarningOnAControllerIsNotLabelledSupervisor(t *testing.T) {
	t.Parallel()
	r := pfQnxRig(t)
	pfFilesystems(r, [3]string{"ram", "1000", "50"})
	p := pfPlatform(t, r, pfArgs(nil))
	if pfWarnCount(p, "ram", "5.0% free") != 1 || pfWarned(p, "Supervisor") {
		t.Errorf("warnings = %v", p["warnings"])
	}
}

// A slot the station does not return is null with a note, never a guess: a flag whose contract
// gives no default, a filesystem entry with no free space, and watchdog and auto-save slots the
// service does not have.
func TestPlatformServiceSlotsNotReturnedAreNullWithANote(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	pfService(r, svcQnx, []svcSlot{{"numCpus", "baja:Integer", "1"}, {"lowHeap", "baja:Boolean", ""}, {"lowMemory", "baja:Boolean", "false"}}, pfRoomyMemory)
	pfFilesystems(r, [3]string{"flash", "1000", ""})
	p := pfPlatform(t, r, pfArgs(nil))
	heap := pfFlag(t, p, "lowHeap")
	if heap == nil || heap["value"] != nil || !strings.Contains(pfStr(heap["note"]), "no default") {
		t.Errorf("lowHeap = %v", heap)
	}
	if mem := pfFlag(t, p, "lowMemory"); mem == nil || mem["value"] != false {
		t.Errorf("lowMemory = %v", mem)
	}
	fs := objects(p["filesystems"])
	if len(fs) != 1 || fs[0]["total_kb"] != 1000.0 || fs[0]["free_kb"] != nil || fs[0]["free_percent"] != nil ||
		!strings.Contains(fs[0]["note"].(string), "freeSpace") {
		t.Errorf("filesystems = %v", p["filesystems"])
	}
	wd, as := pfMap(p["watchdog"]), pfMap(p["auto_save"])
	if wd["policy"] != nil || !strings.Contains(pfStr(wd["policy_note"]), "engineWatchdogPolicy") || wd["timeout_ms"] != nil ||
		as["enabled"] != nil || as["enabled_note"] == nil || as["backup_count"] != nil {
		t.Errorf("watchdog %v, auto_save %v", wd, as)
	}
	if pfWarned(p, "engineWatchdogPolicy") || pfWarned(p, "isStationAutoSaveEnabled") {
		t.Errorf("warnings = %v", p["warnings"])
	}
}

// A service with no filesystemAttributes slot gives filesystems null with a note.
func TestPlatformServiceWithNoFilesystemSlotHasNullFilesystems(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	pfService(r, svcWin32, svcBase, pfRoomyMemory)
	p := pfPlatform(t, r, pfArgs(nil))
	if v, present := p["filesystems"]; !present || v != nil || !strings.Contains(pfStr(p["filesystems_note"]), "filesystemAttributes") {
		t.Errorf("filesystems = %v, note %v", v, p["filesystems_note"])
	}
}
