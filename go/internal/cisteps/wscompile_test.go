package cisteps

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestWsCompileGate(t *testing.T) {
	const name = "WR5 (compile ws-placement against Niagara)"
	command := func(path string) string {
		for _, gate := range SelectGates([]string{path}) {
			if gate.Name == name && !gate.Soft {
				return gate.Command()
			}
		}
		return ""
	}
	var script string
	for _, path := range []string{
		"build-n4-module-kit/templates/ws-placement/station-test/BWsRelayoutLinkTest.java",
		"build-n4-module-kit/templates/ws-placement/src/com/angeles/wsplacement/BajaWsSheet.java",
		"build-n4-module-kit/templates/kit-common/kitCommon/kitCommon-rt/src/com/example/kitCommon/model/WsGrid.java",
		"build-n4-module-kit/templates/station-test/srcTest/test/com/example/ModuleA/BModuleAStationTestBase.java",
		"tests/ws-placement-template.bats", "go/internal/cisteps/wscompile.go",
	} {
		if script = command(path); script == "" {
			t.Fatalf("no mandatory WR5 gate for %s", path)
		}
	}
	if command("README.md") != "" {
		t.Fatal("unrelated change runs WR5")
	}
	dir := t.TempDir()
	const fake = `#!/bin/bash
[[ "$*" == '--tap --print-output-on-failure --filter ^WR5: tests/ws-placement-template.bats' ]] || exit 2
printf '%s\n' "$RESULT"
exit "$STATUS"
`
	if err := os.WriteFile(filepath.Join(dir, "bats"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, home, result, status, want string
		exit                             int
	}{
		{"unconfigured", "", "", "1", "unchecked skip: WR5 requires WS_TEMPLATE_N4_HOME", 0},
		{"compiled", "install", "1..1\nok 1 WR5: compile", "0", "1..1\nok 1 WR5: compile", 0},
		{"skipped", "install", "1..1\nok 1 WR5: compile # skip missing jar", "0", "1..1\nok 1 WR5: compile # skip missing jar", 1},
		{"no match", "install", "1..0", "0", "1..0", 1},
		{"compiler error", "install", "1..1\nnot ok 1 WR5: compile", "1", "1..1\nnot ok 1 WR5: compile", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command("bash", "-c", script)
			cmd.Dir = dir
			cmd.Env = []string{"PATH=" + dir + ":/usr/bin:/bin", "WS_TEMPLATE_N4_HOME=" + tc.home, "RESULT=" + tc.result, "STATUS=" + tc.status}
			var out, diag bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &diag
			err := cmd.Run()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != tc.exit || out.String() != tc.want+"\n" || diag.Len() != 0 {
				t.Fatalf("%v, stdout %q, stderr %q", err, out.String(), diag.String())
			}
		})
	}
}
