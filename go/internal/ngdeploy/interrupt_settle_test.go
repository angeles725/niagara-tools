package ngdeploy

import (
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// signalAfterBuildEnded delivers sig to this process 150 ms after the stub gradlew has been started, long after the
// stub ended: the run sees the build end with 128 + the signal before the watch has the signal (#1617). The test
// asks for the signal too, so that one arriving after a run that did not wait for it does not end the test binary.
func signalAfterBuildEnded(t *testing.T, f *fixture, sig syscall.Signal) {
	t.Helper()
	own := make(chan os.Signal, 1)
	signal.Notify(own, sig)
	sent := make(chan struct{})
	t.Cleanup(func() { <-sent; <-own; signal.Stop(own) })
	go func() {
		defer close(sent)
		for !strings.Contains(f.read(f.dir+"/calls.log"), "gradlew <") {
			time.Sleep(time.Millisecond)
		}
		time.Sleep(150 * time.Millisecond)
		if err := syscall.Kill(os.Getpid(), sig); err != nil {
			t.Error(err)
		}
	}()
}

// A build that ends with 128 + SIGINT or SIGTERM is waited out for the signal: it reaches the run through the
// runtime after the build has ended, and the run still puts the jars of <NIAGARA_HOME>/modules back and ends with
// 128 + the signal, not with the exit code of a failed build (#1617).
func TestABuildEndedBySignalWaitsForTheSignalAndExitsWithItsCode(t *testing.T) {
	for _, tc := range []struct {
		sig  syscall.Signal
		name string
	}{{syscall.SIGINT, "SIGINT"}, {syscall.SIGTERM, "SIGTERM"}} {
		f := newFixture(t)
		modules := withHome(t, f, true)
		before := tree(t, modules)
		f.write(f.dir+"/do/gradlew", installing(f.dir+"/home", "exit "+strconv.Itoa(128+int(tc.sig)), "rt", "ux"))
		signalAfterBuildEnded(t, f, tc.sig)
		code := f.run("--no-backup")
		want := warnNoBackup + "[ng-deploy] ERROR build failed (gradlew exited non-zero)\n[ng-deploy] ERROR interrupted (" + tc.name + ") before the copy; nothing was copied to the station\n" + strings.ReplaceAll(homeRestored, "{modules}", modules)
		if code != 128+int(tc.sig) || f.err != want || f.exists(f.deployedJar("rt")) || tree(t, modules) != before {
			t.Errorf("%s after the build ended: exit %d, stderr:\n%s", tc.name, code, f.err)
		}
	}
}

// A build that ends with 128 + SIGINT on its own, with no signal sent to the run, is a failed build (exit 30)
// once the wait for a signal (signalSettle) is over; the jars are put back all the same.
func TestABuildThatExits130WithoutASignalIsAFailedBuild(t *testing.T) {
	f := newFixture(t)
	modules := withHome(t, f, true)
	before := tree(t, modules)
	f.write(f.dir+"/do/gradlew", installing(f.dir+"/home", "exit 130", "rt", "ux"))
	code := f.run("--no-backup")
	if code != ExitBuild || !strings.Contains(f.err, "build failed (gradlew exited non-zero)") || strings.Contains(f.err, "interrupted") || tree(t, modules) != before {
		t.Errorf("exit %d, stderr:\n%s", code, f.err)
	}
}
