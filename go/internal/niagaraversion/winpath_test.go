package niagaraversion

import (
	"os"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/winpath"
)

// driveC makes C:\ the installation root: the WSL drive mount is a new directory whose c leads to root.
func driveC(t *testing.T, root string) string {
	t.Helper()
	mnt := t.TempDir()
	if err := os.Symlink(root, mnt+"/c"); err != nil {
		t.Fatal(err)
	}
	old := winpath.Mount
	winpath.Mount = mnt
	t.Cleanup(func() { winpath.Mount = old })
	return mnt
}

// The installation given as a Windows drive path is read as its /mnt/c/… mount, said once on stderr; the verdict
// rows on stdout are what they are for a WSL path (#1498).
func TestMainReadsAWindowsInstallationPath(t *testing.T) { // not parallel: it points the drive mount at a directory
	jar := moduleJar(t, `<dependency name="baja" vendor="Tridium" vendorVersion="4.14"/>`)
	mnt := driveC(t, installation(t, "4.14.0.162"))
	for _, target := range []string{`C:\`, `C:/modules`} {
		code, out, errs := run(jar, target)
		read := mnt + "/c" + strings.TrimPrefix(strings.ReplaceAll(target, `\`, "/"), "C:")
		wantErr := "check-target-version: INFO — " + target + " read as " + read + "\n"
		if code != 0 || !strings.HasPrefix(out, "PASS  target-version  "+jar+" was compiled against Niagara 4.14; ") || errs != wantErr {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want exit 0, a PASS row and %q", target, code, out, errs, wantErr)
		}
	}
}

// A UNC path is left as given and fails as a path that is no installation.
func TestMainLeavesAUNCPathAlone(t *testing.T) {
	jar := moduleJar(t, `<dependency name="baja" vendor="Tridium" vendorVersion="4.14"/>`)
	code, out, errs := run(jar, `\\srv\share\n4`)
	if code != 3 && code != 2 || out != "" || strings.Contains(errs, "INFO") || !strings.Contains(errs, `\\srv\share\n4`) {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, errs)
	}
}
