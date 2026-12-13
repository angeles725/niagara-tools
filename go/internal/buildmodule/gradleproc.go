package buildmodule

import (
	"errors"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"syscall"
	"time"
)

// gradleStopWait is how long the signal handler waits for gradle to end after passing the signal on, before
// it kills it, and again after the kill; a test may shorten it. It is long because a SIGKILL during a
// dependency write is what leaves a lock or a damaged checksum file in gradle's cache (#1494);
// $BUILD_N4_GRADLE_STOP_WAIT (whole seconds) sets it for one run.
var gradleStopWait = 30 * time.Second

// stopWaitEnv is the environment variable that sets the wait of stopGradle, in whole seconds.
const stopWaitEnv = "BUILD_N4_GRADLE_STOP_WAIT"

// stopWait is the wait of stopGradle: $BUILD_N4_GRADLE_STOP_WAIT when it is a whole number of seconds, else
// gradleStopWait. 0 kills gradle at once.
func (b *build) stopWait() time.Duration {
	if n, err := strconv.Atoi(b.s.Env(stopWaitEnv)); err == nil && n >= 0 {
		return time.Duration(n) * time.Second
	}
	return gradleStopWait
}

// errInterrupted is runTracked's answer when a signal arrived before gradle could start: it is not started.
var errInterrupted = errors.New("interrupted before gradle started")

// gradleRun is the gradle the chain is running, so the signal handler can stop it before it puts modules/
// back (retro p1-build-deploy-safety Δ4). mu makes starting gradle and recording it one step, so a signal
// either finds gradle recorded or stops it from starting.
type gradleRun struct {
	mu       sync.Mutex
	proc     *os.Process
	done     chan struct{} // closed when gradle has ended
	stopping bool          // a signal arrived: no gradle starts any more
}

// runTracked starts cmd, records it for the signal handler while it runs, and waits for it. The wait has no
// WaitDelay: a child gradle leaves holding the output open is waited for, as before; only the signal handler's
// wait is bounded (stopGradle).
func (b *build) runTracked(cmd *exec.Cmd) error {
	b.gradle.mu.Lock()
	if b.gradle.stopping {
		b.gradle.mu.Unlock()
		return errInterrupted
	}
	if err := cmd.Start(); err != nil {
		b.gradle.mu.Unlock()
		return err
	}
	done := make(chan struct{})
	b.gradle.proc, b.gradle.done = cmd.Process, done
	b.gradle.mu.Unlock()
	err := cmd.Wait()
	b.gradle.mu.Lock()
	b.gradle.proc, b.gradle.done = nil, nil
	b.gradle.mu.Unlock()
	close(done)
	return err
}

// stopGradle keeps any later gradle from starting, passes sig on to a running one and waits for it to end;
// one still running after gradleStopWait is killed, and the wait after the kill is bounded too. The signal
// reaches the gradle the run started (the wrapper's client); a gradle daemon, used outside a mirror home,
// cancels its build on its own. What gradle itself started (a single-use daemon) is ended once gradle has
// (procs.go). With no gradle running it does nothing.
func (b *build) stopGradle(sig syscall.Signal) {
	b.gradle.mu.Lock()
	b.gradle.stopping = true
	proc, done := b.gradle.proc, b.gradle.done
	b.gradle.mu.Unlock()
	if proc == nil {
		return
	}
	kin := descendants(proc.Pid) // read before gradle ends: its children are children of init after that
	defer killAll(kin)           // a job gradle left running must not install a jar after the restore (procs.go)
	_ = proc.Signal(sig)         // a gradle that already ended is not an error here
	wait := b.stopWait()
	select {
	case <-done:
		return
	case <-time.After(wait):
	}
	_ = proc.Kill()
	select {
	case <-done:
	case <-time.After(wait):
	}
}
