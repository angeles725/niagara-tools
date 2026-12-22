package puretest

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// slowFixture is a module with one adapter and a NIAGARA_HOME whose jars all look as if on a Windows drive
// (issue #1748). The package's tests are serial: slowJar is a package variable.
func slowFixture(t *testing.T) *fixture {
	saved := slowJar
	t.Cleanup(func() { slowJar = saved })
	slowJar = func(string) bool { return true }
	f := newFixture(t)
	f.write("nh/modules/baja.jar", "baja")
	f.write("nh/modules/control.jar", "control")
	f.write("nh/modules/readme.txt", "not a jar")
	f.write("rt/src/com/example/demo/BAdapter.java", "")
	return f
}

// compiled runs the test class with NIAGARA_HOME and returns the class path of the adapter compile.
func (f *fixture) compiled(env ...string) string {
	f.t.Helper()
	os.Remove(f.dir + "/javac.log")
	var out, errb bytes.Buffer
	vars := map[string]string{"HOME": f.dir + "/home", homeEnv: f.dir + "/nh"}
	for i := 0; i+1 < len(env); i += 2 {
		vars[env[i]] = env[i+1]
	}
	code := Main([]string{f.rt, testClass}, cli.Stdio{Out: &out, Err: &errb, Getenv: func(k string) string { return vars[k] }})
	f.out, f.err = out.String(), errb.String()
	calls := f.javacCalls()
	if code != ExitOK || len(calls) != 2 {
		f.t.Fatalf("exit %d, %d javac calls, stderr %q", code, len(calls), f.err)
	}
	_, after, _ := strings.Cut(calls[1], "<-cp> <")
	cp, _, _ := strings.Cut(after, ">")
	return cp
}

// copies are the lines about copying jars.
func (f *fixture) copies() []string {
	var lines []string
	for _, line := range strings.Split(f.err, "\n") {
		if strings.Contains(line, "cop") {
			lines = append(lines, line)
		}
	}
	return lines
}

// homeListing names every entry under dir with its size and modification time.
func homeListing(dir string) string {
	var b strings.Builder
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil {
			info, _ := d.Info()
			fmt.Fprintln(&b, path, info.Size(), info.ModTime().UnixNano())
		}
		return nil
	})
	return b.String()
}

func readCopy(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestASlowHomeIsCompiledAgainstALocalCopyOfItsJars(t *testing.T) {
	f := slowFixture(t)
	before := homeListing(f.dir + "/nh")
	dir, ok := strings.CutSuffix(f.compiled(), "/*")
	if !ok || !strings.HasPrefix(dir, f.dir+"/home/.cache/niagara-tools/pure-test/") {
		t.Fatalf("class path is not a copy in the kit's cache: %q", dir)
	}
	names, _ := filepath.Glob(dir + "/*")
	if len(names) != 2 || readCopy(t, dir+"/baja.jar") != "baja" || readCopy(t, dir+"/control.jar") != "control" {
		t.Errorf("copy holds %v", names)
	}
	if lines := f.copies(); len(lines) != 1 || !strings.HasPrefix(lines[0], "run-pure-test: NOTICE copying 2 jars ") {
		t.Errorf("progress lines: %q", lines)
	}
	if after := homeListing(f.dir + "/nh"); after != before {
		t.Errorf("NIAGARA_HOME changed:\n%s\n%s", before, after)
	}
}

func TestTheCopyIsReused(t *testing.T) {
	f := slowFixture(t)
	first := f.compiled()
	before, _ := os.Stat(strings.TrimSuffix(first, "/*"))
	second := f.compiled()
	if after, err := os.Stat(strings.TrimSuffix(second, "/*")); err != nil || !os.SameFile(before, after) {
		t.Errorf("the copy was made again: %q then %q", first, second)
	}
	if lines := f.copies(); len(lines) != 0 {
		t.Errorf("a reused copy printed %q", lines)
	}
}

// Only the jar that changed is copied again (each deploy changes one). The previous copy stays while another run may
// compile against it, and goes once nobody has used it for a while.
func TestChangedJarsAreCopiedAgain(t *testing.T) {
	f := slowFixture(t)
	old := strings.TrimSuffix(f.compiled(), "/*")
	kept, _ := os.Stat(old + "/baja.jar")
	f.write("nh/modules/control.jar", "control, rebuilt")
	dir := strings.TrimSuffix(f.compiled(), "/*")
	if dir == old || readCopy(t, dir+"/control.jar") != "control, rebuilt" {
		t.Fatalf("stale copy: %q then %q", old, dir)
	}
	if now, err := os.Stat(dir + "/baja.jar"); err != nil || !os.SameFile(kept, now) {
		t.Errorf("the unchanged jar was copied again (%v)", err)
	}
	if lines := f.copies(); len(lines) != 1 || !strings.Contains(lines[0], "copying 1 jars ") {
		t.Errorf("progress lines: %q", lines)
	}
	if _, err := os.Stat(old); err != nil {
		t.Errorf("a copy used a moment ago was removed: %v", err)
	}
	longAgo := time.Now().Add(-2 * unusedAfter)
	for _, d := range []string{old, dir} {
		if err := os.Chtimes(d, longAgo, longAgo); err != nil {
			t.Fatal(err)
		}
	}
	f.compiled() // uses dir, which marks it as used
	f.write("nh/modules/control.jar", "control, rebuilt twice")
	f.compiled()
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Errorf("the unused copy is still there: %v", err)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Errorf("a copy used a moment ago was removed: %v", err)
	}
}

// A mirror's modules/ holds links to the install's jars; a dangling one is no jar to javac either.
func TestTheCopyFollowsAMirrorsLinks(t *testing.T) {
	f := slowFixture(t)
	f.write("install/alarm.jar", "alarm")
	for link, target := range map[string]string{"alarm.jar": "/install/alarm.jar", "gone.jar": "/install/gone.jar"} {
		if err := os.Symlink(f.dir+target, f.dir+"/nh/modules/"+link); err != nil {
			t.Fatal(err)
		}
	}
	dir := strings.TrimSuffix(f.compiled(), "/*")
	if info, err := os.Lstat(dir + "/alarm.jar"); err != nil || !info.Mode().IsRegular() || readCopy(t, dir+"/alarm.jar") != "alarm" {
		t.Errorf("alarm.jar not copied: %v", err)
	}
	if _, err := os.Lstat(dir + "/gone.jar"); !os.IsNotExist(err) {
		t.Errorf("dangling link copied: %v", err)
	}
}

func TestTheCopyGoesUnderXDGCacheHome(t *testing.T) {
	f := slowFixture(t)
	if cp := f.compiled("XDG_CACHE_HOME", f.dir+"/xdg"); !strings.HasPrefix(cp, f.dir+"/xdg/niagara-tools/pure-test/") {
		t.Errorf("class path %q", cp)
	}
}

// A cache that cannot be written leaves the run as it was, with one line saying so.
func TestAnUnusableCacheFallsBackToTheHome(t *testing.T) {
	f := slowFixture(t)
	f.write("home/.cache", "a file, not a directory")
	if cp := f.compiled(); cp != f.dir+"/nh/modules/*" {
		t.Errorf("class path %q", cp)
	}
	if lines := f.copies(); len(lines) != 1 || !strings.HasPrefix(lines[0], "run-pure-test: NOTICE could not copy ") {
		t.Errorf("lines: %q", lines)
	}
}
