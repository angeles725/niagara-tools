package ngdeploy

import (
	"path/filepath"
	"strings"
	"testing"
)

// _backups/ is the module root's (the directory of GRADLEW_PATH, where .gitignore lists it), not whatever
// directory the deploy was run from; the step prints the absolute path, so a run from another directory
// neither scatters backups nor purges the wrong ones.
func TestBackupsAreAnchoredToTheModuleRootAndPrintedAbsolute(t *testing.T) {
	f := newFixture(t)
	f.deployed()
	f.want(f.run("--no-deploy"), ExitOK, "[ng-deploy] backup: "+f.src+"/_backups/demo-pre-", "[ng-deploy] backup ok: "+f.src+"/_backups/demo-pre-")
	if want := "tar <-czf> <" + f.src + "/_backups/demo-pre-"; !strings.Contains(f.calls(), want) {
		t.Errorf("tar call: %s", f.calls())
	}
	if f.exists(f.work + "/_backups") {
		t.Error("a _backups directory was made in the working directory")
	}
	if made, _ := filepath.Glob(f.src + "/_backups/mkdir*"); made != nil || !f.exists(f.src+"/_backups") {
		t.Errorf("the module root has no _backups directory: %v", made)
	}
}

// A GRADLEW_PATH given relative to the working directory names the same module root, spelled out.
func TestBackupsOfARelativeGradlewPathAreAbsoluteToo(t *testing.T) {
	f := newFixture(t)
	f.deployed()
	f.set("GRADLEW_PATH", "../src/gradlew")
	f.want(f.run("--no-deploy"), ExitOK, "[ng-deploy] backup: "+f.src+"/_backups/demo-pre-")
}

// The purge looks where the backups are written: the older ones of the module root go, the ones another
// directory holds stay.
func TestThePurgeKeepsToTheModuleRootsBackups(t *testing.T) {
	f := newFixture(t)
	f.deployed()
	for day := 1; day <= 4; day++ {
		f.write(f.src+"/_backups/demo-pre-2026010"+string(rune('0'+day))+"-000000.tar.gz", "")
	}
	f.write(f.work+"/_backups/demo-pre-20260101-000000.tar.gz", "")
	f.want(f.run("--no-deploy", "--keep", "2"), ExitOK)
	if kept, _ := filepath.Glob(f.src + "/_backups/demo-pre-*"); len(kept) != 2 || !f.exists(f.work+"/_backups/demo-pre-20260101-000000.tar.gz") {
		t.Errorf("kept %v", kept)
	}
}
