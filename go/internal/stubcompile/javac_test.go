package stubcompile

import "testing"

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
