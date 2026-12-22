package vendored

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

func TestLedgerPathsAndNotes(t *testing.T) {
	t.Parallel()
	rc := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(rc, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("defects.md", "| Library | File | Affected | Defect | Fix |\n|---|---|---|---|---|\n")
	write("shared/VENDORED.md", "| File | Library | Version | Source URL |\n|---|---|---|---|\n")
	if err := os.Symlink(rc+"/shared", rc+"/vendor"); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"shared/z.css", "shared/licenses.js", "lib/LICENSE.js", "lib/licenceExtra",
		"lib/.hidden/a.cjs", "lib/app-worktrees/b.mjs", "lib/data.json", "own.js"} {
		write(rel, "")
	}
	if err := os.Symlink(rc+"/own.js", rc+"/lib/link.js"); err != nil {
		t.Fatal(err)
	}

	var out, stderr bytes.Buffer
	run := func() int {
		out.Reset()
		stderr.Reset()
		return lint.Command(Spec())([]string{ID, "--strict", "--defects", rc + "/defects.md", rc + "/"},
			cli.Stdio{Out: &out, Err: &stderr})
	}
	// #1817: lib/link.js leaves the walked folder lib/, so the run is incomplete and names it.
	if code := run(); code != 3 || !strings.Contains(stderr.String(), rc+"/lib/link.js': symbolic link out of") {
		t.Fatalf("exit %d, stderr %q; want exit 3 naming lib/link.js", code, stderr.String())
	}
	if err := os.Remove(rc + "/lib/link.js"); err != nil {
		t.Fatal(err)
	}
	code := run()
	row := func(path, name string) string {
		return "WARN  lint-vendored  " + rc + "/" + path + "  not listed in rc/vendor/VENDORED.md; add a row: | " +
			name + " | <library> | <version> | <source URL> |\n"
	}
	want := row("vendor/z.css", "z.css") + row("lib/data.json", "lib/data.json")
	if code != 1 || out.String() != want || stderr.Len() != 0 {
		t.Fatalf("exit %d, stdout %q, stderr %q; want exit 1, stdout %q, empty stderr", code, out.String(), stderr.String(), want)
	}
}
