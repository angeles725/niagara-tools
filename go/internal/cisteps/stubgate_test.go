package cisteps

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func stubGateFor(paths ...string) *Gate {
	for _, g := range SelectGates(paths) {
		if g.Name == stubGateName {
			return &g
		}
	}
	return nil
}

// TestStubCompileGateRunsForTheSourcesItCompilesAndItsOwnCode (#1571): a wrong API name in a template, fixture or
// guide snippet, an edit of the baseline, and a change of the generator or the gate all run stub-compile.
func TestStubCompileGateRunsForTheSourcesItCompilesAndItsOwnCode(t *testing.T) {
	for _, f := range []string{
		"build-n4-module-kit/templates/ws-placement/station-test/BWsRelayoutLinkTest.java",
		"build-n4-module-kit/templates/dashboard-login/files/src/com/example/ModuleA/login/LoginRequest.java",
		"build-n4-module-kit/fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src/com/angeles/MinimalPan/BPanOffload.java",
		"build-n4-module-kit/types/driver-authoring.md", "build-n4-module-kit/stub-compile-baseline.txt",
		"go/internal/stubgen/emit.go", "go/internal/stubcompile/run.go", "scripts/lib/ci-local-stubs.sh",
	} {
		if g := stubGateFor(f); g == nil || g.Soft {
			t.Errorf("%s: the stub-compile gate is missing or soft: %+v", f, g)
		}
	}
	for _, f := range []string{"build-n4-module-kit/METHODOLOGY.md", "build-n4-module-kit/templates/VERSION-LEDGER.md",
		"build-n4-module-kit/toolbelt/java/n4kit/http/X.java", "README.md"} {
		if stubGateFor(f) != nil {
			t.Errorf("%s: the stub-compile gate runs for a file it does not compile", f)
		}
	}
}

// TestStubCompileGateCommandSkipsOutsideTheKitAndReportsMissingStubsLoudly: in a tree without the script the command
// says so; with the script, the stubs' absence is an `unchecked skip:` line (which ci-local shows on a pass).
func TestStubCompileGateCommandSkipsOutsideTheKitAndReportsMissingStubsLoudly(t *testing.T) {
	g := stubGateFor("scripts/lib/ci-local-stubs.sh")
	if g == nil || strings.ContainsAny(g.Command(), "\n\t") || !strings.Contains(g.Cmd, "scripts/lib/ci-local-stubs.sh") {
		t.Fatalf("gate = %+v", g)
	}
	dir := t.TempDir()
	cmd := exec.Command("bash", "-c", g.Cmd)
	cmd.Dir, cmd.Env = dir, os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "no scripts/lib/ci-local-stubs.sh in this tree") {
		t.Errorf("a tree without the script: %q, %v", out, err)
	}
}
