// Package livewrite is toolbelt/live-write-check.sh (issue #1501): it runs a dashboard module's write-API checks against
// a fixture that it makes and removes. The shell script is a launcher; its header is the contract (the spec file, the
// options, the exit codes) and tests/live-write-check.bats runs the pair end to end on fake binaries.
package livewrite

import (
	"fmt"
	"regexp"
)

// Exit codes.
const (
	ExitOK      = 0
	ExitFail    = 1 // a check failed, the fixture could not be made or removed, or the end state differs
	ExitUsage   = 2
	ExitEnv     = 3
	ExitRefused = 4 // no --i-own-this-station for this station
)

const prog = "live-write-check"

const usageText = `usage: live-write-check.sh --spec FILE [--show-calls]
       live-write-check.sh --spec FILE --run --station NAME=URL --i-own-this-station NAME --env-file FILE
                           [--insecure-tls] [--state-dir DIR] [--credential-env PREFIX] [--cleanup-timeout SECONDS]
                           [--server-arg ARG]... [--n4call BIN] [--mcp-n4 BIN] [--curl BIN]
Without --run it prints the fixture plan and contacts nothing. See the header of this script for the spec format.
`

type options struct {
	spec, station, own, envFile, stateDir, credPrefix string
	run, showCalls, insecure                          bool
	cleanupTimeout                                    string
	serverArgs                                        []string
	n4call, mcpN4, curl                               string // the binaries: "" until a flag or go_tool_bin gives them
}

var (
	number = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)
	zero   = regexp.MustCompile(`^0+(\.0+)?$`)
)

// valueOptions are the options that take the next argument.
var valueOptions = map[string]bool{"--spec": true, "--station": true, "--i-own-this-station": true, "--env-file": true,
	"--state-dir": true, "--credential-env": true, "--cleanup-timeout": true, "--server-arg": true, "--n4call": true,
	"--mcp-n4": true, "--curl": true}

// parse reads the command line in order, as the shell loop did: -h stops it at once, a bad argument is exit 2.
// done is true when the run ends here with code.
func (l *lwc) parse(args []string) (code int, done bool) {
	o := &l.opt
	o.credPrefix, o.curl = "MCP_N4", "curl"
	o.cleanupTimeout = l.s.Env("LWC_CLEANUP_TIMEOUT")
	if o.cleanupTimeout == "" {
		o.cleanupTimeout = "60"
	}
	for i := 0; i < len(args); i++ {
		switch arg := args[i]; {
		case arg == "-h" || arg == "--help":
			fmt.Fprint(l.s.Out, usageText)
			return ExitOK, true
		case arg == "--run":
			o.run = true
		case arg == "--show-calls":
			o.showCalls = true
		case arg == "--insecure-tls":
			o.insecure = true
		case valueOptions[arg]:
			if i+1 >= len(args) {
				fmt.Fprint(l.s.Err, usageText)
				return l.die(ExitUsage, "%s needs a value", arg), true
			}
			i++
			o.set(arg, args[i])
		default:
			fmt.Fprint(l.s.Err, usageText)
			return l.die(ExitUsage, "unknown argument: %s", arg), true
		}
	}
	return 0, false
}

func (o *options) set(name, v string) {
	switch name {
	case "--spec":
		o.spec = v
	case "--station":
		o.station = v
	case "--i-own-this-station":
		o.own = v
	case "--env-file":
		o.envFile = v
	case "--state-dir":
		o.stateDir = v
	case "--credential-env":
		o.credPrefix = v
	case "--cleanup-timeout":
		o.cleanupTimeout = v
	case "--server-arg":
		o.serverArgs = append(o.serverArgs, v)
	case "--n4call":
		o.n4call = v
	case "--mcp-n4":
		o.mcpN4 = v
	case "--curl":
		o.curl = v
	}
}

// timeoutOK is true for a number of seconds above 0 (decimals allowed).
func timeoutOK(v string) bool { return number.MatchString(v) && !zero.MatchString(v) }

func (l *lwc) say(format string, a ...any) { fmt.Fprintf(l.s.Out, prog+": "+format+"\n", a...) }
func (l *lwc) err(format string, a ...any) { fmt.Fprintf(l.s.Err, prog+": "+format+"\n", a...) }

// die prints one stderr line and returns code.
func (l *lwc) die(code int, format string, a ...any) int {
	l.err(format, a...)
	return code
}
