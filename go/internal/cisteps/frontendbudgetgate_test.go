package cisteps

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func frontendBudgetGateFor(paths ...string) bool {
	for _, g := range SelectGates(paths) {
		if g.Name == frontendBudgetGateName {
			return !g.Soft
		}
	}
	return false
}

// TestFrontendBudgetGateRunsForTheFixtureTheHarnessAndTheDefaults (#1578): a fixture page file, the launcher, any
// file of the harness and the defaults each run the gate; a template's java does not.
func TestFrontendBudgetGateRunsForTheFixtureTheHarnessAndTheDefaults(t *testing.T) {
	for _, f := range []string{
		"build-n4-module-kit/fixtures/MinimalDash/MinimalDash/MinimalDash-ux/src/rc/js/store.js",
		"build-n4-module-kit/fixtures/MinimalDash/MinimalDash/MinimalDash-ux/src/rc/index.html",
		"build-n4-module-kit/toolbelt/frontend-budget.sh", "build-n4-module-kit/toolbelt/frontend-budget/net.js",
		"build-n4-module-kit/frontend-budget.defaults.json",
	} {
		if !frontendBudgetGateFor(f) {
			t.Errorf("%s: the frontend-budget gate is missing or soft", f)
		}
	}
	if frontendBudgetGateFor("build-n4-module-kit/templates/ws-placement/station-test/BWsRelayoutLinkTest.java") {
		t.Error("the frontend-budget gate runs for a template's java file")
	}
}

func runFrontendBudgetGate(t *testing.T, withScript bool, path string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	if withScript {
		script := filepath.Join(dir, "build-n4-module-kit", "toolbelt", "frontend-budget.sh")
		if err := os.MkdirAll(filepath.Dir(script), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(script, []byte("exit 7\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("no bash")
	}
	cmd := exec.Command(bash, "-c", frontendBudgetGateCmd)
	cmd.Dir, cmd.Env = dir, []string{"PATH=" + path}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// TestFrontendBudgetGateCommandSkipsOutsideTheKitAndWithoutNode: no script in the tree, or no node on PATH, prints a
// line and passes; the second is an `unchecked skip:` line.
func TestFrontendBudgetGateCommandSkipsOutsideTheKitAndWithoutNode(t *testing.T) {
	out, err := runFrontendBudgetGate(t, false, os.Getenv("PATH"))
	if err != nil || !strings.Contains(out, "frontend-budget: no toolbelt/frontend-budget.sh in this tree") {
		t.Errorf("a tree without the script: %q, %v", out, err)
	}
	out, err = runFrontendBudgetGate(t, true, t.TempDir())
	want := "unchecked skip: frontend-budget: node is not on PATH: the MinimalDash fixture was not measured"
	if err != nil || !strings.Contains(out, want) {
		t.Errorf("a tree with no node on PATH: %q, %v; want %q", out, err, want)
	}
}

// TestFrontendBudgetGateCommandFailsWhenTheMeasureFails: with node on PATH the launcher's exit code is the gate's.
func TestFrontendBudgetGateCommandFailsWhenTheMeasureFails(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node on PATH")
	}
	bash, _ := exec.LookPath("bash")
	_, err = runFrontendBudgetGate(t, true, filepath.Dir(node)+string(os.PathListSeparator)+filepath.Dir(bash))
	if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 7 {
		t.Errorf("the stub launcher exits 7: got %v", err)
	}
}
