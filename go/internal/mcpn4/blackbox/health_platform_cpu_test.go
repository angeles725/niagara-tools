package blackbox

// The CPU warning of n4_station_health platform=true (#1190): the CPU usage slot is a
// one-second reading, so the warning needs the average of several, never one.

import (
	"reflect"
	"strings"
	"testing"
)

func pfCPUCall(t *testing.T, series []string, args Args) (map[string]any, int32) {
	t.Helper()
	r, _ := pfRig(t, licRecorded(t))
	loads := pfSeriesCPU(r.Station, series...)
	p := shxSection(t, r.Srv.OK("n4_station_health", args), "platform") // no pfPlatform: it turns the sampling off
	return p, *loads
}

// One reading at 100 % is normal (the guide: spikes to 100 percent settle back): no warning.
func TestPlatformASingleCPUReadingNeverWarns(t *testing.T) {
	t.Parallel()
	p, loads := pfCPUCall(t, []string{"100"}, Args{"platform": true, "cpu_samples": 1})
	s := pfMap(p["cpu_sampling"])
	if !reflect.DeepEqual(s["samples"], []any{100.0}) || s["average"] != nil || !strings.Contains(pfStr(s["note"]), "one reading") || loads != 1 {
		t.Errorf("cpu_sampling = %v, loads %d", s, loads)
	}
	if pfWarned(p, "CPU") {
		t.Errorf("warnings = %v", p["warnings"])
	}
}

// An average of 80 % over three readings, one second apart, warns and quotes the guide.
func TestPlatformCPUAverageOf80PercentWarns(t *testing.T) {
	t.Parallel()
	p, loads := pfCPUCall(t, []string{"90", "80", "70"}, Args{"platform": true, "cpu_samples": 3, "cpu_interval_s": 1})
	s := pfMap(p["cpu_sampling"])
	if !reflect.DeepEqual(s["samples"], []any{90.0, 80.0, 70.0}) || s["average"] != 80.0 || s["interval_s"] != 1.0 ||
		s["threshold"] != 75.0 || loads != 3 {
		t.Errorf("cpu_sampling = %v, loads %d", s, loads)
	}
	if pfWarnCount(p, "CPU", "80.0%", "3 readings", "75%", "embedded platform") != 1 || len(pfOwnWarnings(p)) != 1 {
		t.Errorf("warnings = %v", p["warnings"])
	}
}

// A spike among calm readings is not a warning; the default is 3 readings 2 s apart.
func TestPlatformCPUSpikeAmongCalmReadingsDoesNotWarnAndDefaultsAreBounded(t *testing.T) {
	t.Parallel()
	p, loads := pfCPUCall(t, []string{"100", "10", "10"}, Args{"platform": true})
	s := pfMap(p["cpu_sampling"])
	if s["average"] != 40.0 || s["requested"] != 3.0 || s["interval_s"] != 2.0 || loads != 3 || pfWarned(p, "CPU") {
		t.Errorf("cpu_sampling = %v, loads %d, warnings %v", s, loads, p["warnings"])
	}
}

// 75 % exactly is "75 % or more".
func TestPlatformCPUAverageAt75PercentWarns(t *testing.T) {
	t.Parallel()
	p, _ := pfCPUCall(t, []string{"75", "75"}, Args{"platform": true, "cpu_samples": 2, "cpu_interval_s": 1})
	if pfWarnCount(p, "CPU", "75.0%", "2 readings") != 1 {
		t.Errorf("warnings = %v", p["warnings"])
	}
}

// A reading the station did not measure (-1) is left out; with fewer than two there is no average.
func TestPlatformUnmeasuredCPUReadingsAreLeftOut(t *testing.T) {
	t.Parallel()
	p, _ := pfCPUCall(t, []string{"95", "-1", "-1"}, Args{"platform": true, "cpu_samples": 3, "cpu_interval_s": 1})
	s := pfMap(p["cpu_sampling"])
	if !reflect.DeepEqual(s["samples"], []any{95.0, nil, nil}) || s["average"] != nil || !strings.Contains(pfStr(s["note"]), "-1") || pfWarned(p, "CPU") {
		t.Errorf("cpu_sampling = %v, warnings %v", s, p["warnings"])
	}
}

// cpu_samples 0 turns the sampling off: one load, no item, no warning (the reading is 85).
func TestPlatformCPUSamplingCanBeTurnedOff(t *testing.T) {
	t.Parallel()
	p, loads := pfCPUCall(t, []string{"85"}, Args{"platform": true, "cpu_samples": 0})
	if v, present := p["cpu_sampling"]; !present || v != nil || !strings.Contains(pfStr(p["cpu_sampling_note"]), "cpu_samples 0") || loads != 1 || pfWarned(p, "CPU") {
		t.Errorf("cpu_sampling = %v, note %v, loads %d", v, p["cpu_sampling_note"], loads)
	}
}

// The span from the first reading to the last is bounded: refused before any read.
func TestPlatformCPUSamplingSpanIsBounded(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	msg := r.Srv.Err("n4_station_health", Args{"platform": true, "cpu_samples": 10, "cpu_interval_s": 10})
	if !strings.Contains(msg, "cpu_samples") || !strings.Contains(msg, "30") {
		t.Errorf("error = %q", msg)
	}
}

// Without platform the CPU sampling arguments are not looked at: the reply is the one the tool
// gave before them, and an over-long span is no error.
func TestStationHealthWithoutPlatformIgnoresTheCPUSamplingArguments(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	out := r.Srv.OK("n4_station_health", Args{"cpu_samples": 10, "cpu_interval_s": 10})
	if _, has := out["platform"]; has || shxSection(t, out, "system")["currentCpuUsage"] != 85.0 {
		t.Errorf("out = %v", out)
	}
}
