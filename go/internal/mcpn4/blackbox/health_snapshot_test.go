package blackbox

// n4_health_snapshot and n4_health_diff (#1196) on the fake station: a named file of the numbers
// the health reads give, and the numbers that differ between two of them.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHealthSnapshotWritesTheNumbersTheHealthReadsGive(t *testing.T) {
	t.Parallel()
	r, _ := hsRig(t)
	out := hsSnap(r, "before_install", nil)
	file := filepath.Join(r.StateDir, "snapshots", "before_install.json")
	if out["name"] != "before_install" || out["station"] != "FakeStation" || out["file"] != file ||
		out["station_time"] != "2026-11-15T19:05:43.877-06:00" || out["uptime_s"] != 1000.0 {
		t.Fatalf("reply = %v", out)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"format": "mcp-n4.health-snapshot/v1"`, `"system.numCpus": 16`, `"engine.scan.scan_count": 123456`,
		`"engine.scan.average_ms": 0.0525`, `"engine.queues.long_timers.peak": 27`, `"platform.threads.peak": 90`, `"capacity.Points.used": 36`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("file lacks %s:\n%s", want, data)
		}
	}
	// What is left out: a number the system section already gives, and the hogs list.
	for _, none := range []string{"platform.cpu.", "platform.memory.", "engine.hogs"} {
		if strings.Contains(string(data), none) {
			t.Errorf("file holds %s:\n%s", none, data)
		}
	}
	// A value the station did not give is absent, never 0: the JMX fixture has no current thread count.
	if strings.Contains(string(data), "platform.threads.current") || strings.Contains(string(data), "Password") {
		t.Errorf("file holds a value that was not read:\n%s", data)
	}
	if info, _ := os.Stat(file); info == nil || info.Mode().Perm() != 0o600 {
		t.Errorf("file mode %v", info)
	}
	for _, key := range []string{"token", "plan", "dry_run"} {
		if _, present := out[key]; present {
			t.Errorf("a read replied with %s: %v", key, out)
		}
	}
}

func TestHealthSnapshotRefusesABadOrTakenName(t *testing.T) {
	t.Parallel()
	r, _ := hsRig(t)
	hsSnap(r, "one", nil)
	if text := r.Srv.Err("n4_health_snapshot", Args{"name": "one"}); !strings.Contains(text, "already exists") {
		t.Errorf("taken name: %s", text)
	}
	if text := r.Srv.Err("n4_health_snapshot", Args{"name": "../one"}); !strings.Contains(text, "name must be letters, digits") {
		t.Errorf("path name: %s", text)
	}
}

func TestHealthSnapshotLeavesOutASectionItCouldNotRead(t *testing.T) {
	t.Parallel()
	r, _ := hsRig(t)
	out := hsSnap(r, "no_engine", Args{"engine": false})
	data, _ := os.ReadFile(filepath.Join(r.StateDir, "snapshots", "no_engine.json"))
	if strings.Contains(string(data), "engine.") || out["sections"] == nil {
		t.Errorf("engine=false: reply %v, file %s", out, data)
	}
}

func TestHealthDiffReportsExactlyTheThreeNumbersThatChanged(t *testing.T) {
	t.Parallel()
	r, sv := hsRig(t)
	hsSnap(r, "a", nil)
	hsEngine(sv, "0.0525ms", "0.0800ms", "42ms [42ms]", "50ms [50ms]", "3 (Peak 3)", "3 (Peak 5)")
	hsSnap(r, "b", nil)
	out := r.Srv.OK("n4_health_diff", Args{"before": "a", "after": "b"})
	got := hsChanged(t, out)
	if len(got) != 3 {
		t.Fatalf("changed = %v", out["changed"])
	}
	for key, want := range map[string][3]float64{"engine.scan.average_ms": {0.0525, 0.08, 0.0275},
		"engine.scan.peak.ms": {42, 50, 8}, "engine.queues.medium_timers.peak": {3, 5, 2}} {
		g := got[key]
		if g == nil || g["before"] != want[0] || g["after"] != want[1] || g["difference"] != want[2] || g["cumulative"] != false {
			t.Errorf("%s = %v, want %v", key, g, want)
		}
	}
	if out["station_restarted"] != false || out["not_read"].([]any) == nil || len(out["not_read"].([]any)) != 0 {
		t.Errorf("restart/not_read = %v / %v", out["station_restarted"], out["not_read"])
	}
	for _, key := range []string{"verdict", "regression", "ok"} {
		if _, present := out[key]; present {
			t.Errorf("a diff carries a judgement %s", key)
		}
	}
}

func TestHealthDiffMarksACounterThatOnlyGrows(t *testing.T) {
	t.Parallel()
	r, sv := hsRig(t)
	hsSnap(r, "a", nil)
	hsEngine(sv, "123456", "130000")
	hsSnap(r, "b", nil)
	got := hsChanged(t, r.Srv.OK("n4_health_diff", Args{"before": "a", "after": "b"}))
	if g := got["engine.scan.scan_count"]; len(got) != 1 || g == nil || g["cumulative"] != true || g["difference"] != 6544.0 {
		t.Errorf("changed = %v", got)
	}
}
