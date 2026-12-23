package ngdeploy

import (
	"os"
	"strings"
	"syscall"
	"testing"
)

// Extracting a backup deletes nothing: the run names the jars the station did not hold, which a rollback
// deletes (issue 1822, case 11).
func TestABackupNamesTheJarsTheStationDidNotHold(t *testing.T) {
	f := newFixture(t)
	upgrade(t, f)
	f.remove(f.deployedJar("ux"))
	f.want(f.run(), ExitOK, "[ng-deploy] backup record: "+f.modules+" did not hold demo-ux.jar before this deploy "+
		"(roll back with the jars: delete what this deploy added, extracting the archive leaves it there)\n")
}

// A write that fails, as on a full disk, leaves the record as it was, not empty (case 13).
func TestAFailedRecordWriteKeepsTheRecord(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile(lastDeployFile, []byte(olderCommit+"\n"), recordMode); err != nil {
		t.Fatal(err)
	}
	var limit syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: 0, Max: limit.Max}); err != nil {
		t.Fatal(err)
	}
	_, failed := writeRecord(strings.Repeat("a", 40))
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(lastDeployFile); failed == nil || string(got) != olderCommit+"\n" {
		t.Errorf("error %v, record %q", failed, got)
	}
}

// A module root that takes no _backups gets an ERROR line, not mkdir's words alone (case 14).
func TestABackupDirectoryThatCannotBeMadeIsAnErrorLine(t *testing.T) {
	f := newFixture(t)
	f.deployed()
	f.write(f.src+"/_backups", "a file in the way")
	code := f.run("--no-deploy")
	if code != ExitFault || !strings.Contains(stamp(f.err), "[ng-deploy] ERROR backup failed: _backups/demo-pre-TS.tar.gz\n") {
		t.Errorf("exit %d, stderr %q", code, f.err)
	}
}
