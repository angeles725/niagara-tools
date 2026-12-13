package hostbudget

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// repo makes a git directory fixture under a new work tree: objects/<name> files, "" content = a zero-byte file.
func repo(t *testing.T, files map[string]string) string {
	t.Helper()
	work := t.TempDir()
	for name, body := range files {
		p := filepath.Join(work, ".git", "objects", name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return work
}

// #1495: --git <dir> counts the zero-byte files under .git/objects. One empty loose object is a FAIL row (exit 1)
// that names the file and the way out: delete the named empty objects, git fsck, re-add the files.
func TestGitRowFailsOnAnEmptyLooseObject(t *testing.T) {
	work := repo(t, map[string]string{"ab/cdef0123": "", "12/3456": "data", "pack/pack-1.pack": "data"})
	code, out, errb := run(t, calm, append(fakeHost(t, "700", "48129"), "--git", work)...)
	empty := filepath.Join(work, ".git", "objects", "ab", "cdef0123")
	row := ""
	for _, ln := range strings.Split(out, "\n") {
		if strings.Contains(ln, " git-objects") {
			row = ln
		}
	}
	if code != ExitFail || errb != "" {
		t.Errorf("exit %d stderr %q, want 1 and none:\n%s", code, errb, out)
	}
	if !strings.HasPrefix(row, "FAIL git-objects 1/0 ") || !strings.Contains(row, empty) ||
		!strings.Contains(row, "delete the named empty objects") || !strings.Contains(row, "git fsck") ||
		!strings.Contains(row, "re-add the files from the work tree") {
		t.Errorf("git row = %q, want FAIL with the empty file %s and the way out", row, empty)
	}
	if strings.Contains(row, "12/3456") {
		t.Errorf("a non-empty object is named: %q", row)
	}
}

// A repository with no empty object PASSes; without --git there is no git row at all (the other rows are unchanged).
func TestGitRowPassesAndIsOptIn(t *testing.T) {
	work := repo(t, map[string]string{"12/3456": "data"})
	code, out, _ := run(t, calm, append(fakeHost(t, "700", "48129"), "--git", work)...)
	if code != ExitOK || !strings.Contains(out, "PASS git-objects 0/0\n") {
		t.Errorf("exit %d, want 0 with PASS git-objects 0/0:\n%s", code, out)
	}
	_, out, _ = run(t, calm, fakeHost(t, "700", "48129")...)
	if strings.Contains(out, "git-objects") {
		t.Errorf("a git row without --git:\n%s", out)
	}
}

// Many empty objects: the count is exact, the names are the first five, then how many more.
func TestGitRowNamesAtMostFive(t *testing.T) {
	files := map[string]string{}
	for _, n := range []string{"01/a", "02/b", "03/c", "04/d", "05/e", "06/f", "07/g"} {
		files[n] = ""
	}
	_, out, _ := run(t, calm, append(fakeHost(t, "700", "48129"), "--git", repo(t, files))...)
	if !strings.Contains(out, "FAIL git-objects 7/0 ") || !strings.Contains(out, "(+2 more)") || strings.Contains(out, "07/g") {
		t.Errorf("want 7 counted, five named and +2 more:\n%s", out)
	}
}

// A linked worktree has a .git file; its objects live in the common directory, which is where the row looks.
func TestGitRowFollowsALinkedWorktreeToTheCommonDir(t *testing.T) {
	main := repo(t, map[string]string{"ab/cdef": ""})
	link := t.TempDir()
	gitdir := filepath.Join(main, ".git", "worktrees", "w")
	for p, body := range map[string]string{
		filepath.Join(gitdir, "commondir"): "../..\n",
		filepath.Join(link, ".git"):        "gitdir: " + gitdir + "\n",
	} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	code, out, _ := run(t, calm, append(fakeHost(t, "700", "48129"), "--git", link)...)
	if code != ExitFail || !strings.Contains(out, "FAIL git-objects 1/0 ") || !strings.Contains(out, filepath.Join(main, ".git", "objects", "ab", "cdef")) {
		t.Errorf("exit %d, want the common dir's empty object:\n%s", code, out)
	}
}

// A directory that is no repository is a usage error (exit 3), never a pass.
func TestGitDirThatIsNoRepositoryIsExit3(t *testing.T) {
	code, out, errb := run(t, calm, append(fakeHost(t, "700", "48129"), "--git", t.TempDir())...)
	if code != ExitEnv || out != "" || !strings.Contains(errb, "--git") {
		t.Errorf("exit %d stdout %q stderr %q, want 3, no rows and a message naming --git", code, out, errb)
	}
}
