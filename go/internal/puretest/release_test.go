package puretest

import (
	"strings"
	"testing"
)

// A javac that has --release (9 and later) compiles with --release 8, so a Java 9+ API is an error here and not
// only in CI, where the JDK is 8; JDK 8's javac has no --release and keeps -source 8 -target 8. A banner nobody
// can read keeps the flags that always worked.
func TestCompileFlagsFollowTheJavacInUse(t *testing.T) {
	for _, tc := range []struct{ banner, want string }{
		{"javac 21.0.12.1", "<--release> <8> <-nowarn>"},
		{"javac 9", "<--release> <8> <-nowarn>"},
		{"javac 17.0.2", "<--release> <8> <-nowarn>"},
		{"javac 1.8.0_402", "<-source> <8> <-target> <8> <-nowarn>"},
		{"javac something else", "<-source> <8> <-target> <8> <-nowarn>"},
	} {
		f := newFixture(t)
		f.jdk(tc.banner)
		if code := f.run(f.rt, testClass); code != ExitOK {
			t.Fatalf("%s: exit %d, stderr %q", tc.banner, code, f.err)
		}
		got := f.call("javac")
		if !strings.Contains(got, " "+tc.want+" <-encoding> <UTF-8> ") || strings.Contains(got, "<-version>") ||
			(strings.Contains(tc.want, "--release") && strings.Contains(got, "<-source>")) {
			t.Errorf("%s: javac call\n%s\nwant it to hold %s <-encoding> <UTF-8>", tc.banner, got, tc.want)
		}
	}
}

// The adapters compile (NIAGARA_HOME set) takes the same flags.
func TestAdapterCompileTakesTheSameRelease(t *testing.T) {
	f := newFixture(t)
	f.jdk("javac 21.0.12.1")
	f.write("nh/modules/baja.jar", "")
	f.write("rt/src/com/example/demo/BAdapter.java", "")
	if code := f.runHome(f.dir+"/nh", f.rt, testClass); code != ExitOK || len(f.javacCalls()) != 2 {
		t.Fatalf("exit %d, calls %q, stderr %q", code, f.javacCalls(), f.err)
	}
	for _, call := range f.javacCalls() {
		if !strings.Contains(call, "<--release> <8> <-nowarn> <-encoding> <UTF-8>") || strings.Contains(call, "<-source>") {
			t.Errorf("javac call %s", call)
		}
	}
}
