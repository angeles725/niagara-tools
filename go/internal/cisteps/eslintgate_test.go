package cisteps

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func eslintGateFor(paths ...string) bool {
	for _, g := range SelectGates(paths) {
		if g.Name == eslintGateName {
			return !g.Soft
		}
	}
	return false
}

// TestEslintGateRunsForTheJsItLintsAndItsOwnCode (#1626): a template or fixture js file, the eslint config and its
// lock file, and the code that resolves the install each run the gate; a template's java does not.
func TestEslintGateRunsForTheJsItLintsAndItsOwnCode(t *testing.T) {
	for _, f := range []string{
		"build-n4-module-kit/templates/history-chart/ModuleA-ux/src/rc/js/chart-store.js",
		"build-n4-module-kit/fixtures/MinimalDash/MinimalDash/MinimalDash-ux/src/rc/js/store.js",
		"build-n4-module-kit/toolbelt/eslint/package-lock.json", "build-n4-module-kit/toolbelt/eslint.config.mjs",
		"go/internal/reportmodule/eslint_shared.go", "scripts/lib/ci-local-js.sh",
	} {
		if !eslintGateFor(f) {
			t.Errorf("%s: the eslint gate is missing or soft", f)
		}
	}
	if eslintGateFor("build-n4-module-kit/templates/ws-placement/station-test/BWsRelayoutLinkTest.java") {
		t.Error("the eslint gate runs for a java file")
	}
}

// TestEslintGateCommandSkipsOutsideTheKit: in a tree without the script the command says so and passes.
func TestEslintGateCommandSkipsOutsideTheKit(t *testing.T) {
	cmd := exec.Command("bash", "-c", eslintGateCmd)
	cmd.Dir, cmd.Env = t.TempDir(), os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "no scripts/lib/ci-local-eslint-gate.sh in this tree") {
		t.Errorf("a tree without the script: %q, %v", out, err)
	}
}
