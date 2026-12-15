package ngdeploy

import (
	"strings"
	"testing"
)

const olderCommit = "0123456789abcdef0123456789abcdef01234567"

// A backup is what the station ran before the deploy, and the deploy then replaces .last-deploy-sha and the
// line of --target in .deploy-targets: the backup step says what they held, so that a rollback of the jars can put
// them back (usage.txt § Backups). It says nothing for a record that is not there or not a commit.
func TestABackupSaysWhatTheRecordsHeldBeforeTheDeploy(t *testing.T) {
	f := newFixture(t)
	upgrade(t, f)
	f.write(f.work+"/.last-deploy-sha", olderCommit+"\n")
	f.write(f.targets(), "# stations\nst2 demo@3.0=cafe0123cafe0123\n"+oldCommitLine+"\n")
	f.want(f.run("--mode", "C", "--target", "st1"), ExitOK)
	want := "[ng-deploy] backup ok: _backups/demo-pre-TS.tar.gz\n" +
		"[ng-deploy] backup record: .last-deploy-sha held " + olderCommit + " before this deploy " +
		"(roll back with the jars: echo " + olderCommit + " > .last-deploy-sha, in the directory the deploy ran from)\n" +
		"[ng-deploy] backup record: " + f.targets() + " held the line \"" + oldCommitLine + "\" for target st1 before this deploy " +
		"(roll back with the jars: put that line back in the place of the st1 demo line)\n"
	if !strings.Contains(stamp(f.out), want) {
		t.Errorf("stdout:\n%s", f.out)
	}
}

func TestABackupSaysNothingOfARecordThatIsNotThere(t *testing.T) {
	for name, arrange := range map[string]func(f *fixture){
		"no record at all":                        func(*fixture) {},
		"a .last-deploy-sha that names no commit": func(f *fixture) { f.write(f.work+"/.last-deploy-sha", "not a commit\n") },
		"no line for the target":                  func(f *fixture) { f.write(f.targets(), "st2 demo@3.0=cafe0123cafe0123\n") },
	} {
		f := newFixture(t)
		upgrade(t, f)
		arrange(f)
		f.want(f.run("--mode", "C", "--target", "st1"), ExitOK, "backup ok: ")
		if strings.Contains(f.out, "backup record") {
			t.Errorf("%s: stdout:\n%s", name, f.out)
		}
	}
	f := newFixture(t) // a run that deploys nothing replaces no record
	f.deployed()
	f.write(f.work+"/.last-deploy-sha", olderCommit+"\n")
	f.want(f.run("--no-deploy"), ExitOK, "backup ok: ")
	if strings.Contains(f.out, "backup record") {
		t.Errorf("--no-deploy: stdout:\n%s", f.out)
	}
}
