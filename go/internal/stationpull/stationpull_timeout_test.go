package stationpull

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A plat that does not answer ends the pull after --timeout with exit 4 and the same no-answer line plat-read
// prints: the host, never the password, and no archive (#1497).
func TestAPullWhoseHostDoesNotAnswerEndsWithExit4(t *testing.T) {
	home, env := fixture(t, "sleep 30 &\necho $! > '"+t.TempDir()+"/pid'\nwait\n")
	dest := filepath.Join(t.TempDir(), "out")
	start := time.Now()
	code, out, errs := run(t, home, "--env", env, "--timeout", "300ms", "--station", "demo", "--dest", dest)
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("took %v, want it bounded by the timeout", took)
	}
	if code != 4 || out != "" || errs != "station-pull: plat: no answer from localhost in 300ms\n" {
		t.Errorf("exit %d stdout %q stderr %q, want 4 and the no-answer line", code, out, errs)
	}
	if strings.Contains(out+errs, secret) {
		t.Error("the password was printed")
	}
	if zips, _ := filepath.Glob(filepath.Join(dest, "*.zip")); len(zips) != 0 {
		t.Errorf("an archive was written: %v", zips)
	}
}

func TestPullTimeoutNeedsAPositiveDuration(t *testing.T) {
	home, env := fixture(t, "")
	for _, v := range []string{"abc", "0s", "-1m"} {
		code, _, errs := run(t, home, "--env", env, "--timeout", v, "--station", "demo", "--dest", t.TempDir()+"/o")
		if code != 3 || !strings.Contains(errs, "--timeout needs a positive duration") {
			t.Errorf("--timeout %s: exit %d stderr %q", v, code, errs)
		}
	}
}
