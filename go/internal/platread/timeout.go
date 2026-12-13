package platread

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// DefaultTimeout is how long one plat call may run before it is killed (#1497): a station that is down, a TLS
// stall or a prompt that waits for input otherwise blocks the tool and its caller for good.
const DefaultTimeout = 60 * time.Second

// ExitNoAnswer is the exit code of plat-read and station-pull when plat did not answer in time.
const ExitNoAnswer = 4

// NoAnswer is the error of a plat call killed at its timeout. It names the host only, never the credential.
type NoAnswer struct {
	Host  string
	After time.Duration
}

func (e *NoAnswer) Error() string {
	return fmt.Sprintf("plat: no answer from %s in %s", e.Host, e.After)
}

// ParseTimeout reads the value of --timeout: a Go duration above zero.
func ParseTimeout(v string) (time.Duration, bool) {
	d, err := time.ParseDuration(v)
	return d, err == nil && d > 0
}

// Run is RunFor with DefaultTimeout.
func (c cred) Run(exe string, args []string) ([]byte, error) {
	return c.RunFor(exe, args, DefaultTimeout)
}

// RunFor runs the plat command args through `plat script` on exe, with the command on stdin, and returns plat's
// combined output with the script's prompts removed. plat runs in a process group of its own; at timeout (<= 0
// is DefaultTimeout) the whole group is killed, no output is returned and the error is a *NoAnswer.
func (c cred) RunFor(exe string, args []string, timeout time.Duration) ([]byte, error) {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	if err := c.checkArgs(args); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "script")
	ownGroup(cmd)
	cmd.WaitDelay = 2 * time.Second // a child that keeps the output pipe open cannot hold the call past this
	cmd.Stdin = strings.NewReader(strings.Join(args, " ") + "\nquit\n")
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return nil, &NoAnswer{Host: c.host, After: timeout}
	}
	return []byte(stripPrompts(string(out))), err
}
