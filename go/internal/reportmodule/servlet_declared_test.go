package reportmodule

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/servlet"
)

// TestUnreadableServletSourceNeverReadsAsNoServlet: declaresServlet skips a file it cannot read, which is safe
// only because lint-servlet exits 3 on that file first and servlet() then emits ERROR without asking.
func TestUnreadableServletSourceNeverReadsAsNoServlet(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads a mode 000 path")
	}
	for name, locked := range map[string]string{"a file": "/p/BS.java", "a folder": "/p"} {
		t.Run(name, func(t *testing.T) {
			src := t.TempDir()
			if err := os.MkdirAll(src+"/p", 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(src+"/p/BS.java", []byte("class BS extends BWebServlet {}\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(src+locked, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(src+locked, 0o755) })
			var out, errs bytes.Buffer
			code := lint.Command(servlet.Spec())([]string{"lint-servlet", src},
				cli.Stdio{Out: &out, Err: &errs, Getenv: func(string) string { return "" }})
			if code != 3 || !strings.Contains(errs.String(), src+locked) {
				t.Errorf("lint-servlet: exit %d, stderr %q: declaresServlet would be asked about an unread file", code, errs.String())
			}
		})
	}
}
