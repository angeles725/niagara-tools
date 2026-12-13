package buildmodule

import (
	"strings"
	"testing"
)

const tmpWarning = "build.sh: WARN — TMPDIR is not set and no --scratch: the run's temporary files go to the system temporary directory"

// With $TMPDIR unset and no --scratch the temporaries fall back to the system temporary directory (/tmp), which a
// WSL restart wipes and other sessions share: the build still runs, warns once and names the --scratch hint
// (#1510 item 3: warn, not refuse, so a caller that never set TMPDIR keeps working).
func TestNoTMPDIRAndNoScratchWarnsOnceWithTheScratchHint(t *testing.T) {
	f := newFixture(t)
	f.signs()
	f.env["TMPDIR"] = ""
	f.wants("no TMPDIR", f.build("--no-report", "--no-drift-check"), ExitOK, tmpWarning, "pass --scratch <dir>")
	if n := strings.Count(f.err, "TMPDIR is not set"); n != 1 {
		t.Errorf("the warning is printed %d times, want once:\n%s", n, f.err)
	}
}

// The warning is only for the fallback: a $TMPDIR, or a --scratch, is the caller's choice and prints nothing.
func TestTMPDIROrScratchSilencesTheFallbackWarning(t *testing.T) {
	for name, c := range map[string]struct {
		tmp   string
		flags []string
	}{"TMPDIR set": {"@D@/tmpdir", nil}, "--scratch given": {"", []string{"--scratch", "@D@/scratch"}}} {
		f := newFixture(t)
		f.signs()
		f.mkdir(f.dir + "/tmpdir")
		f.mkdir(f.dir + "/scratch")
		f.env["TMPDIR"] = strings.ReplaceAll(c.tmp, "@D@", f.dir)
		flags := []string{"--no-report", "--no-drift-check"}
		for _, a := range c.flags {
			flags = append(flags, strings.ReplaceAll(a, "@D@", f.dir))
		}
		f.wants(name, f.build(flags...), ExitOK)
		if strings.Contains(f.err, "TMPDIR is not set") {
			t.Errorf("%s: the fallback warning is printed:\n%s", name, f.err)
		}
	}
}
