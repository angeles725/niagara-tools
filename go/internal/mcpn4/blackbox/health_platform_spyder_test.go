package blackbox

// n4_station_health platform=true: the Spyder heap guard head-room (#1317). Services/SpyderConfiguration
// holds freeHeapToMaintain; a load, a learn and the engineering-mode command are refused when the
// truncated free share of the committed heap is not above it. The tool reads the slot and the heap it
// already reads; it never invokes the check (which forces a collection).

import (
	"fmt"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const spyderEstimateNote = "estimate: the station checks after a forced collection, this read does not"

// pfSysInfo is a sysInfo page of totalKB committed heap with freeKB free.
func pfSysInfo(totalKB, freeKB int) []byte {
	return []byte(fmt.Sprintf("<html><body><table><tr><th colspan='2'>Performance</th></tr>"+
		"<tr><td>totalMemory</td><td>%dkb</td></tr><tr><td>freeMemory</td><td>%dkb</td></tr></table></body></html>", totalKB, freeKB))
}

// pfSpyder gives the station a Services/SpyderConfiguration whose freeHeapToMaintain holds limit ("" leaves the slot out).
func pfSpyder(st *boxstation.Station, limit string) {
	st.Do(func(st *boxstation.Station) {
		svc := st.Component(st.Root().Child("Services"), "SpyderConfiguration", "honeywellXL10NextGen:SpyderConfigurationService", "")
		if limit != "" {
			svc.Children = append(svc.Children, &boxstation.Node{Name: "freeHeapToMaintain", Type: "baja:Integer", Value: limit})
		}
	})
}

// pfGuard is the spyder_heap_guard item of a platform read with a committed heap of totalKB of which freeKB is free; limit "-" adds no service.
func pfGuard(t *testing.T, limit string, totalKB, freeKB int) (map[string]any, map[string]any) {
	t.Helper()
	r, sv := pfRig(t, licRecorded(t))
	shxServeSpy(sv, "sysInfo", boxstation.SpyPage{Body: pfSysInfo(totalKB, freeKB)})
	if limit != "-" {
		pfSpyder(r.Station, limit)
	}
	p := pfPlatform(t, r, Args{"platform": true})
	for _, req := range shxSpyRequests(sv) {
		if strings.Contains(req, "util/gc") || strings.Contains(req, "util%2Fgc") {
			t.Errorf("a spy request names util/gc: %s", req)
		}
	}
	guard, _ := p["spyder_heap_guard"].(map[string]any)
	return p, guard
}

func TestStationHealthPlatformSaysAFreeShareJustAboveTheLimitWouldBeRefused(t *testing.T) {
	t.Parallel()
	// 61000 of 200000 KB free is 30.5 %: truncated to 30, not above the limit 30, so the check refuses.
	p, guard := pfGuard(t, "30", 200000, 61000)
	if guard["free_to_maintain_pct"] != 30.0 || guard["free_pct_now"] != 30.5 || guard["would_refuse_estimate"] != true ||
		guard["note"] != spyderEstimateNote {
		t.Fatalf("spyder_heap_guard = %v", guard)
	}
	if !pfWarned(p, "Spyder", "30", "refuse") {
		t.Errorf("warnings = %v", p["warnings"])
	}
}

func TestStationHealthPlatformSaysAFreeShareAboveTheLimitWouldNotBeRefused(t *testing.T) {
	t.Parallel()
	p, guard := pfGuard(t, "30", 200000, 62000) // 31.0 %
	if guard["free_pct_now"] != 31.0 || guard["would_refuse_estimate"] != false || guard["note"] != spyderEstimateNote {
		t.Fatalf("spyder_heap_guard = %v", guard)
	}
	if pfWarned(p, "Spyder") {
		t.Errorf("warnings = %v", p["warnings"])
	}
}

func TestStationHealthPlatformGivesNullWithANoteWhenThereIsNoSpyderConfiguration(t *testing.T) {
	t.Parallel()
	p, _ := pfGuard(t, "-", 200000, 61000)
	if v, present := p["spyder_heap_guard"]; !present || v != nil {
		t.Fatalf("spyder_heap_guard = %v (present %v)", v, present)
	}
	if note, _ := p["spyder_heap_guard_note"].(string); !strings.Contains(note, "first Spyder action creates it") {
		t.Errorf("note = %q", note)
	}
}

func TestStationHealthPlatformReturnsALimitOutsideZeroToHundredAsReadWithAWarning(t *testing.T) {
	t.Parallel()
	for _, limit := range []string{"150", "-5"} {
		p, guard := pfGuard(t, limit, 200000, 61000)
		if guard["free_to_maintain_pct"] == nil || fmt.Sprint(guard["free_to_maintain_pct"]) != limit {
			t.Errorf("limit %s: spyder_heap_guard = %v", limit, guard)
		}
		if !pfWarned(p, "freeHeapToMaintain", limit, "0 to 100") {
			t.Errorf("limit %s: warnings = %v", limit, p["warnings"])
		}
	}
}

func TestStationHealthPlatformLeavesTheEstimateNullWhenTheHeapOrTheLimitIsUnread(t *testing.T) {
	t.Parallel()
	_, guard := pfGuard(t, "", 200000, 61000) // the slot is not in the load
	if guard["free_to_maintain_pct"] != nil || guard["would_refuse_estimate"] != nil || guard["free_pct_now"] != 30.5 ||
		guard["limit_note"] == nil {
		t.Errorf("no slot: spyder_heap_guard = %v", guard)
	}
	r, sv := pfRig(t, licRecorded(t))
	shxServeSpy(sv, "sysInfo", boxstation.SpyPage{Body: []byte("<html><body>nothing</body></html>")})
	pfSpyder(r.Station, "30")
	guard, _ = pfPlatform(t, r, Args{"platform": true})["spyder_heap_guard"].(map[string]any)
	if guard["free_to_maintain_pct"] != 30.0 || guard["free_pct_now"] != nil || guard["would_refuse_estimate"] != nil || guard["heap_note"] == nil {
		t.Errorf("no heap: spyder_heap_guard = %v", guard)
	}
}
