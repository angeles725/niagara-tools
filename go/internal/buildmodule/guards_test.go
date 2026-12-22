package buildmodule

// Guards of the deployed-jar snapshot and restore (#1802).

import (
	"os"
	"path/filepath"
	"testing"
)

// Without a backup of the deployed jar the build stops before gradle replaces it.
func TestADeployedJarThatCannotBeBackedUpStopsTheBuild(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads every file")
	}
	f := newFixture(t)
	f.signs()
	f.jar(f.deployed("rt"), "1.0.0", "old")
	before := f.read(f.deployed("rt"))
	f.jar(f.built("rt"), "1.0.1", "new")
	f.does("gradlew", `cp -f "`+f.built("rt")+`" "`+f.deployed("rt")+`"`)
	if err := os.Chmod(f.deployed("rt"), 0o200); err != nil { // gradle could still write it
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(f.deployed("rt"), 0o644) })
	f.wants("no backup", f.build(), ExitFault, "build.sh: cannot keep the pre-build jar: ", f.deployed("rt")+": Permission denied")
	if f.call("gradlew") != "" {
		t.Errorf("gradle ran:\n%s", f.calls())
	}
	if err := os.Chmod(f.deployed("rt"), 0o644); err != nil {
		t.Fatal(err)
	}
	if f.read(f.deployed("rt")) != before {
		t.Errorf("the deployed jar changed")
	}
	if left, _ := os.ReadDir(f.env["TMPDIR"]); len(left) != 0 {
		t.Errorf("left in TMPDIR: %v", left)
	}
}

// What was at modules/<jar> before the build held no jar, so a jar that fails the gate does not stay there.
func TestAFailedJarThatReplacedANonFileEntryIsRemoved(t *testing.T) {
	f := newFixture(t)
	f.signs()
	f.mkdir(f.deployed("rt"))
	f.jar(f.built("rt"), "1.0.1", "new")
	f.does("gradlew", `rmdir "`+f.deployed("rt")+`" && cp "`+f.built("rt")+`" "`+f.deployed("rt")+`"`)
	f.does(gateScript, "exit 1")
	f.wants("gate FAIL", f.build(), ExitGate, "Removed the newly-installed Foo-rt.jar")
	if _, err := os.Lstat(f.deployed("rt")); !os.IsNotExist(err) {
		t.Errorf("the jar that failed the gate is still in modules/ (%v)", err)
	}
}

// A restore that cannot be completed leaves no temporary file in modules/.
func TestAFailedRestoreLeavesNoTemporaryFile(t *testing.T) {
	f := newFixture(t)
	f.signs()
	f.jar(f.deployed("rt"), "1.0.0", "old")
	f.jar(f.built("rt"), "1.0.1", "new")
	// A directory that is not empty cannot be renamed over.
	f.does("gradlew", `rm "`+f.deployed("rt")+`" && mkdir "`+f.deployed("rt")+`" && cp "`+f.built("rt")+`" "`+f.deployed("rt")+`/in"`)
	f.does(gateScript, "exit 1")
	f.wants("restore fails", f.build(), ExitGate, "FAILED TO RESTORE the previously-deployed Foo-rt.jar")
	if left, _ := filepath.Glob(f.home + "/modules/.restore-*"); len(left) != 0 {
		t.Errorf("left in modules/: %v", left)
	}
}
