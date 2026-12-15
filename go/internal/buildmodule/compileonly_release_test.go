package buildmodule

import (
	"strings"
	"testing"
)

// --compile-only compiles with --release 8 when javac has it (9 and later), so a Java 9+ API is an error on a
// JDK 21 as it is under CI's JDK 8; JDK 8's javac has no --release and keeps -source 8 -target 8.
func TestCompileOnlyUsesReleaseWhereJavacHasIt(t *testing.T) {
	for _, tc := range []struct{ banner, want, not string }{
		{"javac 21.0.12.1", "<--release> <8> <-nowarn> <-proc:none>", "<-source>"},
		{"javac 9", "<--release> <8> <-nowarn> <-proc:none>", "<-target>"},
		{"javac 1.8.0_402", "<-source> <8> <-target> <8> <-nowarn> <-proc:none>", "<--release>"},
		{"javac ?", "<-source> <8> <-target> <8> <-nowarn> <-proc:none>", "<--release>"},
	} {
		f := newFixture(t)
		f.javacVersion(tc.banner, "")
		f.write(f.home+"/modules/baja.jar", "x")
		code := f.run("--compile-only", f.root, "Foo", f.home)
		call := f.call("javac")
		if code != ExitOK || !strings.Contains(call, " "+tc.want+" ") || strings.Contains(call, tc.not) ||
			strings.Contains(call, "<-version>") || !strings.Contains(call, "<-encoding> <UTF-8>") {
			t.Errorf("%s: exit %d, javac call %q, want %s and not %s", tc.banner, code, call, tc.want, tc.not)
		}
	}
}
