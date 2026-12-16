package signingaudit

import (
	"bytes"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

func TestPrerequisites(t *testing.T) {
	empty := t.TempDir()
	missing := empty + "/missing"
	for _, tt := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"usage", nil, 2, "usage: audit-signing-roots.sh <client-dir>...\n"},
		{"all paths first", []string{empty, missing}, 3, "audit-signing-roots: not a directory: " + missing + "\n"},
		{"no modules", []string{empty}, 3, "audit-signing-roots: no module (BUILD-STATE.md) under " + empty + "\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out, errs bytes.Buffer
			code := Main(tt.args, cli.Stdio{Out: &out, Err: &errs})
			if code != tt.code || out.Len() != 0 || errs.String() != tt.want {
				t.Fatalf("exit %d, stdout %q, stderr %q; want %d, empty, %q", code, out.String(), errs.String(), tt.code, tt.want)
			}
		})
	}
}
