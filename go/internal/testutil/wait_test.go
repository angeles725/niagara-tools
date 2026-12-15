package testutil

import (
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestWaitReturnsAsSoonAsTheConditionHolds(t *testing.T) {
	var n atomic.Int32
	start := time.Now()
	if !Wait(10*time.Second, func() bool { return n.Add(1) >= 3 }) {
		t.Fatal("the condition held on the third look, Wait said no")
	}
	if n.Load() != 3 || time.Since(start) > 5*time.Second {
		t.Errorf("looked %d times, took %v: want 3 looks and no wait for the timeout", n.Load(), time.Since(start))
	}
}

func TestWaitGivesUpAtTheTimeoutAndLooksAtLeastOnce(t *testing.T) {
	var n atomic.Int32
	if Wait(30*time.Millisecond, func() bool { n.Add(1); return false }) || n.Load() < 2 {
		t.Errorf("a condition that never holds: want false after several looks, got %d looks", n.Load())
	}
	if !Wait(0, func() bool { return true }) {
		t.Error("a true condition with a zero timeout must still be seen")
	}
}

func TestEventuallyAndWaitFileSeeAFileAnotherGoroutineWrites(t *testing.T) {
	p := filepath.Join(t.TempDir(), "ready")
	go func() { time.Sleep(20 * time.Millisecond); WriteFile(t, p, "x") }()
	WaitFile(t, p, 10*time.Second)
	Eventually(t, time.Second, "true", func() bool { return true })
}

// failRecorder is a testing.TB whose Fatalf records instead of stopping, so the timeout message can be read.
type failRecorder struct {
	testing.TB
	msg string
}

func (f *failRecorder) Helper()                        {}
func (f *failRecorder) Fatalf(format string, a ...any) { f.msg = format }

func TestEventuallyFailsTheTestWithWhatItWaitedFor(t *testing.T) {
	f := &failRecorder{TB: t}
	Eventually(f, 10*time.Millisecond, "never", func() bool { return false })
	if f.msg != "timed out after %v waiting for %s" {
		t.Errorf("failure message %q", f.msg)
	}
}
