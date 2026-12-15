package stubcompile

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestMajorReadsOldAndNewVersionLines(t *testing.T) {
	t.Parallel()
	for line, want := range map[string]int{"javac 1.8.0_402\n": 8, "javac 21.0.12.1": 21, "javac 11": 11} {
		got, err := Major(line)
		if err != nil || got != want {
			t.Errorf("Major(%q) = %d, %v; want %d", line, got, err, want)
		}
	}
	if _, err := Major("not a compiler"); err == nil {
		t.Error("Major accepted a line with no version")
	}
}

func TestReleaseFlagsNameJava8(t *testing.T) {
	t.Parallel()
	flags, err := ReleaseFlags("javac")
	if err != nil {
		t.Fatalf("javac is required to run the stub tests: %v", err)
	}
	if len(flags) < 2 || (flags[0] != "--release" && flags[0] != "-source") {
		t.Errorf("flags = %v, want --release 8 or -source 8 -target 8", flags)
	}
}

// fakeJavac writes a javac that prints banner for -version, and returns its path.
func fakeJavac(t *testing.T, banner string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "javac")
	if err := os.WriteFile(p, []byte("#!/bin/sh\necho '"+banner+"' >&2\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestReleaseFlagsKeepTheJDK8Contract (#1626): CI's javac is JDK 8, which has no --release, so a JDK 8 banner gets
// -source 8 -target 8 and never --release; a javac 9+ gets --release 8, which is what keeps a Java 9 API an error there.
func TestReleaseFlagsKeepTheJDK8Contract(t *testing.T) {
	t.Parallel()
	for banner, want := range map[string][]string{
		"javac 1.8.0_402": {"-source", "8", "-target", "8"},
		"javac 21.0.12.1": {"--release", "8", "-Xlint:-options"},
	} {
		got, err := ReleaseFlags(fakeJavac(t, banner))
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("ReleaseFlags(%q) = %v, %v; want %v", banner, got, err, want)
		}
	}
}
