package testutil

import (
	"os"
	"testing"
	"time"
)

// pollEvery is how often Eventually looks at its condition.
const pollEvery = 5 * time.Millisecond

// Eventually polls cond until it returns true, and fails the test with "timed out waiting for <what>" when it
// is still false after timeout. It replaces a fixed time.Sleep that waits for a condition (#1550): it returns
// as soon as the condition holds, and a loaded machine only stretches the wait up to the timeout, never past
// it. Use a generous timeout (seconds): it is a bound for a failure, not the time a pass takes.
func Eventually(t testing.TB, timeout time.Duration, what string, cond func() bool) {
	t.Helper()
	if !Wait(timeout, cond) {
		t.Fatalf("timed out after %v waiting for %s", timeout, what)
	}
}

// Wait is Eventually without the failure: it reports whether cond held within timeout (cond runs at least once).
func Wait(timeout time.Duration, cond func() bool) bool {
	deadline := time.Now().Add(timeout)
	for {
		if cond() {
			return true
		}
		if !time.Now().Before(deadline) {
			return false
		}
		time.Sleep(pollEvery)
	}
}

// WaitFile fails the test unless path exists within timeout.
func WaitFile(t testing.TB, path string, timeout time.Duration) {
	t.Helper()
	Eventually(t, timeout, path, func() bool { _, err := os.Stat(path); return err == nil })
}
