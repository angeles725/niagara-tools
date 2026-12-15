package quickref

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cisteps"
)

// gatesFor lists the gate rows a change to path runs: the package's test row and the advisory --check row.
func gatesFor(path string) (pkg, advisory *cisteps.Gate) {
	for _, g := range cisteps.SelectGates([]string{path}) {
		g := g
		for _, p := range g.Pkgs {
			if p == "internal/quickref" {
				pkg = &g
			}
		}
		if g.Soft && strings.Contains(g.Cmd, "gen-quickref.sh --check") {
			advisory = &g
		}
	}
	return
}

// TestAStaleCardIsAnAdvisoryWarnNeverAFailure: a change to a card source runs `gen-quickref.sh --check` as a Soft
// row (a WARN, whatever its exit), and the package's real-kit tests are not part of a hard gate on that change (#1575).
func TestAStaleCardIsAnAdvisoryWarnNeverAFailure(t *testing.T) {
	for _, path := range []string{
		"build-n4-module-kit/BUILD-LOOP.md", "build-n4-module-kit/types/dashboard.md", "build-n4-module-kit/toolbelt/lint-timers.sh",
		"build-n4-module-kit/quickref/logic.md", "go/internal/quickref/files.go", "go/internal/scaffoldmodule/types.go",
	} {
		if _, adv := gatesFor(path); adv == nil || !adv.Soft || adv.Pkgs != nil {
			t.Errorf("a change to %s does not run the advisory quickref --check row: %+v", path, adv)
		}
	}
	for _, path := range []string{"build-n4-module-kit/types/dashboard.md", "build-n4-module-kit/toolbelt/lint-timers.sh", "docs/unrelated.md"} {
		pkg, adv := gatesFor(path)
		if pkg != nil {
			t.Errorf("a change to %s runs the quickref package tests as a hard gate", path)
		}
		if path == "docs/unrelated.md" && adv != nil {
			t.Error("an unrelated change runs the quickref check")
		}
	}
	if pkg, _ := gatesFor("build-n4-module-kit/fixtures/MinimalDash/build.gradle.kts"); pkg == nil || pkg.Soft {
		t.Error("a scaffold input change must run the generator's own tests, hard")
	}
}

// TestTheAdvisoryRowSkipsInATreeWithoutTheLauncher: a throwaway fixture repository has no gen-quickref.sh.
func TestTheAdvisoryRowSkipsInATreeWithoutTheLauncher(t *testing.T) {
	_, adv := gatesFor("build-n4-module-kit/BUILD-LOOP.md")
	cmd := exec.Command("bash", "-c", adv.Cmd)
	cmd.Dir = t.TempDir()
	out, err := cmd.CombinedOutput()
	if err != nil || string(out) != "quickref: no toolbelt/gen-quickref.sh in this tree\n" {
		t.Errorf("%q, %v", out, err)
	}
}
