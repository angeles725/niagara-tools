package blackbox

// The SystemService items of the platform section when the registry is unreadable, and the
// watchdog and auto-save warnings (#1189).

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

func pfRegistryDown(r *Rig) {
	r.Station.SetHook(func(frame map[string]any) (int, []byte) {
		for _, m := range objects(frame["m"]) {
			if m["c"] == "reg" {
				return 200, []byte(registryDown)
			}
		}
		return 0, nil
	})
}

// Registry unreadable: the flags the load carries are still read and warned about; the ones at
// their default cannot be told from absent, so they are not listed, and the note says so.
func TestPlatformServiceWithAnUnreadableRegistryListsOnlyWhatTheLoadCarries(t *testing.T) {
	t.Parallel()
	r := pfQnxRig(t)
	pfRegistryDown(r)
	p := pfPlatform(t, r, pfArgs(nil))
	faults := pfMap(p["faults"])
	flags := objects(faults["flags"])
	if len(flags) != 1 || flags[0]["name"] != "lowDiskSpace" || flags[0]["value"] != true || p["host_class"] != "controller" ||
		!strings.Contains(pfStr(p["faults_note"]), "type registry") || !pfWarned(p, "lowDiskSpace") {
		t.Errorf("faults = %v, note %v, host_class %v", p["faults"], p["faults_note"], p["host_class"])
	}
	if p["service_type"] != svcQnx {
		t.Errorf("service_type = %v", p["service_type"])
	}
}

// Registry unreadable and no flag in the load: nothing says what kind of host this is.
func TestPlatformServiceWithAnUnreadableRegistryAndNoFlagIsUnknown(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	pfService(r, svcWin32, svcBase, pfRoomyMemory)
	pfRegistryDown(r)
	p := pfPlatform(t, r, pfArgs(nil))
	if v, present := p["faults"]; !present || v != nil || !strings.Contains(pfStr(p["faults_note"]), "type registry") || p["host_class"] != nil {
		t.Errorf("faults = %v, note %v, host_class %v", v, p["faults_note"], p["host_class"])
	}
}

func TestPlatformWatchdogAndAutoSaveDefaultsDoNotWarn(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	pfService(r, svcQnx, append(append([]svcSlot{}, svcBase...), svcController...), pfRoomyMemory)
	p := pfPlatform(t, r, pfArgs(nil))
	wd, as := pfMap(p["watchdog"]), pfMap(p["auto_save"])
	if wd["policy"] != "terminate" || wd["timeout_ms"] != 180000.0 || as["enabled"] != true ||
		as["frequency_ms"] != 3600000.0 || as["backup_count"] != 3.0 {
		t.Errorf("watchdog %v, auto_save %v", wd, as)
	}
	if len(pfOwnWarnings(p)) != 0 {
		t.Errorf("warnings = %v", p["warnings"])
	}
}

func TestPlatformWatchdogLogOnlyAndAutoSaveOffWarn(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	pfService(r, svcWin32, svcBase, pfWith(pfRoomyMemory, map[string][2]string{
		"engineWatchdogPolicy": {"platform:EngineWatchdogPolicy", "logOnly"}, "isStationAutoSaveEnabled": {"baja:Boolean", "false"},
		"stationAutoSaveFrequency": {"baja:RelTime", "86400000"}}))
	p := pfPlatform(t, r, pfArgs(nil))
	wd, as := pfMap(p["watchdog"]), pfMap(p["auto_save"])
	if wd["policy"] != "logOnly" || as["enabled"] != false || as["frequency_ms"] != 86400000.0 {
		t.Errorf("watchdog %v, auto_save %v", wd, as)
	}
	if pfWarnCount(p, "engineWatchdogPolicy", "logOnly") != 1 || pfWarnCount(p, "isStationAutoSaveEnabled", "false") != 1 ||
		len(pfOwnWarnings(p)) != 2 {
		t.Errorf("warnings = %v", p["warnings"])
	}
}

// Only the children of filesystemAttributes that are filesystem entries are listed, judged by
// their own type or slots: an entry of the entry type with no size slot at all stays (its sizes
// are null), a child of another type with a totalSpace slot counts, and displayNames does not.
func TestPlatformFilesystemsKeepOnlyTheChildrenThatAreEntries(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	pfService(r, svcWin32, svcBase, pfRoomyMemory)
	pfFilesystems(r, [3]string{"C$3a$5c", "1000", "500"}, [3]string{"bare", "", ""})
	r.Station.Do(func(st *boxstation.Station) {
		vec := st.Root().Child("Services").Child("PlatformServices").Child("SystemService").Child("filesystemAttributes")
		vec.Children = append(vec.Children, &boxstation.Node{Name: "other", Type: "baja:Component", Children: []*boxstation.Node{
			{Name: "totalSpace", Type: "baja:Long", Value: "200"}}})
	})
	var names []string
	for _, f := range objects(pfPlatform(t, r, pfArgs(nil))["filesystems"]) {
		names = append(names, pfStr(f["name"]))
	}
	wantStrings(t, "filesystems", names, []string{`C:\`, "bare", "other"})
}

// A vector with no filesystem entry gives null with a note, not an entry for each child.
func TestPlatformFilesystemsAreNullWhenNoChildIsAnEntry(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	pfService(r, svcWin32, svcBase, pfRoomyMemory)
	pfFilesystems(r)
	r.Station.Do(func(st *boxstation.Station) {
		vec := st.Root().Child("Services").Child("PlatformServices").Child("SystemService").Child("filesystemAttributes")
		vec.Children = append(vec.Children, &boxstation.Node{Name: "extra", Type: "baja:Component",
			Children: []*boxstation.Node{{Name: "label", Type: "baja:String", Value: "x"}}})
	})
	p := pfPlatform(t, r, pfArgs(nil))
	if v, present := p["filesystems"]; !present || v != nil || !strings.Contains(pfStr(p["filesystems_note"]), "no filesystem entry") {
		t.Errorf("filesystems = %v, note %v", v, p["filesystems_note"])
	}
}
