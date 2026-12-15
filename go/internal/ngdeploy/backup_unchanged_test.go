package ngdeploy

import (
	"path/filepath"
	"strings"
	"testing"
)

// A repeat of a deploy whose jars the station already holds, byte for byte, replaces nothing: it writes no
// archive, so the KEEP_N newest backups (the pre-change one among them) are not pushed out by copies of one state.
func TestBackupIsSkippedWhenTheStationHoldsTheBuiltBytes(t *testing.T) {
	for _, flag := range [][]string{{"--keep", "3"}, {"--full-backup"}} {
		f := newFixture(t)
		dir := oldBackups(f)
		f.write(f.deployedJar("rt"), "rtjar")
		f.write(f.deployedJar("ux"), "uxjar")
		f.want(f.run(append([]string{"--no-deploy"}, flag...)...), ExitOK, "[ng-deploy] backup skipped: "+f.modules+" holds the jars of this build "+
			"byte for byte (demo-rt.jar demo-ux.jar); the earlier backups are kept\n")
		kept, _ := filepath.Glob(dir + "/*")
		if len(kept) != 6 || strings.Contains(f.calls(), "tar") || strings.Contains(f.out, "backup ok") || f.err != "" {
			t.Errorf("%v: %d files in _backups, stderr %q, calls:\n%s", flag, len(kept), f.err, f.calls())
		}
	}
}

// One jar that differs, or one the station lacks, is a change: the backup is written as before.
func TestBackupIsWrittenWhenOneJarDiffersOrIsMissing(t *testing.T) {
	f := newFixture(t)
	f.write(f.deployedJar("rt"), "rtjar")
	f.write(f.deployedJar("ux"), "old-ux")
	f.want(f.run("--no-deploy"), ExitOK, "[ng-deploy] backup ok: ")
	f = newFixture(t)
	f.write(f.deployedJar("rt"), "rtjar")
	f.want(f.run("--no-deploy"), ExitOK, "[ng-deploy] backup ok: ")
}
