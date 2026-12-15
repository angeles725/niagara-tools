package verifylive

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// reply is the answer to one call: err is the tool error text ("" for an answer), result the decoded reply.
type reply struct {
	err    string
	result map[string]any
}

type outLine struct {
	Tool   string `json:"tool"`
	Error  bool   `json:"error"`
	Result any    `json:"result"`
}

// session is what one n4call run printed.
type session struct {
	lines []outLine
	code  int
	errs  string
}

// connectCall opens the session; every n4call run is one session, so each run starts with it.
func (v *vl) connectCall() call {
	return call{"connect", "n4_connect", map[string]any{"station": v.station, "expected_station": v.station}}
}

// runCalls sends the calls in as few n4call runs as it can: a tool error ends a run (n4call stops at the first), so
// the calls after it go in a new run with a new session. connect is the error text when the session cannot be opened.
func (v *vl) runCalls(work string, calls []call) (replies map[string]reply, connect string) {
	replies = map[string]reply{}
	rest := calls
	for round := 0; len(rest) > 0; round++ {
		ss := v.n4run(work, append([]call{v.connectCall()}, rest...))
		if len(ss.lines) == 0 || ss.lines[0].Tool != "n4_connect" || ss.lines[0].Error {
			msg := ss.errText(0)
			if round > 0 {
				for _, c := range rest {
					replies[c.label] = reply{err: "no answer: the session could not be reopened (" + msg + ")"}
				}
				return replies, ""
			}
			return replies, msg
		}
		answered := ss.lines[1:]
		for i, ln := range answered {
			if i >= len(rest) {
				break
			}
			replies[rest[i].label] = ln.reply()
		}
		n := len(answered)
		if n > len(rest) {
			n = len(rest)
		}
		failed := n > 0 && answered[n-1].Error
		if !failed && n < len(rest) {
			for _, c := range rest[n:] {
				replies[c.label] = reply{err: fmt.Sprintf("no answer (n4call exit %d)", ss.code)}
			}
			return replies, ""
		}
		rest = rest[n:]
	}
	return replies, ""
}

func (l outLine) reply() reply {
	if l.Error {
		return reply{err: textOf(l.Result)}
	}
	m, _ := l.Result.(map[string]any)
	return reply{result: m}
}

func textOf(v any) string {
	if s, ok := v.(string); ok {
		return oneLine(s)
	}
	b, _ := json.Marshal(v)
	return oneLine(string(b))
}

// errText is the tool error of line i, else the first line n4call said on stderr, else its exit code.
func (ss session) errText(i int) string {
	switch {
	case i < len(ss.lines) && ss.lines[i].Error:
		return textOf(ss.lines[i].Result)
	case ss.errs != "":
		return ss.errs
	}
	return fmt.Sprintf("n4call exit %d", ss.code)
}

// n4run writes the calls file, runs n4call on it under the overall timeout and reads its output lines.
func (v *vl) n4run(work string, calls []call) session {
	var b strings.Builder
	for _, c := range calls {
		b.WriteString(c.line() + "\n")
	}
	file := filepath.Join(work, "calls.jsonl")
	if err := os.WriteFile(file, []byte(b.String()), 0o600); err != nil {
		return session{code: 1, errs: err.Error()}
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(v.opt.timeout)*time.Second)
	defer cancel()
	args := append([]string{"--calls", file, "--"}, v.server...)
	cmd := exec.CommandContext(ctx, v.opt.n4call, args...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	ss := session{}
	if err := cmd.Run(); err != nil {
		ss.code = 1
		if ee, ok := err.(*exec.ExitError); ok {
			ss.code = ee.ExitCode()
		}
	}
	sc := bufio.NewScanner(&out)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var ln outLine
		if json.Unmarshal(sc.Bytes(), &ln) == nil {
			ss.lines = append(ss.lines, ln)
		}
	}
	ss.errs = v.scrub(firstLine(errb.String()))
	return ss
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return oneLine(s)
}

// scrub removes the credential values from text that is about to be printed.
func (v *vl) scrub(s string) string {
	for _, k := range []string{"_USER", "_PASSWORD"} {
		if val := v.s.Env(v.opt.credPrefix + k); val != "" {
			s = strings.ReplaceAll(s, val, "***")
		}
	}
	return s
}
