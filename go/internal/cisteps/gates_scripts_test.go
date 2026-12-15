package cisteps

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/testutil"
)

const fileSizeGate = "go test ./internal/filesize"

func runsFileSize(paths ...string) bool {
	for _, g := range SelectGates(paths) {
		if g.Name == fileSizeGate {
			return true
		}
	}
	return false
}

// TestAChangedShellOrJavaScriptToolRunsTheFileSizeGate: the script-debt gate (go/internal/filesize, issue #1502) measures
// every *.sh and *.js under build-n4-module-kit/toolbelt and scripts, so a change to one of them, at any depth, runs it;
// without this row `--changed` left a shell-only change to CI.
func TestAChangedShellOrJavaScriptToolRunsTheFileSizeGate(t *testing.T) {
	for _, f := range []string{
		"build-n4-module-kit/toolbelt/build.sh", "build-n4-module-kit/toolbelt/hmi-sweep.js", "build-n4-module-kit/toolbelt/lib/x.sh",
		"scripts/ng-deploy.sh", "scripts/lib/common.sh", "scripts/tools/check.js",
	} {
		if !runsFileSize(f) {
			t.Errorf("%s: the file-size gate does not run", f)
		}
	}
}

// TestOtherFilesDoNotRunTheFileSizeGateForTheScriptTrees: what the script ratchet does not measure does not start it:
// the toolbelt's other files, a *.sh outside the two trees, and the tests (report-only counts).
func TestOtherFilesDoNotRunTheFileSizeGateForTheScriptTrees(t *testing.T) {
	for _, f := range []string{
		"build-n4-module-kit/toolbelt/INDEX.md", "build-n4-module-kit/toolbelt/data.json", "build-n4-module-kit/types/logic.md",
		"tests/ci-local.bats", "tests/fixtures/x/run.sh", "docs/notes.sh", "mcp-n4-kit/skill/run.sh",
	} {
		if runsFileSize(f) {
			t.Errorf("%s: the file-size gate runs for a file it does not measure", f)
		}
	}
}

// TestChangedPlansTheFileSizeGateForAScriptChange is the same through `--changed --gates`: one changed script is one hard row.
func TestChangedPlansTheFileSizeGateForAScriptChange(t *testing.T) {
	dir, _ := gitRepo(t)
	testutil.WriteIn(t, dir, "scripts/tool.sh", "#!/usr/bin/env bash\n")
	code, out, errs := runChanged(t, dir, "--tree", filepath.Join(t.TempDir(), "tree"), "--gates")
	if want := "gate\t" + fileSizeGate + "\thard\tcd go && go test ./internal/filesize\n"; code != 0 || errs != "" || !strings.Contains(out, want) {
		t.Errorf("exit %d, rows %q (stderr %q), want the file-size gate row", code, out, errs)
	}
}
