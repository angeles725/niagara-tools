package triageconsole_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/triageconsole"
)

func TestSummaryDispatch(t *testing.T) {
	const usage = "usage: triage-console --summary --source station|workbench < console.txt   (see n4-platform/docs/CONSOLE-SUMMARY.md)\n"
	file := filepath.Join(t.TempDir(), "sample.txt")
	if err := os.WriteFile(file, []byte("WARNING [t][--summary] message\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name     string
		args     []string
		code     int
		out, err string
	}{
		{"help", []string{"--summary", "--help"}, 0, usage, ""},
		{"missing source", []string{"--summary"}, 2, "", usage},
		{"no file operands", []string{"--summary", "--source=station", file}, 2, "", usage},
		{"legacy help", []string{"--help"}, 3, "", "triage-console: unknown option: --help\n"},
		{"legacy site", []string{"--site", "--summary"}, 3, "", "triage-console: unknown option: --summary\n"},
		{"legacy tag value", []string{"--tag", "--summary", file}, 1,
			"FAIL  triage-console  sample.txt  1x t -> t  WARNING message @ [--summary]\n", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out, stderr bytes.Buffer
			s := cli.Stdio{Out: &out, Err: &stderr, Getenv: func(string) string {
				if tt.args[0] == "--summary" {
					t.Fatal("summary read triage defaults")
				}
				return ""
			}}
			code := triageconsole.Main(tt.args, s)
			if code != tt.code || out.String() != tt.out || stderr.String() != tt.err {
				t.Fatalf("got exit %d, stdout %q, stderr %q", code, out.String(), stderr.String())
			}
		})
	}
}
