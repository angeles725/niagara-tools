package citeresolve

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/citeparse"
)

// StaleLauncher is the status of a `file:line` cite into a shell launcher (#1500): build.sh and verify-module.sh
// became launchers when their logic moved to Go, and a live card that cites their old line numbers still found
// the line, so the cite read RESOLVED while the line says nothing about what the card claims. It is a finding on
// live doctrine and HISTORICAL_DRIFT on a history card (scope.go).
const StaleLauncher Status = "STALE_LAUNCHER"

// launcherMarker is what makes a shell script a launcher: it gets its binary from go/go-tool.sh.
const launcherMarker = "go_tool_bin"

// launcherTool is the tool a launcher builds: `go_tool_bin "$GO_DIR" <tool>`.
var launcherTool = regexp.MustCompile(`go_tool_bin\s+"[^"]*"\s+([A-Za-z0-9_-]+)`)

// staleLauncher reports a cite with a line locator into a launcher the pointer resolved to: res is that
// result, and the answer is the STALE_LAUNCHER one naming the Go tool to cite instead.
func staleLauncher(p citeparse.Pointer, res Result) (Result, bool) {
	if res.Status != Resolved || res.File == "" || len(p.Lines) == 0 || !strings.HasSuffix(res.File, ".sh") {
		return res, false
	}
	body, err := os.ReadFile(res.File)
	if err != nil || !strings.Contains(string(body), launcherMarker) {
		return res, false
	}
	hint := "cite the Go file and line of its logic (go/internal/...), or drop the line"
	if m := launcherTool.FindSubmatch(body); m != nil {
		hint = fmt.Sprintf("cite the Go file and line of its logic (go/cmd/%s and the go/internal package it calls), or drop the line", m[1])
	}
	return Result{Status: StaleLauncher, File: res.File,
		Detail: fmt.Sprintf("%s is a launcher (its logic moved to Go), so a line cite into it points at nothing: %s", filepath.Base(res.File), hint)}, true
}
