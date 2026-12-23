// Package n4kit is the kit's one entry command: a thin dispatcher over the existing tools (scaffold-module,
// build, ng-deploy, report-module, kit-state), never a re-implementation. Arguments pass through unchanged and
// each tool's exit code is kept (with --shared-exit it is mapped through the one table in exitcodes.go). Run it
// through toolbelt/n4kit.sh, which builds the binary on demand and exports the kit root.
package n4kit

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// RootEnv names the kit root (the build-n4-module-kit directory); toolbelt/n4kit.sh exports its own ../.
const RootEnv = "N4KIT_ROOT"

const usage = "usage: n4kit [--shared-exit] <verb> [args...]   (n4kit --help lists the verbs)\n"

// Main implements `n4kit`. Exits: the tool's own code (or its shared code under --shared-exit) · 2 usage or an
// unknown verb · 3 no kit root or the tool is missing · 69 the verb has no command yet.
func Main(args []string, s cli.Stdio) int {
	if len(args) > 0 && args[0] == "--plan-json" { // opt-in, read-only: never runs a tool (plan.go)
		return planJSON(args[1:], s)
	}
	if len(args) > 0 && args[0] == "--context-json" { // opt-in, read-only: no tool, no model (context.go)
		return contextJSON(args[1:], s, nil)
	}
	shared := false
	if len(args) > 0 && args[0] == "--shared-exit" {
		shared, args = true, args[1:]
	}
	if len(args) == 0 {
		fmt.Fprint(s.Err, usage)
		return 2
	}
	name, rest := args[0], args[1:]
	switch name {
	case "--help", "-h", "help":
		return help(rest, s)
	case "exit-codes":
		return exitCodes(rest, s)
	case "completion":
		return completion(rest, s)
	}
	v, ok := findVerb(name)
	if !ok {
		return unknown(name, s)
	}
	root := s.Env(RootEnv)
	if root == "" {
		fmt.Fprintf(s.Err, "n4kit: %s is unset (run toolbelt/n4kit.sh)\n", RootEnv)
		return 3
	}
	path, found := v.resolve(filepath.Dir(filepath.Clean(root)))
	if !found && v.issue != "" {
		fmt.Fprintf(s.Err, "n4kit: %s: not yet available (%s)\n", name, v.issue)
		return ExitUnavailable
	}
	if !found {
		fmt.Fprintf(s.Err, "n4kit: %s: tool not found: %s\n", name, path)
		return 3
	}
	code := runTool(path, rest, s)
	if shared {
		return Shared(name, code)
	}
	return code
}

func unknown(name string, s cli.Stdio) int {
	fmt.Fprintf(s.Err, "n4kit: unknown verb %q (n4kit --help lists the verbs)\n", name)
	return 2
}

// runTool runs path with args, its stdin and the process environment, and returns its exit code.
func runTool(path string, args []string, s cli.Stdio) int {
	cmd := exec.Command(path, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, s.Out, s.Err
	err := cmd.Run()
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) && ee.ExitCode() >= 0 {
		return ee.ExitCode()
	}
	fmt.Fprintf(s.Err, "n4kit: %s: %v\n", filepath.Base(path), err)
	return 3
}
