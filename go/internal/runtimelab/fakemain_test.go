package runtimelab

import (
	"os"
	"path/filepath"
	"testing"
)

// The tests run the whole command on a fake station: the test binary is also the fake n4call and the fake jcmd. It
// is started under one of those names (a symlink to itself) with RUNTIMELAB_FAKE=1 set, and then acts as that tool
// and exits before any test runs. The fake station keeps its state in $FAKE_DIR (fakestation_test.go).
func TestMain(m *testing.M) {
	if os.Getenv("RUNTIMELAB_FAKE") == "1" {
		switch filepath.Base(os.Args[0]) {
		case "n4call":
			os.Exit(fakeN4call(os.Args[1:]))
		case "jcmd":
			os.Exit(fakeJcmd(os.Args[1:]))
		}
	}
	os.Exit(m.Run())
}

// fakeJcmd prints a small thread dump that names the thread of the fake slow write.
func fakeJcmd(args []string) int {
	if len(args) < 2 || args[1] != "Thread.print" {
		return 2
	}
	os.Stdout.WriteString("\"FakeWeb-1\" #31 prio=5\n   java.lang.Thread.State: TIMED_WAITING (sleeping)\n")
	return 0
}
