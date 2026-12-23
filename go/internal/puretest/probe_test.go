package puretest

import (
	"strconv"
	"strings"
	"testing"
)

// probes is how many times the fake javac was asked its version.
func (f *fixture) probes() int {
	return strings.Count(f.call("javac-probe"), "\n")
}

// probeJavac installs a fake javac (javacScript) on PATH.
func (f *fixture) probeJavac(banner string, probeExit int, swap string) {
	f.t.Helper()
	f.write("bin/javac", f.javacScript(banner, probeExit, swap))
}

// javacScript is a fake javac whose -version prints banner on stdout and exits probeExit. Its compile calls log and
// exit 0 like the fixture's; a compile then runs swap (<swap> <dir>/swap <dir>/bin/javac), so the next
// compile of the same run finds another javac on PATH. "" swaps nothing.
func (f *fixture) javacScript(banner string, probeExit int, swap string) string {
	swapping := ""
	if swap != "" { // one line, which the shell reads whole before running it: the file it is reading may change
		swapping = `[ -e '` + f.dir + `/swap' ] && { ` + swap + ` '` + f.dir + `/swap' '` + f.dir + `/bin/javac'; exit 0; }` + "\n"
	}
	return `#!/bin/sh
if [ "$1" = -version ]; then echo -version >> '` + f.dir + `/javac-probe.log'; echo "` + banner + `"; exit ` + strconv.Itoa(probeExit) + `; fi
{ printf '%s' "$(/bin/pwd -P)"; for a; do printf ' <%s>' "$a"; done; echo; } >> '` + f.dir + `/javac.log'
while [ $# -gt 1 ]; do [ "$1" = -d ] && : > "$2/Compiled.class"; shift; done
` + swapping + "exit 0\n"
}

// withAdapters gives the fixture a NIAGARA_HOME with a jar and an adapter source, so a run compiles twice.
func (f *fixture) withAdapters() string {
	f.write("nh/modules/baja.jar", "")
	f.write("rt/src/com/example/demo/BAdapter.java", "")
	return f.dir + "/nh"
}

const (
	releaseFlags = "<--release> <8> <-nowarn> <-encoding> <UTF-8> "
	sourceFlags  = "<-source> <8> <-target> <8> <-nowarn> <-encoding> <UTF-8> "
)

// expectCalls checks the probe count, the javac compile calls (each holds its flags in order) and a passing run.
func (f *fixture) expectCalls(name string, code, probes int, flags ...string) {
	f.t.Helper()
	calls := f.javacCalls()
	if code != ExitOK || f.probes() != probes || len(calls) != len(flags) || f.call("java") == "" {
		f.t.Fatalf("%s: exit %d, %d probes (want %d), calls %q (want %d), stderr %q", name, code, f.probes(), probes, calls, len(flags), f.err)
	}
	for i, want := range flags {
		if !strings.Contains(calls[i], " "+want) {
			f.t.Errorf("%s: javac call %d lacks %s: %s", name, i+1, want, calls[i])
		}
	}
}

// One build asks javac its version once when that answer was a banner it could read: the test compile and the
// adapters compile both run, with the same flags. A build with one compile asks once, as before.
func TestOneBuildAsksJavacItsVersionOnce(t *testing.T) {
	for _, tc := range []struct {
		name, banner string
		all, home    bool
		flags        []string
	}{
		{"jdk21 test and adapters", "javac 21.0.12.1", false, true, []string{releaseFlags, releaseFlags}},
		{"jdk8 test and adapters", "javac 1.8.0_402", false, true, []string{sourceFlags, sourceFlags}},
		{"jdk21 --all and adapters", "javac 21.0.12.1", true, true, []string{releaseFlags, releaseFlags}},
		{"jdk8 --all and adapters", "javac 1.8.0_402", true, true, []string{sourceFlags, sourceFlags}},
		{"jdk21 test without home", "javac 21.0.12.1", false, false, []string{releaseFlags}},
		{"jdk8 --all without home", "javac 1.8.0_402", true, false, []string{sourceFlags}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			f.jdk(tc.banner)
			home := f.withAdapters()
			if !tc.home {
				home = ""
			}
			args := []string{f.rt, testClass}
			if tc.all {
				args = []string{flagAll, f.rt}
			}
			f.expectCalls(tc.name, f.runHome(home, args...), 1, tc.flags...)
		})
	}
}

// Nothing outlives a run: the next build asks again.
func TestEveryBuildAsksJavacAgain(t *testing.T) {
	f := newFixture(t)
	f.jdk("javac 21.0.12.1")
	home := f.withAdapters()
	f.runHome(home, f.rt, testClass)
	f.expectCalls("second run", f.runHome(home, flagAll, f.rt), 2, releaseFlags, releaseFlags, releaseFlags, releaseFlags)
}

// A probe that failed or printed no banner it could read is not kept: the adapters compile asks again and each
// compile takes the flags its own answer gives, as before (a failing javac that printed a banner still sets them).
func TestAnUnreadOrFailedProbeIsAskedAgain(t *testing.T) {
	for _, tc := range []struct {
		name, banner string
		exit         int
		flags        string
	}{
		{"unknown banner", "javac something else", 0, sourceFlags},
		{"no banner", "", 0, sourceFlags},
		{"failed jdk21 probe", "javac 21.0.12.1", 3, releaseFlags},
		{"failed jdk8 probe", "javac 1.8.0_402", 1, sourceFlags},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			f.probeJavac(tc.banner, tc.exit, "")
			f.expectCalls(tc.name, f.runHome(f.withAdapters(), f.rt, testClass), 2, tc.flags, tc.flags)
		})
	}
}

// A javac replaced between the two compiles of a build, by a new file or rewritten in place, is asked again,
// and the adapters compile takes its flags.
func TestAChangedJavacIsAskedAgain(t *testing.T) {
	for name, swap := range map[string]string{"renamed over": "/bin/mv", "rewritten in place": "/bin/cp"} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.write("swap", f.javacScript("javac 1.8.0_402", 0, ""))
			f.probeJavac("javac 21.0.12.1", 0, swap)
			f.expectCalls(name, f.runHome(f.withAdapters(), f.rt, testClass), 2, releaseFlags, sourceFlags)
		})
	}
}
