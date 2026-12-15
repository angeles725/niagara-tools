package kitdoctor

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/modjar"
)

// DefaultTimeout bounds each subprocess; the host-budget cache walk is the slowest.
const DefaultTimeout = 120 * time.Second

// System is the real host: the process environment, the real subprocess runner, the Windows C: drive's
// Niagara directory under WSL as the one place installations are searched.
func System() Host {
	kit := os.Getenv("KIT_DOCTOR_KIT")
	if kit == "" {
		kit = "."
	}
	return Host{Kit: kit, Home: modjar.HomeDir(os.Getenv), Roots: []string{"/mnt/c/Niagara"},
		Timeout: DefaultTimeout, Run: realRun}
}

func realRun(argv []string, timeout time.Duration, capture bool) Result {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.WaitDelay = 2 * time.Second
	var buf bytes.Buffer
	if capture { // otherwise stdout and stderr stay nil: the process writes to the null device
		cmd.Stdout, cmd.Stderr = &buf, &buf
	}
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		return Result{Exit: -1, Out: buf.String(), Err: errTimeout}
	case err == nil:
		return Result{Out: buf.String()}
	case errors.As(err, &exit):
		return Result{Exit: exit.ExitCode(), Out: buf.String()}
	case errors.Is(err, exec.ErrNotFound):
		return Result{Exit: -1, Err: errNotFound}
	}
	return Result{Exit: -1, Err: err}
}
