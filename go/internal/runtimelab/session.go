package runtimelab

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// step is one line of an n4call calls file.
type step struct {
	Tool    string         `json:"tool"`
	Args    map[string]any `json:"args"`
	Write   bool           `json:"write,omitempty"`
	Execute bool           `json:"execute,omitempty"` // a destructive write's own explicit step
}

// line is one answer of n4call, stamped with the milliseconds since the run began when it arrived.
type line struct {
	Tool   string          `json:"tool"`
	Phase  string          `json:"phase"`
	Error  bool            `json:"error"`
	Result json.RawMessage `json:"result"`
	AtMs   int64           `json:"at_ms"`
}

// session is one n4call run: the lines it answered, how it ended and when.
type session struct {
	Label    string `json:"label"`
	Prefix   string `json:"credential_env"`
	ExitCode int    `json:"exit_code"`
	StartMs  int64  `json:"start_ms"`
	EndMs    int64  `json:"end_ms"`
	TimedOut bool   `json:"timed_out"`
	Lines    []line `json:"lines"`
	Stderr   string `json:"stderr"`
}

// sessionOpts are what differs between sessions: the account, whether writes execute, a per-line hook.
type sessionOpts struct {
	prefix      string
	execute     bool
	destructive bool
	onLine      func(n int, l line) // called as each line arrives (n counts from 1)
}

// session runs the steps in one n4call session against the lab station and waits for it to end.
func (r *run) session(label string, steps []step, so sessionOpts) *session {
	s := &session{Label: label, Prefix: so.prefix, StartMs: r.now()}
	steps = append([]step{{Tool: "n4_connect", Args: map[string]any{"station": r.o.station}}}, steps...)
	f, err := os.CreateTemp(r.work, label+"-*.calls")
	if err != nil {
		s.ExitCode, s.Stderr = 127, err.Error()
		return s
	}
	for _, st := range steps {
		b, _ := json.Marshal(st)
		f.Write(append(b, '\n'))
	}
	f.Close()
	args := []string{"--calls", f.Name(), "--call-timeout", strconv.Itoa(r.o.timeoutS)}
	if so.execute {
		args = append(args, "--execute")
	}
	if so.destructive {
		args = append(args, "--allow-destructive")
	}
	cmd := exec.CommandContext(context.Background(), r.o.n4call, append(append(args, "--"), r.server(so.prefix)...)...)
	var errb bytes.Buffer
	cmd.Stderr = &errb
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		s.ExitCode, s.Stderr = 127, "n4call did not start"
		return s
	}
	var mu sync.Mutex
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var l line
		if json.Unmarshal(sc.Bytes(), &l) != nil {
			continue
		}
		l.AtMs = r.now()
		mu.Lock()
		s.Lines = append(s.Lines, l)
		n := len(s.Lines)
		mu.Unlock()
		if so.onLine != nil {
			so.onLine(n, l)
		}
	}
	err = cmd.Wait()
	s.EndMs, s.ExitCode = r.now(), exitCode(err)
	s.Stderr = strings.TrimSpace(errb.String())
	s.TimedOut = s.ExitCode != 0 && strings.Contains(s.Stderr, "timeout waiting for")
	return s
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() >= 0 {
		return ee.ExitCode()
	}
	return 1
}

// now is the milliseconds since the run began (one clock for every session, so timelines compare).
func (r *run) now() int64 { return time.Since(r.t0).Milliseconds() }

// server is the mcp-n4 command line after "--": explicit write scope, the lab station, the account's prefix.
func (r *run) server(prefix string) []string {
	o := r.o
	args := []string{o.mcpN4, "--allow-writes", "--write-scope", o.parent, "--station", o.station + "=" + o.url}
	if o.tierB {
		args = append(args, "--allow-tier-b", o.station)
	}
	if o.insecure {
		args = append(args, "--insecure-tls", o.station)
	}
	if prefix != "" && prefix != "MCP_N4" {
		args = append(args, "--credential-env", prefix)
	}
	return append(args, o.serverArgs...)
}
