package cisteps

import (
	"os/exec"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/testutil"
)

// TestLaunchersCheckGateIsHardAndRunsForAToolbeltEdit: a hand edit of a generated launcher fails the run, and the
// command skips with one line in a tree that has no generator.
func TestLaunchersCheckGateIsHardAndRunsForAToolbeltEdit(t *testing.T) {
	const tb = "build-n4-module-kit/toolbelt/"
	for _, f := range []string{tb + "lint-timers.sh", tb + "launchers.tsv"} {
		var found *Gate
		for _, g := range SelectGates([]string{f}) {
			if g.Name == launchersCheckName {
				found = &g
			}
		}
		if found == nil || found.Soft {
			t.Fatalf("%s: the launchers gate is missing or soft: %+v", f, found)
		}
	}
	dir := t.TempDir()
	run := func() (string, error) {
		cmd := exec.Command("bash", "-c", launchersCheckCmd)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if out, err := run(); err != nil || out != "launchers: no toolbelt/gen-launchers.sh in this tree\n" {
		t.Errorf("no generator: %q, %v", out, err)
	}
	testutil.WriteIn(t, dir, "build-n4-module-kit/toolbelt/gen-launchers.sh",
		"echo 'launchergen: toolbelt/x.sh differs from the table' >&2; exit 1\n")
	if out, err := run(); err == nil || out != "launchergen: toolbelt/x.sh differs from the table\n" {
		t.Errorf("a drifted launcher: %q, %v, want its line and a non-zero exit", out, err)
	}
}
