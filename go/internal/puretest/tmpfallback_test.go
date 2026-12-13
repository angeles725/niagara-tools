package puretest

import (
	"strings"
	"testing"
)

const tmpWarning = "run-pure-test: WARN — TMPDIR is not set and no --scratch: the compile output goes to the system temporary directory"

// With TMPDIR unset and no --scratch the compile output falls back to the system temporary directory (/tmp): the
// run still goes on (a caller that never set TMPDIR keeps working), warns once and names the --scratch hint
// (#1510 item 3).
func TestNoTMPDIRAndNoScratchWarnsWithTheScratchHint(t *testing.T) {
	f := newFixture(t)
	f.noTmpdir = true
	if code := f.run(f.rt, testClass); code != ExitOK {
		t.Fatalf("exit %d, want %d (a warning, not a refusal); stderr %q", code, ExitOK, f.err)
	}
	if !strings.Contains(f.err, tmpWarning) || !strings.Contains(f.err, "pass --scratch <dir>") {
		t.Errorf("stderr %q, want the warning %q with the --scratch hint", f.err, tmpWarning)
	}
	if n := strings.Count(f.err, "TMPDIR is not set"); n != 1 {
		t.Errorf("the warning is printed %d times, want once", n)
	}
}

// A TMPDIR in the environment, or a --scratch, is the caller's choice: no warning.
func TestTMPDIROrScratchSilencesTheFallbackWarning(t *testing.T) {
	f := newFixture(t)
	if code := f.run(f.rt, testClass); code != ExitOK || strings.Contains(f.err, "TMPDIR is not set") {
		t.Errorf("TMPDIR set: exit %d, stderr %q, want no warning", code, f.err)
	}
	f = newFixture(t)
	f.noTmpdir = true
	f.write("scratch/.keep", "")
	if code := f.run("--scratch", f.dir+"/scratch", f.rt, testClass); code != ExitOK || strings.Contains(f.err, "TMPDIR is not set") {
		t.Errorf("--scratch: exit %d, stderr %q, want no warning", code, f.err)
	}
}
