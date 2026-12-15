package ngdeploy

import (
	"strings"
	"testing"
)

// --verify-live NAME=URL (#1573) is the opt-in post-deploy step: after the closing lines of a deploy that went
// through, it runs build-n4-module-kit/toolbelt/verify-live.sh (here the stub vl.sh) for the module and the jars
// the deploy copied. Without the flag nothing about a deploy changes.

const (
	station  = "Lab=https://lab.invalid"
	unsigned = "demo-rt.jar carries no complete signature, demo-ux.jar carries no complete signature"
)

// vlCall is the line the stub logs for the verify-live run of a default fixture deploy of mode A.
func vlCall(f *fixture, extra string) string {
	return "vl.sh <--module> <demo> <--station> <" + station + "> <--jar> <" + f.builtJar("rt") + "> <--jar> <" +
		f.builtJar("ux") + "> <--module-root> <" + f.src + ">" + extra + "\n"
}

// Rule: without the flag the deploy is what it was: verify-live is never run, and the run ends with the closing lines.
func TestWithoutTheFlagNoVerifyLiveRuns(t *testing.T) {
	f := newFixture(t)
	f.want(f.run("--no-backup"), ExitOK, closing(f, "A", unsigned))
	if strings.Contains(f.calls(), "vl.sh") || strings.Contains(f.out+f.err, "verify-live") {
		t.Errorf("verify-live ran or was named without the flag:\n%s\n%s\n%s", f.calls(), f.out, f.err)
	}
}

// Rule: with the flag it runs once, last: after the closing lines, with the module, the station, the jars and the
// module root; its own output is passed through and a pass is exit 0.
func TestTheFlagRunsVerifyLiveAfterTheClosingLines(t *testing.T) {
	f := newFixture(t)
	code := f.run("--no-backup", "--verify-live", station)
	tail := "verify-live says\n[ng-deploy] verify-live ok\n"
	f.want(code, ExitOK, "[ng-deploy] verify-live: running for demo on "+station+"\n"+tail)
	if !strings.HasSuffix(f.out, tail) || strings.Index(f.out, "undo:") > strings.Index(f.out, "verify-live: running") {
		t.Errorf("verify-live is not the last step, after the closing lines:\n%s", f.out)
	}
	if !strings.Contains(f.calls(), vlCall(f, "")) || strings.Count(f.calls(), "vl.sh") != 1 {
		t.Errorf("calls:\n%swant the line:\n%s", f.calls(), vlCall(f, ""))
	}
}

// Rule: --build-state names the record the receipt goes into (instead of the module root's), VERIFY_LIVE_SPEC the
// spec and VERIFY_LIVE_ARGS more arguments, and the env file may give VERIFY_LIVE too, the flag winning.
func TestTheRecordTheSpecAndTheEnvFile(t *testing.T) {
	f := newFixture(t)
	f.write(f.dir+"/state.md", "")
	f.set("VERIFY_LIVE_SPEC", f.dir+"/spec.json")
	f.set("VERIFY_LIVE_ARGS", `"--insecure-tls --allow-insecure-tls-credentials Lab"`)
	f.set("VERIFY_LIVE", "Env=https://env.invalid")
	f.want(f.run("--no-backup", "--build-state", f.dir+"/state.md"), ExitOK)
	want := "vl.sh <--module> <demo> <--station> <Env=https://env.invalid> <--jar> <" + f.builtJar("rt") + "> <--jar> <" +
		f.builtJar("ux") + "> <--build-state> <" + f.dir + "/state.md> <--spec> <" + f.dir + "/spec.json> " +
		"<--insecure-tls> <--allow-insecure-tls-credentials> <Lab>\n"
	if !strings.Contains(f.calls(), want) {
		t.Errorf("calls:\n%swant the line:\n%s", f.calls(), want)
	}
	f.reset()
	f.want(f.run("--no-backup", "--verify-live", station, "--build-state", f.dir+"/state.md"), ExitOK)
	if !strings.Contains(f.calls(), "<--station> <"+station+">") {
		t.Errorf("the flag did not win over VERIFY_LIVE of the env file:\n%s", f.calls())
	}
}

// Rule: a verify-live that does not pass is exit 56 after the closing lines; the deploy went through and the line says
// what to do. A mode that deploys only the ux jar passes only that jar.
func TestAFailingVerifyLiveIsExit56AfterTheClosingLines(t *testing.T) {
	f := newFixture(t)
	t.Setenv("FAKE_VL_EXIT", "1")
	code := f.run("--no-backup", "--verify-live", station)
	f.want(code, ExitVerifyLive, closing(f, "A", unsigned),
		"err:"+warnNoBackup+"[ng-deploy] ERROR verify-live exited 1 after a deploy that went through: "+
			"the jars are in the station. "+
			"A station that has not restarted still runs the old Java classes: restart it, then run again: "+
			f.dir+"/tools/vl.sh --module demo --station "+station+" --jar "+f.builtJar("rt")+" --jar "+f.builtJar("ux")+
			" --module-root "+f.src+"\n")
	f = newFixture(t)
	f.want(f.run("--no-backup", "--mode", "B", "--verify-live", station), ExitOK)
	want := "vl.sh <--module> <demo> <--station> <" + station + "> <--jar> <" + f.builtJar("ux") +
		"> <--module-root> <" + f.src + ">\n"
	if !strings.Contains(f.calls(), want) {
		t.Errorf("mode B: calls:\n%swant the line:\n%s", f.calls(), want)
	}
}

// Rule: the value is checked before anything runs, and a run that deployed nothing runs no verify-live.
func TestTheValueIsCheckedEarlyAndNothingRunsWithoutADeploy(t *testing.T) {
	for _, bad := range []string{"Lab", "=https://x", "La b=https://x", "Lab="} {
		f := newFixture(t)
		code := f.run("--no-backup", "--verify-live", bad)
		f.want(code, ExitEnv, "err:[ng-deploy] ERROR --verify-live wants NAME=URL (NAME: letters, digits and "+
			"underscores), got: "+bad+"\n")
		if strings.Contains(f.calls(), "gradlew") || strings.Contains(f.calls(), "vl.sh") {
			t.Errorf("%q: something ran:\n%s", bad, f.calls())
		}
	}
	f := newFixture(t)
	f.want(f.run("--no-deploy", "--verify-live", station), ExitOK)
	if strings.Contains(f.calls(), "vl.sh") {
		t.Errorf("verify-live ran after --no-deploy:\n%s", f.calls())
	}
	f = newFixture(t)
	t.Setenv("FAKE_VM_EXIT", "1")
	f.want(f.run("--verify-live", station), ExitVerify)
	if strings.Contains(f.calls(), "vl.sh") {
		t.Errorf("verify-live ran after a deploy that failed:\n%s", f.calls())
	}
}
