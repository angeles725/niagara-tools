package runtimelab

import (
	"os"
	"strings"
	"testing"
)

// Rule: without --run nothing is contacted or written: the plan lists the six experiments by their lab gap, the
// write scope, and says which ones the runner cannot run.
func TestDryRunIsTheDefaultAndPrintsThePlan(t *testing.T) {
	for _, args := range [][]string{{}, {"--dry-run"}} {
		l := newLab(t)
		code, out, errs := l.do(append(args, "--n4call", l.n4call, "--out", l.out)...)
		if code != ExitOK || errs != "" {
			t.Fatalf("exit %d, stderr %q", code, errs)
		}
		for n := 1; n <= 6; n++ {
			has(t, out, "LAB-2026-12-14-"+string(rune('0'+n)))
		}
		has(t, out, "dry run: nothing was contacted or written", "write scope: station:|slot:/RuntimeLab",
			"operator checklist (the runner cannot run it:", "to run for real: --run --station NAME --url URL")
		if l.contacted() {
			t.Error("the fake station was contacted")
		}
		if _, err := os.Stat(l.out); err == nil {
			t.Error("a dry run wrote the report directory")
		}
	}
}

// Rule: --only narrows the plan; an experiment number outside 1..6 is a usage error.
func TestOnlyNarrowsThePlan(t *testing.T) {
	l := newLab(t)
	code, out, _ := l.do("--only", "3", "--only", "5")
	if code != ExitOK || !strings.Contains(out, "LAB-2026-12-14-3") || !strings.Contains(out, "LAB-2026-12-14-5") ||
		strings.Contains(out, "LAB-2026-12-14-1 ") {
		t.Errorf("exit %d\n%s", code, out)
	}
	code, _, errs := l.do("--only", "7")
	if code != ExitUsage || !strings.Contains(errs, "--only takes 1 to 6") {
		t.Errorf("exit %d, stderr %q", code, errs)
	}
}

// Rule: --help is exit 0 on stdout and names every mode and guard.
func TestHelp(t *testing.T) {
	l := newLab(t)
	code, out, _ := l.do("--help")
	if code != ExitOK {
		t.Fatalf("exit %d", code)
	}
	has(t, out, "--dry-run", "--run", "--i-understand-this-writes", "--allow-station", "--only", "--out")
}
