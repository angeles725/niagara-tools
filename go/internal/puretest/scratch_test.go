package puretest

import (
	"os"
	"strings"
	"testing"
)

// listing is the names under dir, "" when it is empty.
func listing(t *testing.T, dir string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return strings.Join(names, ",")
}

// --scratch <dir> (#1493): the compile output goes to a subdirectory of the caller's dir, the run leaves nothing
// there or in $TMPDIR, and only its own subdirectory is removed (what the caller keeps beside it stays).
func TestScratchHoldsTheCompileOutputAndLeavesNothing(t *testing.T) {
	for _, args := range [][]string{{"--scratch", "@S@", "@RT@", testClass}, {"--scratch", "@S@", "--all", "@RT@"}, {"@RT@", testClass, "--scratch", "@S@"}} {
		f := newFixture(t)
		scratch := f.dir + "/scratch"
		f.write("scratch/mine.txt", "keep")
		for i, a := range args {
			args[i] = strings.NewReplacer("@S@", scratch, "@RT@", f.rt).Replace(a)
		}
		if code := f.run(args...); code != ExitOK {
			t.Fatalf("%v: exit %d stderr %q", args, code, f.err)
		}
		if tmp := f.tempDir(); !strings.HasPrefix(tmp, scratch+"/") {
			t.Errorf("%v: javac -d %s, want a subdirectory of %s", args, tmp, scratch)
		}
		if got := listing(t, scratch); got != "mine.txt" {
			t.Errorf("%v: scratch holds %q after the run, want only the caller's mine.txt", args, got)
		}
		if got := listing(t, f.dir+"/tmp"); got != ".keep" {
			t.Errorf("%v: $TMPDIR holds %q, want it untouched", args, got)
		}
	}
}

// A scratch dir that does not exist, or no value, is refused before anything runs; without the option the run
// uses $TMPDIR as before.
func TestScratchIsRefusedWhenItIsNotADirectory(t *testing.T) {
	f := newFixture(t)
	f.stops("missing", ExitEnv, "scratch dir not found: "+f.dir+"/nope", "--scratch", f.dir+"/nope", f.rt, testClass)
	f.stops("a file", ExitEnv, "scratch dir not found: "+f.junit, "--scratch", f.junit, f.rt, testClass)
	f.stops("no value", ExitUsage, usageText, f.rt, testClass, "--scratch")
	f.stops("empty value", ExitUsage, usageText, "--scratch", "", f.rt, testClass)
}

func TestWithoutScratchTheRunUsesTMPDIR(t *testing.T) {
	f := newFixture(t)
	if code := f.run(f.rt, testClass); code != ExitOK {
		t.Fatalf("exit %d", code)
	}
	if tmp := f.tempDir(); !strings.HasPrefix(tmp, f.dir+"/tmp/") {
		t.Errorf("javac -d %s, want a subdirectory of $TMPDIR %s/tmp", tmp, f.dir)
	}
}
