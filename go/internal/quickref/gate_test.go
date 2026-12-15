package quickref

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cisteps"
)

// TestAChangeToACardSourceRunsTheQuickrefGate: ci-local --changed replays this package's tests (and with them
// `quickref --check`) when a guide, BUILD-LOOP.md, a lint header, the scaffold or a card changes (#1575).
func TestAChangeToACardSourceRunsTheQuickrefGate(t *testing.T) {
	for _, path := range []string{
		"build-n4-module-kit/BUILD-LOOP.md", "build-n4-module-kit/types/dashboard.md", "build-n4-module-kit/toolbelt/lint-timers.sh",
		"build-n4-module-kit/quickref/logic.md", "go/internal/quickref/files.go", "go/internal/scaffoldmodule/types.go",
	} {
		found := false
		for _, g := range cisteps.SelectGates([]string{path}) {
			for _, p := range g.Pkgs {
				found = found || p == "internal/quickref"
			}
		}
		if !found {
			t.Errorf("a change to %s does not run the quickref gate", path)
		}
	}
	for _, g := range cisteps.SelectGates([]string{"docs/unrelated.md"}) {
		for _, p := range g.Pkgs {
			if p == "internal/quickref" {
				t.Error("an unrelated change runs the quickref gate")
			}
		}
	}
}
