package buildmodule

import (
	"path/filepath"
	"testing"
)

const (
	leakInclude = `<types><type name="A" class="com.x.BFoo"/><type name="FooTest" class="com.x.test.BFooTest"/></types>`
	leakSource  = "package com.x.test;\n@NiagaraType\npublic class BFooTest {}\n"
)

// A test type in a production module-include.xml (what compileModuleTestJava appends) is exit 10 before slotomatic
// and gradle: no gradlew, no jar in modules/, the include file untouched, and the message names the type and the
// git command that reverts it (#1492).
func TestATestTypeInTheProductionIncludeFailsBeforeGradle(t *testing.T) {
	f := newFixture(t)
	f.signs()
	inc := f.root + "/Foo/Foo-rt/module-include.xml"
	f.write(inc, leakInclude)
	f.write(f.root+"/Foo/Foo-rt/srcTest/com/x/test/BFooTest.java", leakSource)
	f.write(f.home+"/modules/Foo-rt.jar", "deployed")
	code := f.build("--no-drift-check", "--no-report")
	f.wants("test type in prod", code, ExitEnv,
		"build.sh: FAIL — a test type is registered in a production module-include.xml; nothing was built and modules/ was not touched",
		"com.x.test.BFooTest: test type in the production module-include.xml", "git checkout -- "+inc)
	if f.call("gradlew") != "" || f.call(gateScript) != "" {
		t.Errorf("gradle or the gate ran:\n%s", f.calls())
	}
	if got := f.read(f.home + "/modules/Foo-rt.jar"); got != "deployed" {
		t.Errorf("modules/Foo-rt.jar is %q, want it untouched", got)
	}
	if got := f.read(inc); got != leakInclude {
		t.Errorf("module-include.xml was rewritten: %q", got)
	}
}

// Every selected profile is read: a leak in the -ux part counts too; the message names that part's file.
func TestALeakInTheUxPartIsRefusedToo(t *testing.T) {
	f := newFixture(t)
	f.signs()
	inc := filepath.Join(f.root, "Foo/Foo-ux/module-include.xml")
	f.write(inc, `<types><type name="T" class="com.x.test.BFooTest"/></types>`)
	f.write(f.root+"/Foo/Foo-ux/srcTest/com/x/test/BFooTest.java", leakSource)
	f.wants("leak in ux", f.build("--no-drift-check", "--no-report"), ExitEnv, "git checkout -- "+inc)
	if f.call("gradlew") != "" {
		t.Error("gradle ran")
	}
}

// Unchanged: a production include with production types only builds, gradle runs; so does a module with no include.
func TestACleanIncludeBuildsAsBefore(t *testing.T) {
	for name, include := range map[string]string{"clean include": `<types><type name="A" class="com.x.BFoo"/></types>`, "no include": ""} {
		f := newFixture(t)
		f.signs()
		if include != "" {
			f.write(f.root+"/Foo/Foo-rt/module-include.xml", include)
		}
		f.write(f.root+"/Foo/Foo-rt/srcTest/com/x/test/BFooTest.java", leakSource)
		code := f.build("--no-drift-check", "--no-report")
		if code != ExitOK || f.call("gradlew") == "" {
			t.Errorf("%s: exit %d, gradle ran %v\n%s%s", name, code, f.call("gradlew") != "", f.out, f.err)
		}
	}
}
