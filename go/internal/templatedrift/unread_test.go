package templatedrift

import (
	"os"
	"strings"
	"testing"
)

// deny makes path mode 000 for the test and restores its mode after it.
func deny(t *testing.T, path string) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root reads a mode 000 path")
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, st.Mode().Perm()) })
}

// group is a folder holding the module root Acme, a copy of the current template.
func group(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	copyTree(t, fixtures+"/current", dir+"/Acme")
	if r := run(dir); r.code != ExitOK {
		t.Fatalf("readable: code=%d %q %q", r.code, r.out, r.err)
	}
	return dir
}

func TestUnreadableSourceIsIncomplete(t *testing.T) {
	part := "/Acme/Acme-rt"
	for name, path := range map[string]string{
		"the folder given":   "",
		"a module root":      "/Acme",
		"a part":             part,
		"a src folder":       part + "/src",
		"a source file":      part + "/src/com/x/BLocked.java",
		"a folder beside it": "/locked",
	} {
		t.Run(name, func(t *testing.T) {
			dir := group(t)
			if err := os.MkdirAll(dir+part+"/src/com/x", 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(dir+"/locked", 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(dir+part+"/src/com/x/BLocked.java", []byte("class BLocked {}\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			deny(t, dir+path)
			r := run(dir)
			if r.code != ExitIncomplete {
				t.Errorf("code=%d, want %d: %q %q", r.code, ExitIncomplete, r.out, r.err)
			}
			want := "template-drift: cannot read " + dir + path
			if !strings.Contains(r.err, want) || !strings.Contains(r.err, ": Permission denied\n") {
				t.Errorf("stderr lacks %q with its cause: %q", want, r.err)
			}
			if r.out != "" && !strings.HasSuffix(r.out, "  ->  INCOMPLETE\n") {
				t.Errorf("summary is not INCOMPLETE: %q", r.out)
			}
		})
	}
}

func TestSummaryOnlyNamesNoUnreadablePath(t *testing.T) {
	dir := group(t)
	if err := os.MkdirAll(dir+"/locked", 0o755); err != nil {
		t.Fatal(err)
	}
	deny(t, dir+"/locked")
	r := run("--summary", dir)
	if r.code != ExitIncomplete || !strings.HasSuffix(r.out, " unreadable=1  ->  INCOMPLETE\n") {
		t.Errorf("code=%d %q", r.code, r.out)
	}
	if strings.Contains(r.out+r.err, dir) || !strings.Contains(r.err, "Permission denied") {
		t.Errorf("stderr must give the cause and no path: %q", r.err)
	}
}

func TestDriftStillExits1WhenSomethingWasUnreadable(t *testing.T) {
	dir := t.TempDir()
	copyTree(t, fixtures+"/old/Acme", dir+"/Acme")
	if err := os.MkdirAll(dir+"/locked", 0o755); err != nil {
		t.Fatal(err)
	}
	deny(t, dir+"/locked")
	r := run(dir)
	if r.code != ExitDrift || !strings.HasSuffix(r.out, "  ->  INCOMPLETE\n") || !strings.Contains(r.err, "Permission denied") {
		t.Errorf("code=%d %q %q", r.code, r.out, r.err)
	}
}
