package stationpull

import (
	"archive/zip"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// treeOf is every entry under dir with its link target or content.
func treeOf(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		b.WriteString(d.Type().String() + " " + p)
		switch {
		case d.Type()&fs.ModeSymlink != 0:
			to, _ := os.Readlink(p)
			b.WriteString(" -> " + to)
		case d.Type().IsRegular():
			text, _ := os.ReadFile(p)
			b.WriteString(" " + string(text))
		}
		b.WriteString("\n")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func link(t *testing.T, target, name string) {
	t.Helper()
	if err := os.Symlink(target, name); err != nil {
		t.Fatal(err)
	}
}

func zipText(t *testing.T, archive, name string) string {
	t.Helper()
	r, err := zip.OpenReader(archive)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	f, err := r.Open(name)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

var summary = regexp.MustCompile(`^station-pull: (\S+\.zip) copied=7 verified=3 byname=0 zipped=3 bytes=\d+ excluded=4\n$`)

// B2: a symlinked regular file is in the archive by its content.
func TestLocalIncludesASymlinkedFileByContent(t *testing.T) {
	home, _ := fixture(t, "")
	dir, dest := localStation(t), filepath.Join(t.TempDir(), "out")
	outside := filepath.Join(t.TempDir(), "real.bog")
	if err := os.Rename(filepath.Join(dir, "config.bog"), outside); err != nil {
		t.Fatal(err)
	}
	link(t, outside, filepath.Join(dir, "config.bog"))
	before := treeOf(t, dir)
	code, out, errs := run(t, home, "--local", dir, "--dest", dest)
	m := summary.FindStringSubmatch(out)
	if code != 0 || errs != "" || m == nil {
		t.Fatalf("exit %d err %q out %q", code, errs, out)
	}
	if got := zipText(t, m[1], "LAB/config.bog"); got != "bog" {
		t.Errorf("config.bog holds %q", got)
	}
	if treeOf(t, dir) != before {
		t.Error("the source was changed")
	}
}

// B2: a symlink that cannot be included by content fails the run, which names it; no archive is written. One the
// exclusions leave out of the archive does not.
func TestLocalFailsAndNamesASymlinkItCannotInclude(t *testing.T) {
	other := t.TempDir()
	if err := os.WriteFile(filepath.Join(other, "x.bog"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct{ rel, target, why string }{
		"dangling":  {"sub/gone.txt", filepath.Join(other, "nothing"), "sub/gone.txt is a symlink to a file that is not there"},
		"directory": {"shared", other, "shared is a symlink to a directory"},
		"device":    {"null.txt", os.DevNull, "null.txt is a symlink to something that is not a regular file"},
	} {
		home, _ := fixture(t, "")
		dir, dest := localStation(t), t.TempDir()
		link(t, c.target, filepath.Join(dir, filepath.FromSlash(c.rel)))
		before := treeOf(t, dir)
		code, out, errs := run(t, home, "--local", dir, "--dest", dest)
		if code != 1 || out != "" || !strings.HasPrefix(errs, "station-pull: cannot copy "+dir+": "+c.why) {
			t.Errorf("%s: exit %d out %q err %q", name, code, out, errs)
		}
		noZip(t, dest)
		if treeOf(t, dir) != before {
			t.Errorf("%s: the source was changed", name)
		}
	}
	home, _ := fixture(t, "")
	dir := localStation(t)
	link(t, filepath.Join(other, "nothing"), filepath.Join(dir, "console.txt"))
	link(t, other, filepath.Join(dir, "alarm"))
	code, out, errs := run(t, home, "--local", dir, "--dest", t.TempDir())
	if code != 0 || errs != "" || !summary.MatchString(out) {
		t.Errorf("excluded links: exit %d err %q out %q", code, errs, out)
	}
}

// B10: a station directory that is a symlink is backed up under the name given, and a --dest that leads into it is
// refused.
func TestLocalBacksUpASymlinkedStationDirectory(t *testing.T) {
	home, _ := fixture(t, "")
	real, dest := localStation(t), filepath.Join(t.TempDir(), "out")
	linked := filepath.Join(t.TempDir(), "LINKED")
	link(t, real, linked)
	before := treeOf(t, real)
	code, out, errs := run(t, home, "--local", linked, "--dest", dest)
	m := summary.FindStringSubmatch(out)
	if code != 0 || errs != "" || m == nil {
		t.Fatalf("exit %d err %q out %q", code, errs, out)
	}
	if got := strings.Join(zipNames(t, m[1]), ","); got != "LINKED/a.txt,LINKED/config.bog,LINKED/sub/my file.bog" {
		t.Errorf("zip holds %s", got)
	}
	for _, c := range [][2]string{{linked, filepath.Join(real, "out")}, {real, filepath.Join(linked, "out")}} {
		code, out, errs = run(t, home, "--local", c[0], "--dest", c[1])
		if code != 3 || out != "" || !strings.Contains(errs, "--dest: "+c[1]+" is inside the station directory") {
			t.Errorf("--local %s --dest %s: exit %d err %q out %q", c[0], c[1], code, errs, out)
		}
	}
	if treeOf(t, real) != before {
		t.Error("the station was changed")
	}
}
