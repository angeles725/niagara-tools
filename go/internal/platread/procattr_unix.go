//go:build unix

package platread

import (
	"os/exec"
	"syscall"
)

// ownGroup starts cmd in a process group of its own and makes cancellation kill that whole group, so the JVM
// plat.exe or a WSL interop wrapper starts cannot outlive the timeout.
func ownGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
}
