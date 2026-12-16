package vendored

import (
	"bytes"
	"os"
	"path/filepath"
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
	code := lint.Command(Spec())([]string{ID, "--strict", "--defects", rc + "/defects.md", rc + "/"},
		cli.Stdio{Out: &out, Err: &stderr})
	row := func(path, name string) string {
		return "WARN  lint-vendored  " + rc + "/" + path + "  not listed in rc/vendor/VENDORED.md; add a row: | " +
			name + " | <library> | <version> | <source URL> |\n"
	}
	want := row("vendor/z.css", "z.css") + row("lib/data.json", "lib/data.json")
	if code != 1 || out.String() != want || stderr.Len() != 0 {
		t.Fatalf("exit %d, stdout %q, stderr %q; want exit 1, stdout %q, empty stderr", code, out.String(), stderr.String(), want)
	}
}
