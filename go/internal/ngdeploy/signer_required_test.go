package ngdeploy

import (
	"strings"
	"testing"
)

const signerRefused = "[ng-deploy] ERROR refused: no signer is expected for the verify-module gate, so any signature would pass: "

const signerRecordHow = ". Nothing was built or copied. Record the expected signer once (expected_signer: <alias> in the " +
	"module's BUILD-STATE.md envelope, or in the [<target>] block of .build-targets, or niagaraSigningAlias=<alias> in " +
	"gradle.properties), or give --accept-any-signer to deploy with any signature accepted\n"

// A deploy with no configured alias, no recorded expected_signer and no jar that names one signer (a first
// deploy, a station on the development key, two signers, a damaged jar) is refused before the build: it used
// to go on with a WARN and a gate that accepted any signature (trust on first use, unwritten).
func TestADeployWithNoSignerToExpectIsRefusedBeforeTheBuild(t *testing.T) {
	for _, tc := range []struct {
		name    string
		arrange func(f *fixture)
		why     string
	}{
		{"no jar anywhere", func(*fixture) {}, strings.TrimSuffix(strings.TrimPrefix(noSignerWarn, "[ng-deploy] WARN "), "\n")},
		{"the station's jar carries the development signer", func(f *fixture) {
			f.zipJar(f.deployedJar("rt"), signedBy("NIAGARA4"))
		}, strings.TrimSuffix(strings.TrimPrefix(devSignerWarn, "[ng-deploy] WARN "), "\n")},
		{"the station's jars carry two signers", func(f *fixture) {
			f.zipJar(f.deployedJar("rt"), signedBy("ACMESIGN"))
			f.zipJar(f.deployedJar("ux"), signedBy("OTHER"))
		}, strings.TrimSuffix(strings.TrimPrefix(noSignerWarn, "[ng-deploy] WARN "), "\n")},
	} {
		f := newFixture(t)
		f.remove(f.src + "/gradle.properties")
		tc.arrange(f)
		before := f.read(f.deployedJar("rt"))
		code := f.run("--no-backup")
		if want := warnNoBackup + signerRefused + tc.why + signerRecordHow; code != ExitEnv || f.err != want {
			t.Errorf("%s: exit %d, stderr %q\nwant %q", tc.name, code, f.err, want)
		}
		if strings.Contains(f.calls(), "gradlew") || strings.Contains(f.out, "copy ok") || f.read(f.deployedJar("rt")) != before {
			t.Errorf("%s: the run went on:\n%s%s", tc.name, f.out, f.calls())
		}
	}
}

// --accept-any-signer is the explicit confirmation: the run goes on as it did, with its WARN after the gate.
func TestAcceptAnySignerDeploysWithTheWarning(t *testing.T) {
	f := newFixture(t)
	f.remove(f.src + "/gradle.properties")
	f.want(f.run("--no-backup", "--accept-any-signer"), ExitOK, "[ng-deploy] gate ok\n", "[ng-deploy] copy ok\n")
	if f.err != warnNoBackup+noSignerWarn || strings.Contains(f.calls(), "--expected-signer") {
		t.Errorf("stderr %q, calls:\n%s", f.err, f.calls())
	}
}

// A run that needs no signer is not refused: a configured alias, a signed station jar, no gate (--no-gate, mode B).
func TestASignerToExpectOrNoGateIsNotRefused(t *testing.T) {
	f := newFixture(t)
	f.remove(f.src + "/gradle.properties")
	f.want(f.run("--no-backup", "--no-gate"), ExitOK, "[ng-deploy] copy ok\n")
	f = newFixture(t)
	f.remove(f.src + "/gradle.properties")
	f.want(f.run("--no-backup", "--mode", "B"), ExitOK, "[ng-deploy] copy ok\n")
	f = newFixture(t)
	f.remove(f.src + "/gradle.properties")
	f.zipJar(f.deployedJar("rt"), signedBy("ACMESIGN"))
	t.Setenv("FAKE_OLD_VERSION", "1.0")
	t.Setenv("FAKE_NEW_VERSION", "1.1")
	f.want(f.run("--no-backup"), ExitOK, "[ng-deploy] copy ok\n")
}

// The env file may not confirm it for the command line: the same refusal as NO_GATE=1.
func TestAcceptAnySignerInTheEnvFileIsRefused(t *testing.T) {
	f := newFixture(t)
	f.remove(f.src + "/gradle.properties")
	f.set("ACCEPT_ANY_SIGNER", "1")
	code := f.run("--no-backup")
	if want := "ACCEPT_ANY_SIGNER would switch the signer check off, which an env file may not do: give --accept-any-signer on the command line\n"; code != ExitEnv || !strings.Contains(f.err, want) {
		t.Errorf("exit %d, stderr %q", code, f.err)
	}
	f.want(f.run("--no-backup", "--accept-any-signer"), ExitOK)
}
