package livewrite

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// n4call runs the bench client on a calls file, its stdout to out and its stderr appended to n4call.err; the server is
// the operator's command line after "--". While bound is set it runs under timeout(1): exit 124 is a timeout, 137 one
// that needed a KILL. It returns the exit code.
func (l *lwc) n4call(calls, out string, flags ...string) int {
	args := append([]string{"--calls", calls}, flags...)
	args = append(append(args, "--"), l.server...)
	name := l.opt.n4call
	if l.bound != "" {
		args = append([]string{"-k", "5", l.bound, name}, args...)
		name = "timeout"
	}
	cmd := exec.Command(name, args...)
	of, err := os.Create(out)
	if err != nil {
		return 1
	}
	defer of.Close()
	ef, _ := os.OpenFile(filepath.Join(l.work, "n4call.err"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	defer ef.Close()
	cmd.Stdout, cmd.Stderr = of, ef
	return l.wait(cmd)
}

// wait runs cmd; a signal caught meanwhile makes it stop at once (the shell waited for it, which the terminal's own
// signal ended).
func (l *lwc) wait(cmd *exec.Cmd) int {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // its own group: a signal to this run ends the whole child tree
	if err := cmd.Start(); err != nil {
		return 127
	}
	done, stop := make(chan struct{}), l.ctx.Done() // read here: the goroutine may outlive this call
	go func() {
		select {
		case <-stop:
			syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		case <-done:
		}
	}()
	err := cmd.Wait()
	close(done)
	var ee *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &ee):
		if ee.ExitCode() < 0 { // killed by a signal: the shell's 128 + n
			return 137
		}
		return ee.ExitCode()
	}
	return 1
}

// writeCalls writes the lines of a calls file.
func writeCalls(path string, lines []string) error {
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
}

// snapshot reads the watched state into <work>/<label>.state: the replies of the reads, keys sorted, session fields and
// the ignored keys dropped, so a start and an end state can be compared.
func (l *lwc) snapshot(label string) bool {
	calls, out := filepath.Join(l.work, label+".calls"), filepath.Join(l.work, label+".out")
	if writeCalls(calls, l.plan.callsSnapshot(l.t.station)) != nil || l.n4call(calls, out) != 0 {
		l.err("the %s-state read failed (see %s/n4call.err)", label, l.work)
		return false
	}
	data, _ := os.ReadFile(out)
	var state bytes.Buffer
	for _, ln := range bytes.Split(data, []byte("\n")) {
		if len(bytes.TrimSpace(ln)) == 0 {
			continue
		}
		v, err := decode(ln)
		if err != nil {
			return false
		}
		if tool := get(v, "tool"); tool == "n4_connect" {
			continue
		}
		b, _ := marshal(map[string]any{"tool": get(v, "tool"), "error": get(v, "error"), "result": drop(get(v, "result"), l.plan.ignoreKeys)})
		state.Write(b)
		state.WriteByte('\n')
	}
	return os.WriteFile(filepath.Join(l.work, label+".state"), state.Bytes(), 0o600) == nil
}

// drop removes the named keys from every object of v.
func drop(v any, keys []string) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, e := range x {
			if !member(strsAny(keys), k) {
				out[k] = drop(e, keys)
			}
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = drop(e, keys)
		}
		return out
	}
	return v
}

func strsAny(xs []string) (out []any) {
	for _, x := range xs {
		out = append(out, x)
	}
	return out
}
