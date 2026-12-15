package runtimelab

import (
	"os/exec"
	"strings"
	"sync"
	"time"
)

// jcmdMax bounds the thread dump kept in a report, in bytes.
const jcmdMax = 200000

// jcmdAfter runs `jcmd PID Thread.print` after delay and stores what it printed in out ("jcmd" of the observations);
// the returned wait function joins it. Without --jcmd and --jvm-pid it does nothing: jcmd needs the host of the JVM.
func (r *run) jcmdAfter(delay time.Duration, out map[string]any) (wait func()) {
	if r.o.jcmd == "" || r.o.jvmPID == "" {
		return func() {}
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(delay)
		res := map[string]any{"pid": r.o.jvmPID, "taken_at_ms": r.now()}
		data, err := exec.Command(r.o.jcmd, r.o.jvmPID, "Thread.print").CombinedOutput()
		text := string(data)
		if len(text) > jcmdMax {
			text, res["truncated"] = text[:jcmdMax], true
		}
		res["thread_print"] = strings.TrimSpace(text)
		if err != nil {
			res["error"] = err.Error()
		}
		out["jcmd"] = res
	}()
	return wg.Wait
}
