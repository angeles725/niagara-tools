package runtimelab

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

const usageText = `usage: runtime-lab [--dry-run] [--only N]... [--out DIR]
       runtime-lab --run --station NAME --url URL --i-understand-this-writes [--allow-station]
                   [--lab-parent ORD] [--credential-env PREFIX] [--credential-env-b PREFIX] [--only N]...
                   [--sleep-ms N] [--hold-ms N] [--gap-ms N] [--settle-ms N] [--call-timeout SECONDS]
                   [--jcmd BIN --jvm-pid PID] [--allow-tier-b] [--insecure-tls] [--server-arg ARG]...
                   [--n4call BIN] [--mcp-n4 BIN] [--out DIR]
Runs the lab experiments of build-n4-module-kit/labs on a LAB station through the mcp-n4 write tools. --dry-run (the
default) prints the plan and contacts nothing. --run needs --station NAME, --url URL and --i-understand-this-writes,
and a station name with lab, test or prueba in it unless --allow-station is given. --only N (1 to 6) selects an
experiment. The report is one exp-N.json per experiment, summary.json and checklist.md in --out
(default runtime-lab-report). Experiments 4 and 6 cannot be run by a script: the checklist says what to do.
Exit: 0 done, 1 setup, experiment or cleanup failed, 2 usage, 3 environment, 4 refused.
`

// run is one invocation.
type run struct {
	s       cli.Stdio
	o       options
	t0      time.Time
	work    string   // the directory of the calls files, removed at the end
	batches []string // the component creations to roll back
}

// Main implements runtime-lab.
func Main(args []string, s cli.Stdio) int {
	o, help, err := parse(args)
	if help {
		fmt.Fprint(s.Out, usageText)
		return ExitOK
	}
	r := &run{s: s, o: o, t0: time.Now()}
	if err != nil {
		fmt.Fprint(s.Err, usageText)
		return r.die(ExitUsage, "%s", err)
	}
	if !o.run {
		r.printPlan()
		return ExitOK
	}
	r.o.n4call, r.o.mcpN4 = tool(o.n4call, "n4call"), tool(o.mcpN4, "mcp-n4")
	if code := r.refusals(); code != 0 {
		return code
	}
	var werr error
	if r.work, werr = os.MkdirTemp("", prog+".*"); werr != nil {
		return r.die(ExitEnv, "cannot make a work dir: %v", werr)
	}
	defer os.RemoveAll(r.work)
	return r.execute()
}

// tool is the given path, else the binary next to this one, in ./bin, or on PATH ("" when none).
func tool(given, name string) string {
	if given != "" {
		return given
	}
	var cands []string
	if exe, err := os.Executable(); err == nil {
		cands = append(cands, filepath.Join(filepath.Dir(exe), name))
	}
	cands = append(cands, filepath.Join("bin", name))
	for _, c := range cands {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	p, _ := exec.LookPath(name)
	return p
}

// execute is a real run after every refusal passed: start state, setup, the experiments, then the cleanup in every
// case.
func (r *run) execute() int {
	if !r.automated() {
		r.say("only checklist experiments selected: the station is not contacted")
		if err := r.files(nil, "not contacted"); err != nil {
			r.warn("cannot write the report: %v", err)
			return ExitFail
		}
		return ExitOK
	}
	r.say("station %s: start state, 4 lab components under %s, experiments, rollback", r.o.station, r.o.parent)
	start, startOK := r.children("start")
	var reps []*report
	code := ExitOK
	if r.setup() {
		reps = r.experiments()
		for _, rp := range reps {
			if rp.Status == stFailed {
				code = ExitFail
			}
		}
	} else {
		code = ExitFail
	}
	if failed := r.cleanup(); len(failed) > 0 {
		r.warn("NOT rolled back: batches %v; remove the lab components by hand", failed)
		code = ExitFail
	}
	end := r.endState(start, startOK)
	if end != "equals start state" {
		code = ExitFail
	}
	if err := r.files(reps, end); err != nil {
		r.warn("cannot write the report: %v", err)
		return ExitFail
	}
	return code
}

// automated is true when at least one selected experiment is one the runner runs.
func (r *run) automated() bool {
	for _, e := range catalog(&r.o) {
		if e.manual == "" && r.o.wants(e.n) {
			return true
		}
	}
	return false
}

// experiments runs the selected automated experiments in gap order.
func (r *run) experiments() (reps []*report) {
	run := map[int]func(experiment) *report{1: r.exp1, 2: r.exp2, 3: r.exp3, 5: r.exp5}
	for _, e := range catalog(&r.o) {
		if f := run[e.n]; f != nil && r.o.wants(e.n) {
			r.say("experiment %s: %s", e.gap(), e.title)
			reps = append(reps, f(e))
		}
	}
	return reps
}
