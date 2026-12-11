package puretest

import (
	"os"
	"strings"
	"testing"
)

// TestUxTestSeesTheSiblingRtSources (retro wymx-planta3-module Δ2): a -ux (or -wb) part's pure test that uses a
// pure class of the module's -rt part compiled only with the hand-extended class path; the source path now holds
// the sibling -rt/src too, after the part's own roots and before the kit's Java helpers, for one test and for --all.
// A -rt part, and a -ux part with no sibling -rt/src, keep the source path they had.
func TestUxTestSeesTheSiblingRtSources(t *testing.T) {
	f := newFixture(t)
	f.write("demo-rt/src/com/example/demo/model/Limits.java", "")
	f.write("demo-ux/src/com/example/demo/ux/Api.java", "")
	f.write("demo-ux/srcTest/test/com/example/demo/ux/ApiTest.java", "package com.example.demo.ux;\n")
	ux := f.dir + "/demo-ux"
	f.kitJava = f.dir + "/kit/java"

	want := "<-sourcepath> <" + ux + "/src:" + ux + "/srcTest/test:" + f.dir + "/demo-rt/src:" + f.kitJava + ">"
	if code := f.run(ux, "com.example.demo.ux.ApiTest"); code != ExitOK {
		t.Fatalf("exit %d stderr %q", code, f.err)
	}
	if got := f.call("javac"); !strings.Contains(got, want) {
		t.Errorf("one test: javac call\n%s\nwant it to hold %s", got, want)
	}

	os.Remove(f.dir + "/javac.log")
	if code := f.run("--all", ux); code != ExitOK {
		t.Fatalf("--all: exit %d stderr %q", code, f.err)
	}
	if got := f.call("javac"); !strings.Contains(got, want) {
		t.Errorf("--all: javac call\n%s\nwant it to hold %s", got, want)
	}

	// PRESERVE: the -rt part's own source path, and a -ux part with no sibling -rt/src.
	os.Remove(f.dir + "/javac.log")
	f.kitJava = ""
	if code := f.run(f.rt, testClass); code != ExitOK {
		t.Fatalf("rt: exit %d stderr %q", code, f.err)
	}
	if got := f.call("javac"); !strings.Contains(got, "<-sourcepath> <"+f.rt+"/src:"+f.rt+"/srcTest/test> ") {
		t.Errorf("rt part: javac call %s", got)
	}
	f.write("lone-ux/src/com/example/demo/Lone.java", "")
	f.write("lone-ux/srcTest/test/com/example/demo/LoneTest.java", "package com.example.demo;\n")
	os.Remove(f.dir + "/javac.log")
	if code := f.run(f.dir+"/lone-ux", "com.example.demo.LoneTest"); code != ExitOK {
		t.Fatalf("lone ux: exit %d stderr %q", code, f.err)
	}
	if got := f.call("javac"); !strings.Contains(got, "<-sourcepath> <"+f.dir+"/lone-ux/src:"+f.dir+"/lone-ux/srcTest/test> ") {
		t.Errorf("ux part without sibling rt: javac call %s", got)
	}
}
