package testutil

import (
	"os"
	"path/filepath"
	"testing"
)

// failed records a Fatalf instead of stopping the test, so a failing helper can be observed.
type failed struct {
	testing.TB
	msg string
}

func (f *failed) Helper()                        {}
func (f *failed) Fatal(args ...any)              { f.msg = "fatal" }
func (f *failed) Fatalf(format string, a ...any) { f.msg = "fatal" }

func TestWriteFileCreatesParentsAndReadFileReadsItBack(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a", "b", "c.txt")
	WriteFile(t, p, "hello\n")
	if got := ReadFile(t, p); got != "hello\n" {
		t.Errorf("ReadFile = %q, want %q", got, "hello\n")
	}
	if got := string(ReadBytes(t, p)); got != "hello\n" {
		t.Errorf("ReadBytes = %q", got)
	}
	if st, err := os.Stat(p); err != nil || st.Mode().Perm() != 0o644 {
		t.Errorf("mode %v, %v, want 0644", st, err)
	}
}

func TestWriteInAndWriteTreeJoinUnderTheRoot(t *testing.T) {
	root := t.TempDir()
	WriteIn(t, root, "x/y.txt", "1")
	WriteTree(t, root, map[string]string{"p/q.txt": "2", "r.txt": "3"})
	for rel, want := range map[string]string{"x/y.txt": "1", "p/q.txt": "2", "r.txt": "3"} {
		if got := ReadFile(t, filepath.Join(root, rel)); got != want {
			t.Errorf("%s = %q, want %q", rel, got, want)
		}
	}
}

func TestMkdirAndMust(t *testing.T) {
	d := filepath.Join(t.TempDir(), "m", "n")
	Mkdir(t, d)
	if st, err := os.Stat(d); err != nil || !st.IsDir() {
		t.Errorf("Mkdir: %v, %v", st, err)
	}
	Must(t, nil)
}

func TestFailuresStopTheTest(t *testing.T) {
	f := &failed{TB: t}
	Must(f, os.ErrNotExist)
	if f.msg == "" {
		t.Error("Must(err) did not fail the test")
	}
	f = &failed{TB: t}
	ReadFile(f, filepath.Join(t.TempDir(), "missing"))
	if f.msg == "" {
		t.Error("ReadFile of a missing file did not fail the test")
	}
	f = &failed{TB: t}
	WriteFile(f, filepath.Join(t.TempDir(), "f", "g"), "x") // a directory in the way is fine; a file in the way is not
	if f.msg != "" {
		t.Errorf("WriteFile under a new directory failed: %s", f.msg)
	}
	blocker := filepath.Join(t.TempDir(), "file")
	WriteFile(t, blocker, "x")
	f = &failed{TB: t}
	WriteFile(f, filepath.Join(blocker, "child"), "x")
	if f.msg == "" {
		t.Error("WriteFile under a regular file did not fail the test")
	}
}
