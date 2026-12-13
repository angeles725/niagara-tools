package ngdeploy

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/winpath"
)

// mounted points the WSL drive mount at a directory of the fixture, so a C:\ station path has a /mnt/c to land on.
func (f *fixture) mounted() string {
	f.t.Helper()
	mnt := f.dir + "/mnt"
	old := winpath.Mount
	winpath.Mount = mnt
	f.t.Cleanup(func() { winpath.Mount = old })
	return mnt
}

// STATION_MODULES_DIR as a Windows drive path (C:\… or C:/…) is read as its /mnt/c/… mount, said once on stdout, and
// the deploy goes on there (#1498).
func TestAWindowsStationPathIsReadAsItsMount(t *testing.T) {
	for _, form := range []string{`C:\Niagara\Niagara-4.15.6.20\modules`, `C:/Niagara/Niagara-4.15.6.20/modules`} {
		f := newFixture(t)
		mnt := f.mounted()
		station := mnt + "/c/Niagara/Niagara-4.15.6.20/modules"
		f.mkdir(station)
		f.set("STATION_MODULES_DIR", "'"+form+"'")
		f.want(f.run("--no-backup"), ExitOK)
		info := "[ng-deploy] INFO STATION_MODULES_DIR " + form + " read as " + station + "\n"
		if strings.Count(f.out, "INFO STATION_MODULES_DIR") != 1 || !strings.Contains(f.out, info) {
			t.Errorf("%s: want exactly one line %q in\n%s", form, info, f.out)
		}
		if f.read(station+"/demo-rt.jar") != "rtjar" || f.read(station+"/demo-ux.jar") != "uxjar" {
			t.Errorf("%s: the jars did not land in %s", form, station)
		}
	}
}

// The converted path must exist: it is named in the refusal, after the INFO line.
func TestAWindowsStationPathThatIsNotThereIsRefusedByItsMount(t *testing.T) {
	f := newFixture(t)
	mnt := f.mounted()
	f.set("STATION_MODULES_DIR", `'C:\Niagara\modules'`)
	code := f.run()
	if code != ExitEnv || f.err != "[ng-deploy] ERROR STATION_MODULES_DIR path not found: "+mnt+"/c/Niagara/modules\n" || f.calls() != "" {
		t.Errorf("exit %d, stderr %q, calls %q", code, f.err, f.calls())
	}
	if !strings.Contains(f.out, "INFO STATION_MODULES_DIR C:\\Niagara\\modules read as "+mnt+"/c/Niagara/modules") {
		t.Errorf("no INFO line in %q", f.out)
	}
}

// Unchanged: a WSL path prints no INFO line, and a UNC path is still refused with the backslash message.
func TestAWSLStationPathSaysNothingAndUNCIsRefused(t *testing.T) {
	f := newFixture(t)
	f.want(f.run("--no-backup", "--no-deploy"), ExitOK)
	if strings.Contains(f.out, "INFO STATION_MODULES_DIR") {
		t.Errorf("an INFO line for a WSL path: %q", f.out)
	}
	f.set("STATION_MODULES_DIR", `'\\srv\share\modules'`)
	if code := f.run(); code != ExitEnv || !strings.Contains(f.err, "STATION_MODULES_DIR must use WSL /mnt/c/... paths, not Windows-style backslashes") {
		t.Errorf("exit %d stderr %q", code, f.err)
	}
}
