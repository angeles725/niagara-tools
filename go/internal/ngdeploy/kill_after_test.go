package ngdeploy

import (
	"strings"
	"testing"
)

// A run killed in the copy leaves jars aside in <NIAGARA_HOME>/modules and in the station, which lacks one:
// the first refusal of the next run names both directories and what each is missing (issue 1822, case 7).
func TestARefusalForTheHomeNamesTheStationLeftoverToo(t *testing.T) {
	f := newFixture(t)
	home := withHome(t, f, true)
	f.write(home+"/demo-rt.jar"+asideSuffix, "home-prev-rt")
	f.write(f.deployedJar("rt")+asideSuffix, "prev-rt") // and no demo-rt.jar beside it
	code := f.run()
	for _, want := range []string{
		"[ng-deploy] ERROR build refused: a deploy that did not finish left previous jars aside in " + home + ";",
		"[ng-deploy] ERROR copy refused: a deploy that did not finish left previous jars aside in " + f.modules + ";",
		"[ng-deploy]   demo-rt.jar missing, demo-rt.jar" + asideSuffix + " present",
	} {
		if !strings.Contains(f.err, want) {
			t.Errorf("stderr lacks %q:\n%s", want, f.err)
		}
	}
	if code != ExitEnv || strings.Contains(f.calls(), "gradlew") || f.read(f.deployedJar("rt")+asideSuffix) != "prev-rt" {
		t.Errorf("exit %d, calls %q", code, f.calls())
	}
}

// --mode B replaces only the ux jar, and still looks at the rt jar a killed probe left aside: it is moved
// back, or refused when a jar is beside it, as in a full deploy (case 8).
func TestModeBHandlesAJarAKilledProbeLeft(t *testing.T) {
	f := newFixture(t)
	upgrade(t, f)
	rt := f.deployedJar("rt")
	f.remove(rt)
	f.write(rt+probeSuffix, "old-rt")
	f.want(f.run("--mode", "B"), ExitOK, "err:[ng-deploy] NOTICE: "+rt+probeSuffix+", left by a run", "[ng-deploy] copy ok\n")
	if f.read(rt) != "old-rt" || f.exists(rt+probeSuffix) {
		t.Errorf("the rt jar was not put back: %q", f.err)
	}

	f = newFixture(t)
	upgrade(t, f)
	rt = f.deployedJar("rt")
	f.write(rt+probeSuffix, "another")
	f.want(f.run("--mode", "B"), ExitCopy, "err:"+rt+probeSuffix+", left by a run that was killed while it tested the jar, is there beside demo-rt.jar")
	if f.read(rt) != "old-rt" || f.read(rt+probeSuffix) != "another" || strings.Contains(f.calls(), "gradlew") {
		t.Errorf("calls %q", f.calls())
	}
}
