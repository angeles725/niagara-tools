package reportmodule

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules"
)

// A lint member of the kit's own toolbelt is a bash wrapper whose last line is `exec "$BIN" lint-<x> "$@"` on the
// n4lint binary: starting bash, sourcing go-tool.sh and walking go/ for a stale binary cost about 39 ms per member
// before the rule ran (issue #1503). Such a member runs here, in this process, on the same rule and the same
// engine; any other member, and every member of a stubbed toolbelt, still runs as its script.

// member runs <tb>/<script>.sh with args, like the shell's `out=$("$TOOLBELT/<script>.sh" args 2>&1)`; a plain
// n4lint wrapper of the kit's own toolbelt runs in this process instead.
func (x runner) member(script string, args ...string) (string, int, bool) {
	if rule := x.inProcessRule(script, args); rule != "" {
		return x.runInProcess(rule, args)
	}
	return x.run("", x.tb+"/"+script+".sh", args...)
}

// inProcessSkip lists the lint members that read the process environment themselves (os.Getenv), which an
// in-process run would take from this process and not from the members' environment.
var inProcessSkip = map[string]bool{ntplScript: true}

// plainWrapper matches the wrapper's one exec line: n4lint's rule name and the caller's arguments, nothing added.
var plainWrapper = regexp.MustCompile(`(?m)^exec "\$BIN" (lint-[a-z0-9-]+) "\$@"$`)

// n4lintTool is the line that makes the wrapper's binary n4lint (a wrapper of another Go command has another name).
const n4lintTool = `BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3`

var (
	lintOnce sync.Once
	lintMain cli.Main
	lintIDs  map[string]bool
)

func lintCommand() (cli.Main, map[string]bool) {
	lintOnce.Do(func() {
		specs := rules.All()
		lintMain, lintIDs = lint.Command(specs...), map[string]bool{}
		for _, sp := range specs {
			lintIDs[sp.ID()] = true
		}
	})
	return lintMain, lintIDs
}

// inProcessRule is the n4lint rule the wrapper <tb>/<script>.sh runs, or "" when this member must run as its
// script: the toolbelt is not the kit's own (its report-module.sh is not the wrapper's neighbour once the links
// are followed, as in a stubbed copy), the script is no plain n4lint wrapper, or an argument asks for its help.
func (x runner) inProcessRule(script string, args []string) string {
	if inProcessSkip[script] || !strings.HasPrefix(script, "lint-") || x.tb == "" {
		return ""
	}
	for _, a := range args {
		if a == "-h" || a == "--help" {
			return ""
		}
	}
	real, err := filepath.EvalSymlinks(filepath.Join(x.tb, script+".sh"))
	if err != nil {
		return ""
	}
	if own, err := filepath.EvalSymlinks(filepath.Join(x.tb, "report-module.sh")); err != nil || filepath.Dir(own) != filepath.Dir(real) {
		return ""
	}
	b, err := os.ReadFile(real)
	if err != nil || !strings.Contains(string(b), n4lintTool) {
		return ""
	}
	m := plainWrapper.FindAllStringSubmatch(string(b), -1)
	if _, ids := lintCommand(); len(m) != 1 || !ids[m[0][1]] {
		return ""
	}
	return m[0][1]
}

// runInProcess runs the n4lint rule with args and returns what run returns for a script: stdout and stderr
// interleaved, the exit status, and false when the output passed the bound. A rule that panics is an environment
// fault (exit 3), never a crash of the whole report.
func (x runner) runInProcess(rule string, args []string) (out string, code int, ok bool) {
	w := &capWriter{max: x.bound()}
	getenv := func(name string) string {
		for i := len(x.env) - 1; i >= 0; i-- {
			if v, found := strings.CutPrefix(x.env[i], name+"="); found {
				return v
			}
		}
		return ""
	}
	func() {
		defer func() {
			if p := recover(); p != nil {
				fmt.Fprintf(w, "%s: internal error: %v\n", rule, p)
				code = 3
			}
		}()
		main, _ := lintCommand()
		code = main(append([]string{rule}, args...), cli.Stdio{Out: w, Err: w, Getenv: getenv})
	}()
	return trimOutput(w.b.Bytes()), code, w.dropped == 0
}
