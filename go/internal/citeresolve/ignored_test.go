package citeresolve

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A git-ignored copy is not part of the commit the gate judges, so it cannot make a citation ambiguous (#1753).
// An untracked file that is not ignored still counts: it is work in progress. Not parallel: it sets GIT_DIR.
func TestIgnoredCopiesAreNotSearched(t *testing.T) {
	repo := t.TempDir()
	write := func(rel, text string) {
		t.Helper()
		p := filepath.Join(repo, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	count := func(name string) int {
		t.Helper()
		g, err := New(Roots{Repo: repo, Research: t.TempDir(), Clients: t.TempDir()}).lookup(name, nil)
		if err != nil {
			t.Fatal(err)
		}
		return len(g)
	}
	write(".gitignore", ".lab/\n*.tmp.java\n")
	write("go/Helper.java", "x\n")
	write(".lab/run 1/ñ/Helper.java", "x\n")
	write("go/One.tmp.java", "x\n")
	if got := count("Helper.java"); got != 2 {
		t.Errorf("outside git: %d files, want both", got)
	}
	if out, err := exec.Command("git", "-C", repo, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	t.Setenv("GIT_DIR", filepath.Join(t.TempDir(), "elsewhere")) // as a hook sets it
	if got := count("Helper.java"); got != 1 {
		t.Errorf("with an ignored copy: %d files, want 1", got)
	}
	if got := count("One.tmp.java"); got != 0 {
		t.Errorf("an ignored file: %d files, want 0", got)
	}
	write("new/Helper.java", "x\n")
	if got := count("Helper.java"); got != 2 {
		t.Errorf("with an untracked file: %d files, want 2", got)
	}
}
