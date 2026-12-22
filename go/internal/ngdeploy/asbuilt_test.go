package ngdeploy

import (
	"strings"
	"testing"
)

// rewrite makes the stub of a command write over a jar of build/libs, as another run of the module does.
func (f *fixture) rewrite(stubName, profile string) {
	f.write(f.dir+"/do/"+stubName, "printf other > '"+f.builtJar(profile)+"'\n"+stubDo[stubName])
}

// notBuilt is the line that refuses a jar whose bytes are not the ones the build left.
func notBuilt(f *fixture, profile string) string {
	return "[ng-deploy] ERROR copy refused: demo-" + profile + ".jar is not the jar this run built (" + f.builtJar(profile) +
		" changed, or cannot be read, since the build); nothing was copied to the station\n"
}

// A jar rewritten while the gate runs, by a second run of the module or anything else, was not judged by the
// gate: it is refused before the backup and the copy (issue 1822, cases 1 and 2).
func TestAJarRewrittenWhileTheGateRunsIsNotInstalled(t *testing.T) {
	f := newFixture(t)
	upgrade(t, f)
	f.rewrite("vm.sh", "rt")
	code := f.run()
	if code != ExitCopy || !strings.HasSuffix(f.err, notBuilt(f, "rt")) || strings.Contains(f.out, "copy ok") || f.exists(f.src+"/_backups") {
		t.Errorf("exit %d, stderr %q, stdout:\n%s", code, f.err, f.out)
	}
	f.station("old-rt", "old-ux", 0o640)
}

// A jar rewritten after that check, here while tar writes the backup, is caught on the staged copy: nothing
// of the station is moved.
func TestAJarRewrittenBeforeItIsStagedIsNotInstalled(t *testing.T) {
	f := newFixture(t)
	upgrade(t, f)
	f.rewrite("tar", "ux")
	code := f.run()
	if code != ExitCopy || !strings.HasSuffix(f.err, notBuilt(f, "ux")) || strings.Contains(f.out, "copy ok") {
		t.Errorf("exit %d, stderr %q", code, f.err)
	}
	f.station("old-rt", "old-ux", 0o640)
}

// In <NIAGARA_HOME>/modules the build installed the jars: the refused run takes them out again, the one of a
// jar the directory did not have included.
func TestARefusedRewriteLeavesTheHomeAsItWas(t *testing.T) {
	f := newFixture(t)
	modules := sameDir(t, f)
	f.remove(modules + "/demo-ux.jar")
	t.Setenv("FAKE_OLD_VERSION", "1.0")
	t.Setenv("FAKE_NEW_VERSION", "1.1")
	before := tree(t, modules)
	f.write(f.dir+"/do/gradlew", "cp '"+f.builtJar("rt")+"' '"+modules+"/demo-rt.jar'\ncp '"+f.builtJar("ux")+"' '"+modules+"/demo-ux.jar'\n")
	f.rewrite("vm.sh", "rt")
	code := f.run("--no-backup")
	if code != ExitCopy || !strings.Contains(f.err, notBuilt(f, "rt")) || tree(t, modules) != before {
		t.Errorf("exit %d, stderr %q, the directory holds:\n%s", code, f.err, tree(t, modules))
	}
}

// gradle builds the module root of the directory it runs in, while the jars installed are the ones beside
// GRADLEW_PATH: when the two differ the run is refused before anything runs (issue 1822, case 3).
func TestAGradlewOfAnotherModuleRootIsRefusedAtTheStart(t *testing.T) {
	for _, settings := range []string{"settings.gradle.kts", "settings.gradle"} {
		f := newFixture(t)
		upgrade(t, f)
		f.write(f.work+"/"+settings, "")
		f.mkdir(f.work + "/sub")
		t.Chdir(f.work + "/sub")
		code := f.run()
		want := "[ng-deploy] ERROR GRADLEW_PATH is " + f.src + "/gradlew, but gradle builds the module root of this directory, " + f.work +
			": the jars beside GRADLEW_PATH would not be the ones built; run from " + f.src + ", or set GRADLEW_PATH to the gradlew of " + f.work + "\n"
		if code != ExitEnv || f.err != want || f.calls() != "" {
			t.Errorf("%s: exit %d, stderr %q, calls %q", settings, code, f.err, f.calls())
		}
		f.station("old-rt", "old-ux", 0o640)
	}
}

// PRESERVE: from any directory of the module root of GRADLEW_PATH the deploy goes on.
func TestADeployFromInsideItsModuleRootGoesOn(t *testing.T) {
	f := newFixture(t)
	upgrade(t, f)
	f.write(f.src+"/settings.gradle.kts", "")
	t.Chdir(f.src + "/demo")
	f.want(f.run("--no-backup"), ExitOK, "[ng-deploy] copy ok\n")
}
