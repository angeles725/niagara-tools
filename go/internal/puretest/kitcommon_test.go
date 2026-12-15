package puretest

import (
	"os"
	"strings"
	"testing"
)

// TestPartSeesTheKitCommonSources (#1572): a gradle group that holds the shared kitCommon module (the scaffold emits
// <group>/kitCommon beside the module's own root) puts its kitCommon-rt/src on the source path of the module's parts,
// so a pure test of a template adapter that calls a kit-common core compiles. A group without that module keeps the
// source path it had (TestUxTestSeesTheSiblingRtSources), and kitCommon-rt itself gets no second copy of its sources.
func TestPartSeesTheKitCommonSources(t *testing.T) {
	f := newFixture(t)
	f.write("kitCommon/kitCommon-rt/src/com/example/kitcommon/CsvCell.java", "")
	f.write("kitCommon/kitCommon-rt/srcTest/test/com/example/kitcommon/CsvCellTest.java",
		"package com.example.kitcommon;\n")
	f.write("demo/demo-ux/src/com/example/demo/ux/Api.java", "")
	f.write("demo/demo-ux/srcTest/test/com/example/demo/ux/ApiTest.java", "package com.example.demo.ux;\n")
	f.write("demo/demo-rt/src/com/example/demo/Pure.java", "")
	f.write("demo/demo-rt/srcTest/test/com/example/demo/PureTest.java", "package com.example.demo;\n")
	kit := f.dir + "/kitCommon/kitCommon-rt/src"
	rt, ux, common := f.dir+"/demo/demo-rt", f.dir+"/demo/demo-ux", f.dir+"/kitCommon/kitCommon-rt"
	f.kitJava = ""

	check := func(label, want string, args ...string) {
		t.Helper()
		os.Remove(f.dir + "/javac.log")
		if code := f.run(args...); code != ExitOK {
			t.Fatalf("%s: exit %d stderr %q", label, code, f.err)
		}
		if got := f.call("javac"); !strings.Contains(got, "<-sourcepath> <"+want+"> ") {
			t.Errorf("%s: javac call\n%s\nwant source path %s", label, got, want)
		}
	}
	check("rt part", rt+"/src:"+rt+"/srcTest/test:"+kit, "--all", rt)
	check("ux part", ux+"/src:"+ux+"/srcTest/test:"+rt+"/src:"+kit, "--all", ux)
	check("kit-common itself", common+"/src:"+common+"/srcTest/test", "--all", common)
}
