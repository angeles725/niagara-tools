package ngdeploy

import "testing"

const (
	leakInclude = `<types><type name="A" class="com.x.BDemo"/><type name="DemoTest" class="com.x.test.BDemoTest"/></types>`
	leakSource  = "package com.x.test;\n@NiagaraType\npublic class BDemoTest {}\n"
)

// A test type in the production module-include.xml of a part of the mode is exit 10 before the backup, slotomatic
// and gradlew: no stub runs, the station is untouched, and the line names the type and the git command that
// reverts the file (#1492).
func TestATestTypeInTheProductionIncludeFailsBeforeAnyCommand(t *testing.T) {
	f := newFixture(t)
	f.deployed()
	inc := f.src + "/demo/demo-rt/module-include.xml"
	f.write(inc, leakInclude)
	f.write(f.src+"/demo/demo-rt/srcTest/com/x/test/BDemoTest.java", leakSource)
	code := f.run()
	f.want(code, ExitEnv,
		"err:[ng-deploy] ERROR a test type is registered in a production module-include.xml; nothing was backed up, built or copied:",
		"err:com.x.test.BDemoTest: test type in the production module-include.xml",
		"err:git checkout -- "+inc)
	if f.calls() != "" {
		t.Errorf("a command ran:\n%s", f.calls())
	}
	if f.read(f.deployedJar("rt")) != "old-rt" || f.read(f.deployedJar("ux")) != "old-ux" {
		t.Error("the station jars changed")
	}
	if f.read(inc) != leakInclude {
		t.Error("module-include.xml was rewritten")
	}
}

// Only the parts of the mode are read: a leak in -rt does not stop a mode B (ux only) deploy.
func TestALeakOutsideTheModeIsNotRefused(t *testing.T) {
	f := newFixture(t)
	f.write(f.src+"/demo/demo-rt/module-include.xml", leakInclude)
	f.write(f.src+"/demo/demo-rt/srcTest/com/x/test/BDemoTest.java", leakSource)
	f.want(f.run("--no-backup", "--no-deploy", "--mode", "B"), ExitOK, "build ok")
}

// Unchanged: a clean include builds.
func TestACleanIncludeDeploysAsBefore(t *testing.T) {
	f := newFixture(t)
	f.write(f.src+"/demo/demo-rt/module-include.xml", `<types><type name="A" class="com.x.BDemo"/></types>`)
	f.write(f.src+"/demo/demo-rt/srcTest/com/x/test/BDemoTest.java", leakSource)
	f.want(f.run("--no-backup", "--no-deploy"), ExitOK, "build ok")
}
