package mirrorhome

import (
	"os"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/winpath"
)

// driveC makes C:\ the fixture directory: the WSL drive mount is the fixture dir, and <dir>/c leads back to it.
func (f *fixture) driveC() {
	f.t.Helper()
	if err := os.Symlink(".", f.path("c")); err != nil {
		f.t.Fatal(err)
	}
	old := winpath.Mount
	winpath.Mount = f.dir
	f.t.Cleanup(func() { winpath.Mount = old })
}

// The source and the mirror dir given as Windows drive paths (C:\… or C:/…) are read as their /mnt/c/… mount, each
// said once on stderr; the mirror is made there and its line names the path as read (#1498).
func TestWindowsPathsAreReadAsTheirMount(t *testing.T) {
	for _, drive := range []string{`C:\`, `C:/`} {
		f := newFixture(t)
		f.driveC()
		src, mir := drive+"nh", drive+"mir"
		readSrc, readMir := f.dir+"/c/nh", f.dir+"/c/mir"
		code := f.mirror(src, mir)
		f.wants(drive, code, ExitOK, "mirror ready: "+readMir+"  (3 jars linked, modules/ writable, excluded: none)\n",
			"mirror-niagara-home: INFO — "+src+" read as "+readSrc+"\nmirror-niagara-home: INFO — "+mir+" read as "+readMir+"\n")
		if _, err := os.Lstat(f.path("mir/modules/baja.jar")); err != nil {
			t.Errorf("%s: no mirror made: %v", drive, err)
		}
	}
}

// Unchanged: a UNC source is no niagara_home, said as given.
func TestAUNCSourceIsLeftAlone(t *testing.T) {
	f := newFixture(t)
	f.wants("unc", f.mirror(`\\srv\share\nh`, f.path("mir")), ExitUsage, "", "not a niagara_home (no etc/m2/repository): \\\\srv\\share\\nh\n")
}
