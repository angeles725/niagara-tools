package ngdeploy

import (
	"strings"
	"testing"
)

// The target-version precheck says when it does not compare: a station directory that is <NIAGARA_HOME>/modules
// is the installation the jars were built against, so it checks nothing, and one NOTICE says that (it used to
// pass in silence). --no-deploy deploys nothing and says nothing.
func TestTheTargetVersionCheckSaysWhenItDoesNotCompare(t *testing.T) {
	f := newFixture(t)
	sameDir(t, f)
	t.Setenv("FAKE_OLD_VERSION", "1.0")
	t.Setenv("FAKE_NEW_VERSION", "1.1")
	f.want(f.run("--no-backup"), ExitOK, "[ng-deploy] NOTICE: STATION_MODULES_DIR is <NIAGARA_HOME>/modules, the "+
		"installation the jars were built against: the Niagara version of the target is not compared with them\n")
	if strings.Contains(f.out, "target-version ok") {
		t.Errorf("stdout:\n%s", f.out)
	}
	f = newFixture(t)
	f.want(f.run("--no-backup", "--no-deploy"), ExitOK)
	if strings.Contains(f.out, "not compared") {
		t.Errorf("--no-deploy: stdout:\n%s", f.out)
	}
}
