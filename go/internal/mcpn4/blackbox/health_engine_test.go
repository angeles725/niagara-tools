package blackbox

// n4_station_health engine=true: the engine manager's scan, interscan and queue figures and the
// top engine hogs (#1194). Two read-only spy GETs, sent only when the option is on; the reset
// links of the pages are never followed. The pages are fixtures built from the 4.14.0.162 source,
// not captures (see health_engine_helpers_test.go).

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

func TestStationHealthEngineReportsScanInterscanAndQueues(t *testing.T) {
	t.Parallel()
	r, _ := engRig(t)
	e := engSection(t, r, Args{})
	want := map[string]any{
		"at_steady_state": true, "suspended": false, "scan_count": 123456.0, "average_ms": 0.0525, "last10_average_ms": 0.1,
		"peak":           map[string]any{"ms": 42.0, "at": "15-Nov-26 3:04:05.678 PM CST"},
		"peak_interscan": map[string]any{"ms": 95.0, "at": "15-Nov-26 3:10:00.000 PM CST"},
		"queues": map[string]any{
			"actions":       map[string]any{"size": 0.0, "peak": 8.0},
			"short_timers":  map[string]any{"size": 0.0, "peak": 0.0},
			"medium_timers": map[string]any{"size": 3.0, "peak": 3.0},
			"long_timers":   map[string]any{"size": 26.0, "peak": 27.0}},
	}
	if got := e["scan"]; !reflect.DeepEqual(got, scanWithout(want, "queues")) {
		t.Errorf("scan = %v\nwant %v", got, scanWithout(want, "queues"))
	}
	if !reflect.DeepEqual(e["queues"], want["queues"]) {
		t.Errorf("queues = %v", e["queues"])
	}
	if e["source"] != "spy:/sysManagers/engineManager" {
		t.Errorf("source = %v", e["source"])
	}
}

func scanWithout(m map[string]any, key string) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		if k != key {
			out[k] = v
		}
	}
	return out
}

func TestStationHealthEngineReadsTwoPagesAndNeverTheResetLinks(t *testing.T) {
	t.Parallel()
	r, sv := engRig(t)
	engSection(t, r, Args{})
	got := engRequests(sv)
	if len(got) != 2 || !strings.Contains(got[0], "sysManagers/engineManager") || !strings.Contains(got[1], "sysManagers/engineManager/hogs") {
		t.Fatalf("spy requests = %q", got)
	}
	for _, req := range shxSpyRequests(sv) {
		if strings.Contains(strings.ToLower(req), "reset") {
			t.Errorf("a reset link was requested: %s", req)
		}
	}
}

func TestStationHealthEngineSendsNothingWithoutTheOption(t *testing.T) {
	t.Parallel()
	r, sv := engRig(t)
	out := r.Srv.OK("n4_station_health", Args{})
	if _, present := out["engine"]; present || len(engRequests(sv)) != 0 {
		t.Errorf("engine = %v, requests = %q", out["engine"], engRequests(sv))
	}
}

func TestStationHealthEngineHogsAreTheTopRowsWithTheirUnits(t *testing.T) {
	t.Parallel()
	r, _ := engRig(t)
	hogs := shxSection(t, engSection(t, r, Args{"top": 2}), "hogs")
	want := []any{
		map[string]any{"rank": 0.0, "component": "slot:/Logic/Loop1", "type": "kitControl:LoopPoint",
			"total_time_ms": 5400.0, "total_count": 9000.0, "average_us": 600.0},
		map[string]any{"rank": 1.0, "component": "slot:/Drivers/Net1/Dev1", "type": "bacnet:BacnetDevice",
			"total_time_ms": 2500.0, "total_count": 50000.0, "average_us": 50.0}}
	if !reflect.DeepEqual(hogs["items"], want) || hogs["truncated"] != true || hogs["listed"] != 3.0 || hogs["top"] != 2.0 {
		t.Errorf("hogs = %v", hogs)
	}
	if note, _ := hogs["note"].(string); !strings.Contains(note, "cumulative") || !strings.Contains(note, "reset or station start") {
		t.Errorf("note = %q", note)
	}
}

func TestStationHealthEngineHogsDefaultToTenRows(t *testing.T) {
	t.Parallel()
	r, sv := engRig(t)
	var rows [][6]string
	for i := 0; i < 15; i++ {
		rows = append(rows, [6]string{string(rune('0' + i%10)), "slot:/C", "t:T", "10", "1", "10"})
	}
	shxServeSpy(sv, engHogsPath, boxstation.SpyPage{Body: engHogsPage(rows...)})
	hogs := shxSection(t, engSection(t, r, Args{}), "hogs")
	if n := len(hogs["items"].([]any)); n != 10 || hogs["top"] != 10.0 || hogs["listed"] != 15.0 || hogs["truncated"] != true {
		t.Errorf("items %d, hogs %v", n, hogs)
	}
}

func TestStationHealthEngineRowMissingFromThePageIsNullWithANote(t *testing.T) {
	t.Parallel()
	r, sv := engRig(t)
	shxServeSpy(sv, engSummaryPath, boxstation.SpyPage{Body: engSummary("averageTimeLast10Scan", "engine.scan.peakInterscan[0]",
		"engine.scan.peakInterscan[1]", "Queue")})
	e := engSection(t, r, Args{})
	scan := shxSection(t, e, "scan")
	if v, present := scan["last10_average_ms"]; !present || v != nil || !strings.Contains(scan["last10_average_ms_note"].(string), "averageTimeLast10Scan") {
		t.Errorf("last10 = %v, note %v", v, scan["last10_average_ms_note"])
	}
	if v, present := scan["peak_interscan"]; !present || v != nil || !strings.Contains(scan["peak_interscan_note"].(string), "engine.scan.peakInterscan[0]") {
		t.Errorf("peak_interscan = %v, note %v", v, scan["peak_interscan_note"])
	}
	if scan["average_ms"] != 0.0525 || scan["peak"] == nil {
		t.Errorf("the rows present were lost: %v", scan)
	}
	queues := shxSection(t, e, "queues")
	if v, present := queues["short_timers"]; !present || v != nil || queues["short_timers_note"] == nil || queues["actions"] == nil {
		t.Errorf("queues = %v", queues)
	}
}

// A peak of -1 ms is the station's placeholder for no peak recorded yet; a NaN average is a
// station with no scan yet. Neither is a measurement.
func TestStationHealthEngineReadsNoPeakAndNaNAsNull(t *testing.T) {
	t.Parallel()
	r, sv := engRig(t)
	page := strings.NewReplacer("42ms [42ms] @ 15-Nov-26 3:04:05.678 PM CST", "-1ms [-1ms] @ null", "0.0525ms", "NaNms").Replace(string(engSummary()))
	shxServeSpy(sv, engSummaryPath, boxstation.SpyPage{Body: []byte(page)})
	scan := shxSection(t, engSection(t, r, Args{}), "scan")
	if scan["peak"] != nil || !strings.Contains(scan["peak_note"].(string), "no peak") || scan["average_ms"] != nil ||
		!strings.Contains(scan["average_ms_note"].(string), "NaNms") {
		t.Errorf("scan = %v", scan)
	}
}

func TestStationHealthEngineIsNullWithANoteWhenTheUserMayNotReadSpyPages(t *testing.T) {
	t.Parallel()
	r, sv := engRig(t)
	shxServeSpy(sv, engSummaryPath, boxstation.SpyPage{Status: 403})
	out := r.Srv.OK("n4_station_health", Args{"engine": true})
	note, _ := out["engine_note"].(string)
	if v, present := out["engine"]; !present || v != nil || !strings.Contains(note, "403") || !strings.Contains(note, "super user") {
		t.Errorf("engine = %v, note %q", v, note)
	}
	if got := engRequests(sv); len(got) != 1 {
		t.Errorf("a refused page was followed by %q", got)
	}
	if out["system"] == nil || out["points"] == nil {
		t.Errorf("the other sections were lost")
	}
}

func TestStationHealthEngineHogsPageFailureLeavesTheScanFigures(t *testing.T) {
	t.Parallel()
	r, sv := engRig(t)
	shxServeSpy(sv, engHogsPath, boxstation.SpyPage{Status: 403})
	e := engSection(t, r, Args{})
	if v, present := e["hogs"]; !present || v != nil || !strings.Contains(e["hogs_note"].(string), "403") || e["scan"] == nil {
		t.Errorf("hogs = %v, note %v, scan %v", v, e["hogs_note"], e["scan"])
	}
	shxServeSpy(sv, engHogsPath, boxstation.SpyPage{Body: []byte("<html><body>Not station VM</body></html>")})
	e = engSection(t, r, Args{})
	if e["hogs"] != nil || !strings.Contains(e["hogs_note"].(string), "Engine Hogs table") {
		t.Errorf("hogs = %v, note %v", e["hogs"], e["hogs_note"])
	}
}

func TestStationHealthEngineRaisesNoWarningAndSaysSo(t *testing.T) {
	t.Parallel()
	r, sv := engRig(t)
	page := strings.Replace(string(engSummary()), "0.0525ms", "900.5ms", 1)
	shxServeSpy(sv, engSummaryPath, boxstation.SpyPage{Body: []byte(page)})
	e := engSection(t, r, Args{})
	if _, present := e["warnings"]; present {
		t.Errorf("engine warns: %v", e["warnings"])
	}
	if note, _ := e["note"].(string); !strings.Contains(note, "no source gives a threshold") {
		t.Errorf("note = %q", note)
	}
}

func TestStationHealthEngineRefusesBeforeAnyRequest(t *testing.T) {
	t.Parallel()
	r, sv := engRig(t)
	if text := r.Srv.Err("n4_station_health", Args{"top": 5}); !strings.Contains(text, "top needs engine=true") {
		t.Errorf("error = %q", text)
	}
	// the schema (1 to 100) refuses the others as invalid params
	for _, top := range []int{0, 101} {
		if code := r.Srv.CallError("n4_station_health", Args{"engine": true, "top": top}); code != -32602 {
			t.Errorf("top %d: code = %d", top, code)
		}
	}
	if len(ordRequests(sv)) != 0 || len(shxSpyRequests(sv)) != 0 {
		t.Errorf("a refused call sent requests: ord %q spy %q", ordRequests(sv), shxSpyRequests(sv))
	}
}
