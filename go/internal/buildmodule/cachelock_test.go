package buildmodule

import (
	"strings"
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// A gradle that prints the cache-lock or the damaged-checksum message of a killed build gives the classified
// exit ExitCacheLocked (#1494), names the path, and gives the two recovery commands: gradlew --stop, then
// delete the single named file, never the cache. The generic "gradle failed" advice is not printed.
func TestAGradleCacheLeftByAKilledBuildIsClassified(t *testing.T) {
	cases := []struct{ name, gradlew, path string }{
		{"a lock", `echo "Timeout waiting to lock file hash cache (/home/u/.gradle/caches/8.5/fileHashes). It is currently in use by another Gradle instance." >&2; exit 1`,
			"/home/u/.gradle/caches/8.5/fileHashes"},
		{"a damaged checksum file", `echo "Could not read checksums from /home/u/.gradle/caches/modules-2/files-2.1/x/y.sha1" >&2; exit 1`,
			"/home/u/.gradle/caches/modules-2/files-2.1/x/y.sha1"},
		{"workspace metadata", `echo "Could not read workspace metadata from /home/u/.gradle/caches/8.5/transforms/abc/metadata.bin" >&2; exit 1`,
			"/home/u/.gradle/caches/8.5/transforms/abc/metadata.bin"},
		{"a lock with no path", `echo "Timeout waiting to lock journal cache. It is currently in use by another Gradle instance." >&2; exit 1`,
			"/home/test/.gradle/caches"},
	}
	for _, c := range cases {
		f := newFixture(t)
		f.env["GRADLE_USER_HOME"] = "/home/test/.gradle"
		f.does("gradlew", c.gradlew)
		f.wants(c.name, f.build(), ExitCacheLocked, "build.sh: gradle's cache is locked or damaged", c.path,
			"gradlew --stop", "never the cache", "wsl-build-gotchas.md")
		if strings.Contains(f.err, "build.sh: gradle failed") {
			t.Errorf("%s: the generic failure advice is printed: %s", c.name, f.err)
		}
		if f.call(gateScript) != "" {
			t.Errorf("%s: the gate ran", c.name)
		}
	}
}

// A gradle failure whose message only looks like a cache problem stays the generic failure.
func TestAnOrdinaryTimeoutIsNotACacheLock(t *testing.T) {
	f := newFixture(t)
	f.does("gradlew", `echo "Timeout waiting to connect to the Gradle daemon" >&2; exit 1`)
	f.wants("timeout", f.build(), ExitGradle, "build.sh: gradle failed")
}

// The wait between the passed-on signal and the SIGKILL is longer than 10 s (#1494): a gradle needs time to end
// its cache writes, and a kill during one is what leaves the lock. $BUILD_N4_GRADLE_STOP_WAIT (seconds) sets it.
func TestTheGradleStopWaitIsLongerThanTenSecondsAndCanBeSet(t *testing.T) {
	if gradleStopWait <= 10*time.Second {
		t.Errorf("gradleStopWait = %v, want more than 10s", gradleStopWait)
	}
	b := &build{}
	if got := b.stopWait(); got != gradleStopWait {
		t.Errorf("default stop wait %v, want %v", got, gradleStopWait)
	}
	for env, want := range map[string]time.Duration{"90": 90 * time.Second, "0": 0, "": gradleStopWait, "x": gradleStopWait, "-3": gradleStopWait} {
		f := newFixture(t)
		f.env["BUILD_N4_GRADLE_STOP_WAIT"] = env
		b := &build{s: cli.Stdio{Getenv: func(k string) string { return f.env[k] }}}
		if got := b.stopWait(); got != want {
			t.Errorf("BUILD_N4_GRADLE_STOP_WAIT=%q: %v, want %v", env, got, want)
		}
	}
}
