package livewrite

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// lwc is one invocation: its options, the spec, and the state of a real run.
type lwc struct {
	s    cli.Stdio
	opt  options
	plan *plan
	t    target

	work       string   // the work dir of a real run, kept when anything is left behind
	server     []string // the mcp-n4 command line after "--"
	bound      string   // while set (the cleanup sets it) every n4call runs under timeout(1)
	ctx        context.Context
	sig        atomic.Int32 // the exit code of the signal caught: 130, 143 or 129; 0 for none
	started    bool         // the fixture was started: the cleanup rolls it back
	pass, fail int
	mu         sync.Mutex
}

// Main implements live-write-check.sh; the script's header carries the spec format and the exit codes.
func Main(args []string, s cli.Stdio) int {
	l := &lwc{s: s}
	if code, done := l.parse(args); done {
		return code
	}
	if !timeoutOK(l.opt.cleanupTimeout) {
		return l.die(ExitUsage, "the cleanup timeout must be a number of seconds above 0 (--cleanup-timeout or LWC_CLEANUP_TIMEOUT), got: %s",
			l.opt.cleanupTimeout)
	}
	if _, err := exec.LookPath("jq"); err != nil {
		return l.die(ExitEnv, "jq is not on PATH (it reads the spec and builds the calls file)")
	}
	var code int
	if l.plan, code = l.loadSpec(); l.plan == nil {
		return code
	}
	if !l.opt.run {
		l.resolveTools()
		l.printPlan()
		return ExitOK
	}
	if l.t, code = l.refusals(); code != 0 {
		return code
	}
	return l.realRun()
}

// watchSignals turns INT, TERM and HUP into an exit code the run checks between steps (as the shell's traps did)
// and cancels what is running; ignore makes the cleanup deaf to them.
func (l *lwc) watchSignals() (ignore func()) {
	ctx, cancel := context.WithCancel(context.Background())
	l.ctx = ctx // the goroutine below holds its own cancel: the cleanup replaces l.ctx while it runs
	ch := make(chan os.Signal, 4)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	codes := map[os.Signal]int32{syscall.SIGINT: 130, syscall.SIGTERM: 143, syscall.SIGHUP: 129}
	go func() {
		for sg := range ch {
			l.sig.CompareAndSwap(0, codes[sg])
			cancel()
		}
	}()
	return func() { signal.Ignore(syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP) }
}

// interrupted is the exit code of the signal caught, 0 for none.
func (l *lwc) interrupted() int { return int(l.sig.Load()) }

// realRun is a real run after every refusal passed: start state, fixture, checks, then the cleanup in every case.
func (l *lwc) realRun() int {
	o := &l.opt
	l.server = []string{o.mcpN4, "--allow-writes", "--write-scope", ord(l.plan.scrPath)}
	for _, t := range l.plan.targets {
		l.server = append(l.server, "--write-scope", ord(t))
	}
	l.server = append(l.server, "--station", l.t.station+"="+l.t.url)
	if o.stateDir != "" {
		l.server = append(l.server, "--state-dir", o.stateDir)
	}
	if o.insecure {
		// --insecure-tls is the operator's explicit choice for this lab run, so the credential opt-in follows it.
		l.server = append(l.server, "--insecure-tls", l.t.station, "--allow-insecure-tls-credentials", l.t.station)
	}
	if o.credPrefix != "MCP_N4" {
		l.server = append(l.server, "--credential-env", o.credPrefix)
	}
	l.server = append(l.server, o.serverArgs...)
	tmp := l.s.Env("TMPDIR")
	if tmp == "" {
		tmp = "/tmp"
	}
	var err error
	if l.work, err = os.MkdirTemp(tmp, prog+".*"); err != nil {
		return l.die(ExitEnv, "cannot make a work dir")
	}
	ignore := l.watchSignals()
	rc := l.steps()
	ignore()
	return l.cleanup(rc)
}

// steps is the run proper: it returns the exit code before the cleanup, a signal's code first.
func (l *lwc) steps() int {
	l.say("module %s on station %s (confirmed with --i-own-this-station): start state, fixture, checks, cleanup", l.plan.module, l.t.station)
	ok := l.snapshot("start")
	if rc := l.interrupted(); rc != 0 || !ok {
		return orCode(rc, ExitFail)
	}
	data, _ := os.ReadFile(filepath.Join(l.work, "start.state"))
	l.say("start state recorded (%d reads)", bytes.Count(data, []byte("\n")))

	l.started = true
	up, upOut := filepath.Join(l.work, "up.calls"), filepath.Join(l.work, "up.out")
	writeCalls(up, l.plan.callsUp(l.t.station))
	rc := l.n4call(up, upOut, "--execute")
	if sig := l.interrupted(); sig != 0 {
		return sig
	}
	if rc != 0 {
		l.err("the fixture could not be made (see %s/n4call.err); rolling back what was made", l.work)
		return ExitFail
	}
	made, verified := fixtureVerdict(upOut)
	if !verified {
		l.err("a fixture write did not read back verified; rolling back")
		return ExitFail
	}
	l.say("fixture made: %d batches", made)
	return l.runChecks()
}

func (l *lwc) runChecks() int {
	l.say("checks:")
	for _, c := range list(orDefault(get(l.plan.spec, "checks"), []any{})) {
		if sig := l.interrupted(); sig != 0 {
			return sig
		}
		l.runCheck(c)
	}
	for _, r := range list(orDefault(get(l.plan.spec, "races"), []any{})) {
		if sig := l.interrupted(); sig != 0 {
			return sig
		}
		l.runRace(r)
	}
	if sig := l.interrupted(); sig != 0 {
		return sig
	}
	l.say("%d checks: %d passed, %d failed", l.pass+l.fail, l.pass, l.fail)
	if l.fail > 0 {
		return ExitFail
	}
	return ExitOK
}

func orCode(a, b int) int {
	if a != 0 {
		return a
	}
	return b
}

// fixtureVerdict is how many writes the fixture run executed and whether there was one and every one read back verified.
func fixtureVerdict(upOut string) (made int, verified bool) {
	data, _ := os.ReadFile(upOut)
	verified = true
	for _, ln := range bytes.Split(data, []byte("\n")) {
		if len(bytes.TrimSpace(ln)) == 0 {
			continue
		}
		v, err := decode(ln)
		if err != nil {
			return made, false
		}
		if get(v, "phase") == "execute" {
			made++
			verified = verified && get(get(v, "result"), "verdict") == "verified"
		}
	}
	return made, made > 0 && verified
}
