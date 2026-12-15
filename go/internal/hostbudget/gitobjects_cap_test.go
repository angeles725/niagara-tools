package hostbudget

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// #1567 F3: the --git walk visits at most GitMaxEntries entries of .git/objects, as the GOCACHE walk does, so a
// repository with a very large loose-object store cannot stall every ci-local run.
func TestGitObjectsWalkIsBounded(t *testing.T) {
	t.Parallel()
	files := map[string]string{}
	for i := 0; i < 40; i++ {
		files[fmt.Sprintf("%02x/obj%d", i, i)] = "data"
	}
	work := repo(t, files)
	c, p := healthy(t)
	c.GitObjects = filepath.Join(work, ".git", "objects")
	c.GitMaxEntries = 10
	rows, err := Check(c, p)
	if err != nil {
		t.Fatal(err)
	}
	r, ok := rowFor(rows, "git-objects")
	if !ok || r.Status != Warn || !strings.Contains(r.String(), "walk stopped after 10 entries") ||
		!strings.Contains(r.String(), "git gc") || !strings.HasPrefix(r.Used, ">=") {
		t.Errorf("git-objects row %q (present %v), want a WARN, >= used, naming the stopped walk and git gc", r, ok)
	}
	c.GitMaxEntries = 1000
	rows, _ = Check(c, p)
	if r, _ := rowFor(rows, "git-objects"); r.Status != Pass || r.Used != "0" {
		t.Errorf("a walk under the cap: row %q, want PASS 0", r)
	}
}

// An empty object found before the cap is still a FAIL, and the count says it is a floor.
func TestGitObjectsEmptyFoundBeforeTheCapStillFails(t *testing.T) {
	t.Parallel()
	files := map[string]string{"00/empty": ""}
	for i := 1; i < 40; i++ {
		files[fmt.Sprintf("%02x/obj%d", i, i)] = "data"
	}
	c, p := healthy(t)
	c.GitObjects = filepath.Join(repo(t, files), ".git", "objects")
	c.GitMaxEntries = 10
	rows, _ := Check(c, p)
	r, ok := rowFor(rows, "git-objects")
	if !ok || r.Status != Fail || r.Used != ">=1" || !strings.Contains(r.String(), "00/empty") ||
		!strings.Contains(r.String(), "walk stopped after 10 entries") {
		t.Errorf("git-objects row %q (present %v), want FAIL >=1 naming the file and the stopped walk", r, ok)
	}
}

// A Config without a cap (a zero GitMaxEntries) walks with the default, never unbounded.
func TestGitObjectsZeroCapMeansTheDefault(t *testing.T) {
	t.Parallel()
	c, p := healthy(t)
	c.GitObjects = filepath.Join(repo(t, map[string]string{"12/3456": "data"}), ".git", "objects")
	rows, _ := Check(c, p)
	if r, _ := rowFor(rows, "git-objects"); r.Status != Pass {
		t.Errorf("git-objects row %q, want PASS with the default cap", r)
	}
	if defaultGitMaxEntries <= 0 {
		t.Errorf("defaultGitMaxEntries = %d, want a positive bound", defaultGitMaxEntries)
	}
}
