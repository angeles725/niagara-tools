package platread

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/testutil"
)

// hangingHome is a Niagara home whose bin/plat starts a background sleep (recorded in <home>/child.pid), then
// waits on it: a station that does not answer.
func hangingHome(t *testing.T) (home, env string) {
	t.Helper()
	home, env = fakeHome(t, 0)
	script := "#!/bin/sh\nsleep 30 &\necho $! > '" + home + "/child.pid'\nwait\n"
	if err := os.WriteFile(filepath.Join(home, "bin", "plat"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return home, env
}

// alive reports whether the process in pidfile still runs.
func alive(t *testing.T, pidfile string) bool {
	t.Helper()
	b, err := os.ReadFile(pidfile)
	if err != nil {
		t.Fatalf("no child pid recorded: %v", err)
	}
	pid := 0
	for _, c := range strings.TrimSpace(string(b)) {
		pid = pid*10 + int(c-'0')
	}
	return syscall.Kill(pid, 0) == nil
}

// A plat that does not answer is killed with its children after --timeout: exit 4, one line naming the host and
// the wait, never the password (#1497).
func TestAPlatThatDoesNotAnswerEndsWithExit4(t *testing.T) {
	home, env := hangingHome(t)
	start := time.Now()
	code, out, errs := run(t, home, "--env", env, "--timeout", "300ms", "details")
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("took %v, want it bounded by the timeout", took)
	}
	if code != 4 || out != "" || errs != "plat-read: plat: no answer from localhost in 300ms\n" {
		t.Errorf("exit %d stdout %q stderr %q, want 4, nothing, and the no-answer line", code, out, errs)
	}
	if strings.Contains(out+errs, secret) {
		t.Error("the password was printed")
	}
	// The child ends with the timeout: wait for that event, bounded, instead of a fixed pause (#1550).
	testutil.Eventually(t, 10*time.Second, "the plat child to end after the timeout", func() bool {
		return !alive(t, filepath.Join(home, "child.pid"))
	})
}

// --timeout takes a positive Go duration; anything else is a usage error, exit 3, nothing run.
func TestTimeoutNeedsAPositiveDuration(t *testing.T) {
	home, env := fakeHome(t, 0)
	for _, v := range []string{"abc", "0s", "-5s", "10"} {
		code, out, errs := run(t, home, "--env", env, "--timeout", v, "details")
		if code != 3 || out != "" || !strings.Contains(errs, "--timeout needs a positive duration") || !strings.Contains(errs, usage) {
			t.Errorf("--timeout %s: exit %d stdout %q stderr %q", v, code, out, errs)
		}
	}
	if code, _, errs := run(t, home, "--env", env, "details", "--timeout"); code != 3 {
		t.Errorf("--timeout without a value: exit %d stderr %q", code, errs)
	}
}

// A plat that answers inside the timeout is unchanged, with or without the option.
func TestAnAnsweringPlatIsUnchangedByTheTimeout(t *testing.T) {
	home, env := fakeHome(t, 0)
	_, plain, _ := run(t, home, "--env", env, "details")
	code, withFlag, errs := run(t, home, "--env", env, "--timeout", "30s", "details")
	if code != 0 || errs != "" || withFlag != plain {
		t.Errorf("exit %d stderr %q, output differs:\n%s\nvs\n%s", code, errs, withFlag, plain)
	}
}
