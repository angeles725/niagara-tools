package buildmodule

import (
	"os"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/winpath"
)

// mounted makes C:\ of the fixture its own directory: the WSL drive mount is the fixture dir, and <dir>/c leads
// back to it, so C:\nh is the fixture's niagara_home and C:\mod its module root.
func (f *fixture) mounted() {
	f.t.Helper()
	if err := os.Symlink(".", f.dir+"/c"); err != nil {
		f.t.Fatal(err)
	}
	old := winpath.Mount
	winpath.Mount = f.dir
	f.t.Cleanup(func() { winpath.Mount = old })
}

// A niagara_home or module root given as a Windows drive path (C:\… or C:/…) is read as its /mnt/c/… mount, said
// once on stdout, and the build goes on (#1498).
func TestAWindowsHomeAndRootAreReadAsTheirMount(t *testing.T) {
	for _, drive := range []string{`C:\`, `C:/`} {
		f := newFixture(t)
		f.signs()
		f.mounted()
		home, root := drive+"nh", drive+"mod"
		code := f.run("--install-into-home", "--no-drift-check", "--no-report", root, "Foo", home)
		f.wants("windows paths", code, ExitOK)
		for _, c := range []struct{ given, read string }{{home, f.dir + "/c/nh"}, {root, f.dir + "/c/mod"}} {
			line := "build.sh: INFO — " + c.given + " read as " + c.read
			if strings.Count(f.out, line) != 1 {
				t.Errorf("want one line %q in\n%s", line, f.out)
			}
		}
		if f.call("gradlew") == "" {
			t.Error("gradle did not run")
		}
	}
}

// Unchanged: WSL paths print no INFO line; a UNC niagara_home is left as given and refused as not a home.
func TestWSLPathsAndUNCAreUnchanged(t *testing.T) {
	f := newFixture(t)
	f.signs()
	f.wants("wsl", f.build("--no-drift-check", "--no-report"), ExitOK)
	if strings.Contains(f.out, "INFO —") && strings.Contains(f.out, "read as") {
		t.Errorf("an INFO line for WSL paths:\n%s", f.out)
	}
	f = newFixture(t)
	f.wants("unc", f.run("--install-into-home", f.root, "Foo", `\\srv\share\nh`), ExitEnv, `not a niagara_home (no etc/m2/repository): \\srv\share\nh`)
}
