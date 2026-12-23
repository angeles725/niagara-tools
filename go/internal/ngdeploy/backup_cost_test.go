package ngdeploy

import (
	"path/filepath"
	"strings"
	"testing"
)

// backups lists what _backups of the fixture holds for the module.
func (f *fixture) backups() []string {
	names, _ := filepath.Glob(f.src + "/_backups/demo-pre-*")
	return names
}

// What the copy refuses in the station is refused before the backup: a retry over a jar left aside writes
// no archive and purges none (issue 1822, case 4).
func TestAStationRefusalComesBeforeTheBackup(t *testing.T) {
	for name, arrange := range map[string]func(f *fixture){
		"a jar left aside":           func(f *fixture) { f.write(f.deployedJar("ux")+asideSuffix, "prev-ux") },
		"a directory under the name": func(f *fixture) { f.remove(f.deployedJar("ux")); f.write(f.deployedJar("ux")+"/x", "x") },
	} {
		f := newFixture(t)
		upgrade(t, f)
		oldBackups(f)
		arrange(f)
		code := f.run("--keep", "1")
		if code != ExitCopy || len(f.backups()) != 5 || strings.Contains(f.calls(), "tar") {
			t.Errorf("%s: exit %d, stderr %q, backups %v", name, code, f.err, f.backups())
		}
	}
}

// Old backups are purged only by a deploy that went through: a build-only run and a copy that fails keep
// every one (case 5).
func TestOnlyADeployThatWentThroughPurges(t *testing.T) {
	for name, tc := range map[string]struct {
		args []string
		fail bool
		code int
		left int // of the five old backups and the one the run writes
	}{
		"build only":      {[]string{"--no-deploy"}, false, ExitOK, 6},
		"the copy failed": {nil, true, ExitCopy, 6},
		"a deploy":        {nil, false, ExitOK, 1},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			upgrade(t, f)
			oldBackups(f)
			if tc.fail {
				failRename(t, renameInUX)
			}
			code := f.run(append([]string{"--keep", "1"}, tc.args...)...)
			if code != tc.code || len(f.backups()) != tc.left {
				t.Errorf("exit %d, stderr %q, backups %v", code, f.err, f.backups())
			}
		})
	}
}

// The archive is written under another name and renamed when it is complete, so a run killed during tar
// leaves nothing that counts as a backup (case 12).
func TestAnArchiveTakesItsNameOnlyWhenComplete(t *testing.T) {
	f := newFixture(t)
	upgrade(t, f)
	f.write(f.dir+"/do/tar", stubDo["tar"]+"\necho '"+f.src+"'/_backups/demo-pre-*.tar.gz > '"+f.dir+"/during'\n")
	f.want(f.run(), ExitOK, "[ng-deploy] copy ok\n")
	if during := f.read(f.dir + "/during"); !strings.Contains(during, "demo-pre-*.tar.gz") {
		t.Errorf("while tar ran, a backup name was already there: %s", during)
	}
	if all := f.backups(); len(all) != 1 || !strings.HasSuffix(all[0], backupSuffix) || !f.exists(backupWritten(f.out)) {
		t.Errorf("backups %v, stdout %q", all, f.out)
	}
}
