package stationpull

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// localStation makes <t>/LAB with the files fakePlat copies, plus config.bog; it returns the directory.
func localStation(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "LAB")
	for rel, body := range map[string]string{
		"config.bog": "bog", "a.txt": "alpha", "sub/my file.bog": "bravo", "sub/console.txt": "c",
		"history/h.hdb": "d", "console.log": "e", "config.bog.b1": "f",
	} {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func noZip(t *testing.T, dest string) {
	t.Helper()
	if zips, _ := filepath.Glob(filepath.Join(dest, "*.zip")); len(zips) != 0 {
		t.Errorf("an archive was written: %v", zips)
	}
}

func TestLocalZipsAStationDirectoryWithTheDaemonRouteExclusions(t *testing.T) {
	home, _ := fixture(t, "echo ran >> \"$0.log\"\n")
	dir, dest := localStation(t), filepath.Join(t.TempDir(), "out")
	code, out, errs := run(t, home, "--local", dir, "--dest", dest)
	if code != 0 || errs != "" {
		t.Fatalf("exit %d err %q out %q", code, errs, out)
	}
	m := regexp.MustCompile(`^station-pull: (\S+/LAB-\d{8}T\d{6}Z\.zip) copied=7 verified=3 byname=0 zipped=3 bytes=\d+ excluded=4\n$`).FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("summary:\n%s", out)
	}
	if got := strings.Join(zipNames(t, m[1]), ","); got != "LAB/a.txt,LAB/config.bog,LAB/sub/my file.bog" {
		t.Errorf("zip holds %s", got)
	}
	if b, err := os.ReadFile(filepath.Join(dest, "station", "history", "h.hdb")); err != nil || string(b) != "d" {
		t.Errorf("the copy lacks history/h.hdb: %q %v", b, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(b) != "alpha" {
		t.Error("the source was changed")
	}
	if _, err := os.Stat(filepath.Join(home, "bin", "plat.log")); err == nil {
		t.Error("plat ran under --local")
	}
}

func TestLocalExcludeFlagsReplaceTheDefaults(t *testing.T) {
	home, _ := fixture(t, "")
	code, out, errs := run(t, home, "--local", localStation(t), "--dest", t.TempDir(),
		"--exclude-files", "*.log;console.*", "--exclude-dirs", "sub")
	if code != 0 || !strings.Contains(out, "zipped=4 ") || !strings.Contains(out, "excluded=3\n") {
		t.Fatalf("exit %d err %q out %q", code, errs, out)
	}
}

func TestLocalDryRunPrintsThePlanAndTouchesNothing(t *testing.T) {
	home, _ := fixture(t, "echo ran >> \"$0.log\"\n")
	dir, dest := localStation(t), filepath.Join(t.TempDir(), "out")
	code, out, errs := run(t, home, "--local", dir, "--dry-run", "--dest", dest)
	if code != 0 || errs != "" {
		t.Fatalf("exit %d err %q", code, errs)
	}
	want := "station-pull: dry run, nothing done\nlocal copy " + dir + " " + filepath.Join(dest, "station") + "\n" +
		"zip " + filepath.Join(dest, "station") + " " + filepath.Join(dest, "LAB-<UTC stamp>.zip") + "\n"
	if out != want {
		t.Errorf("dry run:\n%s\nwant:\n%s", out, want)
	}
	if _, err := os.Stat(dest); err == nil {
		t.Error("--dry-run created the destination")
	}
	if _, err := os.Stat(filepath.Join(home, "bin", "plat.log")); err == nil {
		t.Error("plat ran under --dry-run")
	}
}

// during runs f on the source when the named file of the local copy has just been copied.
func during(t *testing.T, rel string, f func()) {
	t.Helper()
	copyHook = func(got string) {
		if got == rel {
			f()
		}
	}
	t.Cleanup(func() { copyHook = nil })
}

func TestLocalFailsWhenAFileGrowsDuringTheCopy(t *testing.T) {
	home, _ := fixture(t, "")
	dir, dest := localStation(t), t.TempDir()
	during(t, "config.bog", func() {
		f, err := os.OpenFile(filepath.Join(dir, "config.bog"), os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			t.Error(err)
			return
		}
		f.WriteString("more")
		f.Close()
	})
	code, out, errs := run(t, home, "--local", dir, "--dest", dest)
	if code != 1 || out != "" || !strings.Contains(errs, "changed during the copy: config.bog") {
		t.Fatalf("exit %d out %q err %q", code, out, errs)
	}
	noZip(t, dest)
}

func TestLocalFailsWhenOnlyTheModificationTimeChangesDuringTheCopy(t *testing.T) {
	home, _ := fixture(t, "")
	dir, dest := localStation(t), t.TempDir()
	during(t, "a.txt", func() {
		later := time.Now().Add(time.Hour)
		if err := os.Chtimes(filepath.Join(dir, "a.txt"), later, later); err != nil {
			t.Error(err)
		}
	})
	code, _, errs := run(t, home, "--local", dir, "--dest", dest)
	if code != 1 || !strings.Contains(errs, "changed during the copy: a.txt") {
		t.Fatalf("exit %d err %q", code, errs)
	}
	noZip(t, dest)
}

// A file copied earlier that changes while a later one is copied is caught by the final comparison.
func TestLocalFailsWhenAnAlreadyCopiedFileChangesBeforeTheCopyEnds(t *testing.T) {
	home, _ := fixture(t, "")
	dir, dest := localStation(t), t.TempDir()
	during(t, "sub/my file.bog", func() {
		if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("alpha2"), 0o644); err != nil {
			t.Error(err)
		}
	})
	code, _, errs := run(t, home, "--local", dir, "--dest", dest)
	if code != 1 || !strings.Contains(errs, "changed during the copy: a.txt") {
		t.Fatalf("exit %d err %q", code, errs)
	}
	noZip(t, dest)
}

// History and log files an excluded pattern drops are written by a live station and never archived.
func TestLocalIgnoresAChangeInAFileTheArchiveLeavesOut(t *testing.T) {
	home, _ := fixture(t, "")
	dir := localStation(t)
	during(t, "history/h.hdb", func() {
		if err := os.WriteFile(filepath.Join(dir, "history", "h.hdb"), []byte("dddd"), 0o644); err != nil {
			t.Error(err)
		}
	})
	if code, out, errs := run(t, home, "--local", dir, "--dest", t.TempDir()); code != 0 {
		t.Fatalf("exit %d err %q out %q", code, errs, out)
	}
}

func TestLocalUsageErrors(t *testing.T) {
	home, env := fixture(t, "")
	dir := localStation(t)
	noBog := t.TempDir()
	file := filepath.Join(t.TempDir(), "afile")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	badName := filepath.Join(t.TempDir(), "my station")
	if err := os.MkdirAll(badName, 0o755); err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(dir, "out")
	for name, args := range map[string][]string{
		"with --station":          {"--local", dir, "--station", "LAB", "--dest", t.TempDir()},
		"with --env":              {"--local", dir, "--env", env, "--dest", t.TempDir()},
		"with --home":             {"--local", dir, "--home", home, "--dest", t.TempDir()},
		"no --dest":               {"--local", dir},
		"missing directory":       {"--local", filepath.Join(dir, "nope"), "--dest", t.TempDir()},
		"a file":                  {"--local", file, "--dest", t.TempDir()},
		"no config.bog":           {"--local", noBog, "--dest", t.TempDir()},
		"a name plat would split": {"--local", badName, "--dest", t.TempDir()},
		"dest inside the source":  {"--local", dir, "--dest", inside},
	} {
		code, out, errs := run(t, home, args...)
		if code != 3 || out != "" || !strings.Contains(errs, "usage: station-pull") {
			t.Errorf("%s: exit %d out %q err %q", name, code, out, errs)
		}
	}
	if _, err := os.Stat(inside); err == nil {
		t.Error("a refused destination was created")
	}
}

func TestLocalRefusesANonEmptyDestination(t *testing.T) {
	home, _ := fixture(t, "")
	full := t.TempDir()
	if err := os.WriteFile(filepath.Join(full, "keep.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errs := run(t, home, "--local", localStation(t), "--dest", full)
	if code != 3 || out != "" || !strings.Contains(errs, "--dest") {
		t.Errorf("exit %d out %q err %q", code, out, errs)
	}
	if b, _ := os.ReadFile(filepath.Join(full, "keep.txt")); string(b) != "x" {
		t.Error("the non-empty destination was changed")
	}
}
