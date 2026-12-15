package runtimelab

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Rule: a full run makes the four lab components under the lab parent, runs the experiments it can, writes one JSON
// report per experiment and a summary that maps each to its gap, rolls everything back, and the end state equals the
// start state. Experiments 4 and 6 are an operator checklist, never run.
func TestAFullRunReportsEveryExperimentAndCleansUp(t *testing.T) {
	l := newLab(t)
	code, out, errs := l.do(l.base("--credential-env-b", "LABB")...)
	if code != ExitOK {
		t.Fatalf("exit %d\nstdout:\n%s\nstderr:\n%s", code, out, errs)
	}
	for _, n := range []string{"1", "2", "3", "5"} {
		if st := l.report(n)["status"]; st != "observed" {
			t.Errorf("exp-%s status %v", n, st)
		}
	}
	for n, gap := range map[string]string{"1": "LAB-2026-12-14-1", "2": "LAB-2026-12-14-2", "3": "LAB-2026-12-14-3",
		"5": "LAB-2026-12-14-5", "4": "LAB-2026-12-14-4", "6": "LAB-2026-12-14-6"} {
		has(t, out, gap)
		if n == "4" || n == "6" {
			has(t, out, gap+"  checklist")
		}
	}
	data, err := os.ReadFile(filepath.Join(l.out, "summary.json"))
	if err != nil {
		t.Fatal(err)
	}
	var sum struct {
		Station     string
		Experiments []struct{ Gap, Status, Report string }
		EndState    string `json:"end_state"`
	}
	if err := json.Unmarshal(data, &sum); err != nil || len(sum.Experiments) != 6 || sum.Station != "LabStation" ||
		sum.EndState != "equals start state" {
		t.Errorf("summary: %v %+v", err, sum)
	}
	if _, err := os.Stat(filepath.Join(l.out, "checklist.md")); err != nil {
		t.Errorf("no checklist.md: %v", err)
	}
	state, _ := os.ReadFile(filepath.Join(l.dir, "state.json"))
	var st fakeState
	json.Unmarshal(state, &st)
	if len(st.Tree) != 0 {
		t.Errorf("components left on the fake station: %v", st.Tree)
	}
}

// Rule: the server of every session carries explicit write scope and nothing wider than the lab parent.
func TestTheServerIsStartedWithExplicitWriteScope(t *testing.T) {
	l := newLab(t)
	if code, _, errs := l.do(l.base("--only", "3")...); code != ExitOK {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	log := l.serverLog()
	has(t, log, "--allow-writes", "--write-scope station:|slot:/RuntimeLab", "--station LabStation=https://lab.invalid")
	for _, ln := range strings.Split(strings.TrimSpace(log), "\n") {
		if strings.Count(ln, "--write-scope") != 1 {
			t.Errorf("not exactly one write scope: %s", ln)
		}
	}
}

// Rule: a setup the station refuses is exit 1, no experiment runs, and nothing is left to clean.
func TestARefusedSetupStopsTheRun(t *testing.T) {
	l := newLab(t)
	t.Setenv("FAKE_FAIL_TOOL", "n4_create_component")
	code, _, errs := l.do(l.base()...)
	if code != ExitFail || !strings.Contains(errs, "setup failed") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
	if _, err := os.Stat(filepath.Join(l.out, "exp-3.json")); err == nil {
		t.Error("an experiment ran after a failed setup")
	}
}

// Rule: experiment 1 needs a second credential prefix; without --credential-env-b it is skipped, with the reason.
func TestExperiment1NeedsASecondUser(t *testing.T) {
	l := newLab(t)
	code, _, errs := l.do(l.base("--only", "1")...)
	if code != ExitOK {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	r := l.report("1")
	if r["status"] != "skipped" || !strings.Contains(r["note"].(string), "--credential-env-b") {
		t.Errorf("report: %v", r)
	}
}

// Rule: components that cannot be rolled back are named, and the run is exit 1.
func TestARollbackThatFailsIsNamedAndExit1(t *testing.T) {
	l := newLab(t)
	t.Setenv("FAKE_FAIL_TOOL", "n4_rollback")
	code, _, errs := l.do(l.base("--only", "3")...)
	if code != ExitFail || !strings.Contains(errs, "NOT rolled back: batches [B4 B3 B2 B1]") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
}

// Rule: only checklist experiments selected: the station is never contacted and the checklist is written.
func TestChecklistOnlyRunNeverContactsTheStation(t *testing.T) {
	l := newLab(t)
	code, out, errs := l.do(l.base("--only", "4", "--only", "6")...)
	if code != ExitOK || errs != "" {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	if l.contacted() {
		t.Error("the fake station was contacted")
	}
	data, err := os.ReadFile(filepath.Join(l.out, "checklist.md"))
	if err != nil {
		t.Fatal(err)
	}
	has(t, string(data), "LAB-2026-12-14-4", "LAB-2026-12-14-6", "jcmd <pid> GC.heap_info", "[CERT-live]")
	has(t, out, "LAB-2026-12-14-4  checklist", "LAB-2026-12-14-6  checklist")
}
