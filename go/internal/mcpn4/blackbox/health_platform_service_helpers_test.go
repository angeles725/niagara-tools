package blackbox

import (
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// Fixtures of the SystemService of three hosts (#1189): the type each platform class gives it,
// the slots its contract declares (with their defaults, which a load leaves out) and the slots
// the load carries. Slot names are those of the platform classes (BSystemPlatformService and its
// Qnx, Npsdk and Win32 subclasses, 4.14.0.162).
const (
	svcQnx   = "platform:SystemPlatformServiceQnx"
	svcNpsdk = "platform:SystemPlatformServiceNpsdk"
	svcWin32 = "platform:SystemPlatformServiceWin32"
)

// svcSlot is a declared slot: its type and its default text.
type svcSlot struct{ name, typ, def string }

var svcBase = []svcSlot{
	{"numCpus", "baja:Integer", "1"}, {"filesystemAttributes", "baja:Vector", ""},
	{"engineWatchdogPolicy", "platform:EngineWatchdogPolicy", "terminate"}, {"engineWatchdogTimeout", "baja:RelTime", "180000"},
	{"isStationAutoSaveEnabled", "baja:Boolean", "true"}, {"stationAutoSaveFrequency", "baja:RelTime", "3600000"},
	{"stationSaveBackupCount", "baja:Integer", "3"}, {"isSystemTimeReadonly", "baja:Boolean", "false"}}

// svcController are the slots a controller class adds: the fault flags and their thresholds.
var svcController = []svcSlot{
	{"lowHeap", "baja:Boolean", "false"}, {"freeHeap", "baja:Integer", "0"}, {"maxHeap", "baja:Integer", "0"},
	{"minFreeHeap", "baja:Integer", "16"}, {"lowMemory", "baja:Boolean", "false"}, {"minFreePhysicalMemory", "baja:Integer", "1024"},
	{"lowDiskSpace", "baja:Boolean", "false"}, {"minFreeDiskPercentage", "baja:Integer", "10"},
	{"tooManyOpenFiles", "baja:Boolean", "false"}, {"openFileDescriptors", "baja:Integer", "0"},
	{"maxOpenFileDescriptors", "baja:Integer", "1000"}, {"minFreeFileDescriptors", "baja:Integer", "50"},
	{"lowAvailableFiles", "baja:Boolean", "false"}, {"minAvailableFiles", "baja:Integer", "50"},
	{"lowMetaSpace", "baja:Boolean", "false"}, {"minFreeMetaSpacePercentage", "baja:Integer", "5"}}

var svcRamDisk = []svcSlot{{"lowRamDiskSpace", "baja:Boolean", "false"}}

// pfService makes the SystemService of the health rig a service of the given type, declaring
// the slots of the contract (their defaults in the registry) and loading the slots given
// (name: type, value). The memory slots are left as the rig has them unless slots sets them.
func pfService(r *Rig, typ string, contract []svcSlot, slots map[string][2]string) {
	props := []any{}
	for _, s := range contract {
		var def map[string]any // a component default or a slot with no typed default: none is sent
		if s.def != "" {
			def = map[string]any{"nm": "p", "t": s.typ, "v": s.def}
		}
		props = append(props, dfxProp(s.name, def))
	}
	r.Station.SetRegistry(map[string]any{typ: map[string]any{"p": "baja:Component", "c": props}, "baja:Component": map[string]any{}})
	r.Station.Do(func(st *boxstation.Station) {
		svc := st.Root().Child("Services").Child("PlatformServices").Child("SystemService")
		svc.Type = typ
		for name, tv := range slots {
			if old := svc.Child(name); old != nil {
				old.Type, old.Value, old.Flags = tv[0], tv[1], boolFlags(tv)
				continue
			}
			// a Boolean false is left out of a fake load as a default; flags make it a value the station sent
			svc.Children = append(svc.Children, &boxstation.Node{Name: name, Type: tv[0], Value: tv[1], Flags: boolFlags(tv)})
		}
	})
}

// pfFilesystems gives the service a filesystemAttributes vector of entries {name, total KB, free KB}
// (an empty size is a slot the load leaves out), and a displayNames sibling that is not a filesystem.
func pfFilesystems(r *Rig, entries ...[3]string) {
	r.Station.Do(func(st *boxstation.Station) {
		svc := st.Root().Child("Services").Child("PlatformServices").Child("SystemService")
		vec := &boxstation.Node{Name: "filesystemAttributes", Type: "baja:Vector"}
		for _, e := range entries {
			entry := &boxstation.Node{Name: e[0], Type: "platform:FilesystemAttributes"}
			for i, slot := range []string{"totalSpace", "freeSpace"} {
				if e[i+1] != "" { // a slot at its default (-1) is left out of a load
					entry.Children = append(entry.Children, &boxstation.Node{Name: slot, Type: "baja:Long", Value: e[i+1]})
				}
			}
			vec.Children = append(vec.Children, entry)
		}
		// the vector also holds displayNames, which is no filesystem: a component of its own type
		// with no totalSpace or freeSpace, one text child per filesystem
		names := &boxstation.Node{Name: "displayNames", Type: "baja:Component"}
		for _, e := range entries {
			names.Children = append(names.Children, &boxstation.Node{Name: e[0], Type: "baja:String", Value: "disk " + e[0]})
		}
		vec.Children = append(vec.Children, names)
		svc.Children = append(svc.Children, vec)
	})
}

// pfRoomyMemory is a service with 4 GB of RAM, 2 GB of it free: no memory warning of either kind.
var pfRoomyMemory = map[string][2]string{"totalPhysicalMemory": {"baja:Integer", "4194304"}, "freePhysicalMemory": {"baja:Integer", "2097152"}}

func pfWith(base map[string][2]string, more map[string][2]string) map[string][2]string {
	out := map[string][2]string{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range more {
		out[k] = v
	}
	return out
}

// pfArgs is the arguments of a platform call (pfPlatform leaves the CPU sampling off).
func pfArgs(more Args) Args {
	args := Args{"platform": true}
	for k, v := range more {
		args[k] = v
	}
	return args
}

// pfCountSystemLoads counts, from now on, the slot loads of the SystemService the station answers.
func pfCountSystemLoads(st *boxstation.Station) *int32 {
	var n int32
	st.SetHook(func(frame map[string]any) (int, []byte) {
		raw, _ := json.Marshal(frame)
		if strings.Contains(string(raw), `"loadSlots"`) && strings.Contains(string(raw), "PlatformServices/SystemService") {
			atomic.AddInt32(&n, 1)
		}
		return 0, nil
	})
	return &n
}

// pfFlag is the entry of the platform faults list named name.
func pfFlag(t *testing.T, platform map[string]any, name string) map[string]any {
	t.Helper()
	faults, _ := platform["faults"].(map[string]any)
	for _, f := range objects(faults["flags"]) {
		if f["name"] == name {
			return f
		}
	}
	return nil
}

// pfWarnCount is how many warnings hold every needle.
func pfWarnCount(platform map[string]any, needles ...string) int {
	n := 0
	for _, w := range pfList(platform["warnings"]) {
		s, _ := w.(string)
		all := true
		for _, needle := range needles {
			all = all && strings.Contains(s, needle)
		}
		if all {
			n++
		}
	}
	return n
}

func pfMap(v any) map[string]any { m, _ := v.(map[string]any); return m }
func pfList(v any) []any         { l, _ := v.([]any); return l }
func pfStr(v any) string         { s, _ := v.(string); return s }

// pfOwnWarnings are the warnings that are not about a certificate or the licence, which the rig's
// pages always raise.
func pfOwnWarnings(platform map[string]any) []string {
	var out []string
	for _, w := range pfList(platform["warnings"]) {
		s, _ := w.(string)
		if !strings.HasPrefix(s, "certificate ") && !strings.HasPrefix(s, "licence") && !strings.Contains(s, "trust-store") {
			out = append(out, s)
		}
	}
	return out
}

func boolFlags(tv [2]string) string {
	if tv[0] == "baja:Boolean" && tv[1] == "false" {
		return "s"
	}
	return ""
}
