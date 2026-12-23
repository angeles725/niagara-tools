package puretest

import (
	"os"
	"strings"
	"testing"
)

// In a real Niagara home the @NiagaraType annotations (nre.jar) and the servlet API live in bin/ext, not in
// modules/: the adapter class path appends exactly those two jars, after modules/* and the sibling part jars,
// when each is a regular file. Nothing else of bin/ext is added. [ev: n4-platform/docs/REAL-JAVA.md]
func TestAdaptersSeeTheHomeExtensions(t *testing.T) {
	f := newFixture(t)
	f.write("nh/modules/baja.jar", "")
	f.write("nh/bin/ext/nre.jar", "")
	f.write("nh/bin/ext/javax.servlet-api-3.1.0.jar", "")
	f.write("nh/bin/ext/other.jar", "") // another bin/ext jar: never on the class path
	f.write("rt/src/com/example/demo/BAdapter.java", "")
	f.write("ux/build/libs/demo-ux.jar", "")
	if code := f.runHome(f.dir+"/nh", f.rt, testClass); code != ExitOK {
		t.Fatalf("exit %d stderr %q", code, f.err)
	}
	calls := f.javacCalls()
	if len(calls) != 2 {
		t.Fatalf("javac ran %d times, want 2: %v", len(calls), calls)
	}
	want := "<-cp> <" + f.dir + "/nh/modules/*:" + f.dir + "/ux/build/libs/demo-ux.jar:" +
		f.dir + "/nh/bin/ext/nre.jar:" + f.dir + "/nh/bin/ext/javax.servlet-api-3.1.0.jar> "
	for _, w := range []string{"<-proc:none>", want} {
		if !strings.Contains(calls[1], w) {
			t.Errorf("adapter compile call lacks %s:\n%s", w, calls[1])
		}
	}
	if strings.Contains(calls[1], "other.jar") || strings.Contains(calls[1], "bin/ext/*") {
		t.Errorf("the adapter compile took more of bin/ext than the two jars:\n%s", calls[1])
	}
	if strings.Contains(f.err, "adapter") || f.call("java") == "" {
		t.Errorf("stderr %q java %q", f.err, f.call("java"))
	}
}

// A symlinked or non-regular bin/ext entry is not appended: the class path stays modules/* alone.
func TestAdaptersSkipNonRegularHomeExtensions(t *testing.T) {
	f := newFixture(t)
	f.write("nh/modules/baja.jar", "")
	f.write("elsewhere/nre.jar", "")
	if err := os.MkdirAll(f.dir+"/nh/bin/ext/javax.servlet-api-3.1.0.jar", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(f.dir+"/elsewhere/nre.jar", f.dir+"/nh/bin/ext/nre.jar"); err != nil {
		t.Fatal(err)
	}
	f.write("rt/src/com/example/demo/BAdapter.java", "")
	if code := f.runHome(f.dir+"/nh", f.rt, testClass); code != ExitOK {
		t.Fatalf("exit %d stderr %q", code, f.err)
	}
	calls := f.javacCalls()
	if len(calls) != 2 || !strings.Contains(calls[1], "<-cp> <"+f.dir+"/nh/modules/*> ") {
		t.Errorf("adapter compile call is not modules/* alone: %v", calls)
	}
}

// Only one of the two present: only it is appended.
func TestAdaptersAppendOnlyThePresentExtension(t *testing.T) {
	f := newFixture(t)
	f.write("nh/modules/baja.jar", "")
	f.write("nh/bin/ext/javax.servlet-api-3.1.0.jar", "")
	f.write("rt/src/com/example/demo/BAdapter.java", "")
	if code := f.runHome(f.dir+"/nh", f.rt, testClass); code != ExitOK {
		t.Fatalf("exit %d stderr %q", code, f.err)
	}
	calls := f.javacCalls()
	want := "<-cp> <" + f.dir + "/nh/modules/*:" + f.dir + "/nh/bin/ext/javax.servlet-api-3.1.0.jar> "
	if len(calls) != 2 || !strings.Contains(calls[1], want) {
		t.Errorf("adapter compile call lacks %s: %v", want, calls)
	}
}

// A compile error with the extensions on the class path names them, so the diagnostic says what javac saw.
func TestAnAdapterCompileErrorNamesTheHomeExtensions(t *testing.T) {
	f := newFixture(t)
	f.write("nh/modules/baja.jar", "")
	f.write("nh/bin/ext/nre.jar", "")
	f.write("nh/bin/ext/javax.servlet-api-3.1.0.jar", "")
	f.write("rt/src/com/example/demo/BAdapter.java", "")
	f.write("bin/javac", `#!/bin/sh
[ "$1" = -version ] && { echo "javac 1.8.0_402" >&2; exit 0; }
if [ -e '`+f.dir+`/javac.second' ]; then
  echo "`+f.rt+`/src/com/example/demo/BAdapter.java:3: error: cannot find symbol" >&2; exit 1
fi
: > '`+f.dir+`/javac.second'
exit 0
`)
	if code := f.runHome(f.dir+"/nh", f.rt, testClass); code != ExitEnv {
		t.Errorf("exit %d, want %d", code, ExitEnv)
	}
	want := prefix + "adapter sources do not compile: " + f.rt + "/src/com/example/demo/BAdapter.java (javac output above; " +
		"class path NIAGARA_HOME/modules and the sibling part jars (none built yet), then NIAGARA_HOME/bin/ext/nre.jar, " +
		"NIAGARA_HOME/bin/ext/javax.servlet-api-3.1.0.jar; third-party jars"
	if !strings.Contains(f.err, want) {
		t.Errorf("stderr lacks %q:\n%s", want, f.err)
	}
	if f.call("java") != "" {
		t.Errorf("the tests ran after an adapter compile error")
	}
}

// The bin/ext jars do not stand in for modules/: a home with no modules/*.jar is still exit 3 before any compile.
func TestHomeExtensionsDoNotReplaceModules(t *testing.T) {
	f := newFixture(t)
	os.MkdirAll(f.dir+"/nh/modules", 0o755)
	f.write("nh/bin/ext/nre.jar", "")
	f.write("nh/bin/ext/javax.servlet-api-3.1.0.jar", "")
	if code := f.runHome(f.dir+"/nh", f.rt, testClass); code != ExitEnv || f.call("javac") != "" {
		t.Errorf("exit %d javac %q", code, f.call("javac"))
	}
	if want := prefix + "NIAGARA_HOME " + f.dir + "/nh has no modules/*.jar"; !strings.Contains(f.err, want) {
		t.Errorf("stderr lacks %q: %s", want, f.err)
	}
}

// PRESERVE: without the extensions the compile-error note is the one it was (TestAnAdapterCompileErrorNamesTheSiblingJars
// covers the sibling form); with no sibling built it reads "(none built yet)" and nothing after it.
func TestAnAdapterCompileErrorWithoutExtensionsKeepsItsNote(t *testing.T) {
	f := newFixture(t)
	f.write("nh/modules/baja.jar", "")
	f.write("rt/src/com/example/demo/BAdapter.java", "")
	f.write("bin/javac", `#!/bin/sh
[ "$1" = -version ] && { echo "javac 1.8.0_402" >&2; exit 0; }
[ -e '`+f.dir+`/javac.second' ] && exit 1
: > '`+f.dir+`/javac.second'
exit 0
`)
	if code := f.runHome(f.dir+"/nh", f.rt, testClass); code != ExitEnv {
		t.Errorf("exit %d, want %d", code, ExitEnv)
	}
	want := prefix + "adapter sources do not compile (javac failed above; class path NIAGARA_HOME/modules and the sibling part jars (none built yet)) — a compile error is not a RED\n"
	if !strings.HasSuffix(f.err, want) {
		t.Errorf("stderr does not end with %q:\n%s", want, f.err)
	}
}

func TestAdaptersSkipLinkedExtensionDirectories(t *testing.T) {
	for _, dir := range []string{"bin", "bin/ext"} {
		t.Run(dir, func(t *testing.T) {
			f := newFixture(t)
			f.write("nh/modules/baja.jar", "")
			f.write("outside/bin/ext/nre.jar", "")
			f.write("rt/src/com/example/demo/BAdapter.java", "")
			if dir == "bin/ext" {
				if err := os.Mkdir(f.dir+"/nh/bin", 0o755); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(f.dir+"/outside/"+dir, f.dir+"/nh/"+dir); err != nil {
				t.Fatal(err)
			}
			if code := f.runHome(f.dir+"/nh", f.rt, testClass); code != ExitOK {
				t.Fatalf("exit %d: %s", code, f.err)
			}
			if calls := f.javacCalls(); len(calls) != 2 || !strings.Contains(calls[1], "<-cp> <"+f.dir+"/nh/modules/*> ") {
				t.Fatalf("class path via linked %s: %v", dir, calls)
			}
		})
	}
}
