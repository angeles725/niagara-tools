package blackbox

// n4_station_health platform=true: the thread counts and non-heap pools of the JMX Info page the
// tool already reads for the heap maximum, and the three warnings the vendor guidance gives
// (#1190): heap at 75 %, free system memory under 7 MB on a controller, CPU at 75 % on average.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

func TestPlatformThreadsAndNonHeapPoolsFromTheJmxPageAlreadyRead(t *testing.T) {
	t.Parallel()
	r, sv := pfRig(t, licRecorded(t))
	shxServeSpy(sv, pfJmxPath, boxstation.SpyPage{Body: pfJmxFull(pfThreadTable("80", "90", "1234"), "2097152")})
	p := pfPlatform(t, r, pfArgs(nil))
	if want := map[string]any{"current": 80.0, "peak": 90.0, "total_started": 1234.0}; !reflect.DeepEqual(p["threads"], want) {
		t.Errorf("threads = %v", p["threads"])
	}
	want := []any{
		map[string]any{"name": "Metaspace", "used": 90210.0, "committed": 95000.0, "max": nil},
		map[string]any{"name": "CodeHeap 'non-nmethods'", "used": 1300.0, "committed": 2496.0, "max": 5836.0}}
	if !reflect.DeepEqual(p["pools"], want) || p["pools_unit"] != "KB" || !strings.Contains(pfStr(p["pools_note"]), "undefined") {
		t.Errorf("pools = %v (unit %v, note %v)", p["pools"], p["pools_unit"], p["pools_note"])
	}
	if n := pfJmxRequests(sv); n != 1 { // heap, threads and pools share the one read
		t.Errorf("JMX Info read %d times, want 1", n)
	}
}

// Threads and pools are null with a note when their section is not on the page, never guessed.
func TestPlatformThreadsAndPoolsAreNullWithANoteWhenNotOnThePage(t *testing.T) {
	t.Parallel()
	r, sv := pfRig(t, licRecorded(t))
	shxServeSpy(sv, pfJmxPath, boxstation.SpyPage{Body: []byte("<html><body>" + pfPoolTable("G1 Old Gen", "7", "8", "2097152") + "</body></html>")})
	p := pfPlatform(t, r, pfArgs(nil))
	if v, present := p["threads"]; !present || v != nil || !strings.Contains(pfStr(p["threads_note"]), "JMX Thread Info") {
		t.Errorf("threads = %v, note %v", v, p["threads_note"])
	}
	if v, present := p["pools"]; !present || v != nil || !strings.Contains(pfStr(p["pools_note"]), "no non-heap pool") {
		t.Errorf("pools = %v, note %v", v, p["pools_note"])
	}
	if pfMap(p["heap"])["max_kb"] != 2097152.0 {
		t.Errorf("heap = %v", p["heap"])
	}
	shxServeSpy(sv, pfJmxPath, boxstation.SpyPage{Status: 403})
	p = pfPlatform(t, r, pfArgs(nil))
	if p["threads"] != nil || p["pools"] != nil || !strings.Contains(pfStr(p["threads_note"]), "403") || !strings.Contains(pfStr(p["pools_note"]), "403") {
		t.Errorf("threads %v (%v), pools %v (%v)", p["threads"], p["threads_note"], p["pools"], p["pools_note"])
	}
}

// No source gives a threshold for threads or pool sizes: a huge count raises no warning.
func TestPlatformRaisesNoWarningForThreadCountsOrPoolSizes(t *testing.T) {
	t.Parallel()
	r, sv := pfRig(t, licRecorded(t))
	shxServeSpy(sv, pfJmxPath, boxstation.SpyPage{Body: pfJmxFull(pfThreadTable("9000", "9500", "99999"), "2097152")})
	p := pfPlatform(t, r, pfArgs(nil))
	if got := pfOwnWarnings(p); len(got) != 0 {
		t.Errorf("warnings = %v", got)
	}
}

func pfHeapAt(t *testing.T, oldMax string) map[string]any {
	r, sv := pfRig(t, licRecorded(t))
	shxServeSpy(sv, pfJmxPath, boxstation.SpyPage{Body: pfJmxFull(pfThreadTable("80", "90", "1234"), oldMax)})
	return pfPlatform(t, r, pfArgs(nil))
}

// sysinfo.html: 389019 KB used. A maximum of 486000 KB is 80.0 %, 409000 KB is 95.1 %.
func TestPlatformHeapAt80PercentGivesTheAdvisoryAndNotThe90PercentWarning(t *testing.T) {
	t.Parallel()
	p := pfHeapAt(t, "486000")
	if pfWarnCount(p, "heap", "80.0%", "advisory", "75%", "embedded platform") != 1 || pfWarnCount(p, "heap 80.0% used (") != 0 || len(pfOwnWarnings(p)) != 1 {
		t.Errorf("warnings = %v", p["warnings"])
	}
}

func TestPlatformHeapAt95PercentGivesBothWarnings(t *testing.T) {
	t.Parallel()
	p := pfHeapAt(t, "409000")
	if pfWarnCount(p, "heap", "95.1%", "advisory", "75%") != 1 || pfWarnCount(p, "heap 95.1% used (389019 of 409000 KB)") != 1 || len(pfOwnWarnings(p)) != 2 {
		t.Errorf("warnings = %v", p["warnings"])
	}
}

func TestPlatformHeapBelow75PercentGivesNoAdvisory(t *testing.T) {
	t.Parallel()
	p := pfHeapAt(t, "2097152")
	if len(pfOwnWarnings(p)) != 0 {
		t.Errorf("warnings = %v", p["warnings"])
	}
}

func pfLowFreeMemory(r *Rig, typ string, contract []svcSlot) {
	pfService(r, typ, contract, map[string][2]string{"totalPhysicalMemory": {"baja:Integer", "262144"}, "freePhysicalMemory": {"baja:Integer", "5120"}})
}

// 5 MB free: a warning on a controller, none on a Supervisor, none at 7 MB or more.
func TestPlatformFreeMemoryUnder7MBWarnsOnAControllerOnly(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	pfLowFreeMemory(r, svcQnx, append(append([]svcSlot{}, svcBase...), svcController...))
	p := pfPlatform(t, r, pfArgs(nil))
	if pfWarnCount(p, "free system memory", "5120 KB", "7 MB", "controller", "embedded platform") != 1 || len(pfOwnWarnings(p)) != 1 {
		t.Errorf("warnings = %v", p["warnings"])
	}
	r, _ = pfRig(t, licRecorded(t))
	pfLowFreeMemory(r, svcWin32, svcBase)
	if p = pfPlatform(t, r, pfArgs(nil)); len(pfOwnWarnings(p)) != 0 {
		t.Errorf("supervisor warnings = %v", p["warnings"])
	}
	r, _ = pfRig(t, licRecorded(t))
	pfService(r, svcQnx, append(append([]svcSlot{}, svcBase...), svcController...), map[string][2]string{
		"totalPhysicalMemory": {"baja:Integer", "262144"}, "freePhysicalMemory": {"baja:Integer", "7168"}})
	if p = pfPlatform(t, r, pfArgs(nil)); len(pfOwnWarnings(p)) != 0 {
		t.Errorf("7 MB warnings = %v", p["warnings"])
	}
}

// A host that cannot be told from a controller (no contract read) gets no memory warning.
func TestPlatformFreeMemoryWarningNeedsAKnownController(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t)) // the rig's SystemService: 5000 KB free, no contract
	p := pfPlatform(t, r, pfArgs(nil))
	if pfWarned(p, "free system memory") {
		t.Errorf("warnings = %v", p["warnings"])
	}
}
