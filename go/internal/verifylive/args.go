// Package verifylive is toolbelt/verify-live.sh (issue #1573): after a deploy it checks, through the mcp-n4 server and
// its bench client n4call, that a station really runs the module, and writes the outcome as a receipt in the module's
// BUILD-STATE.md envelope. It only reads: the server is started without --allow-writes and no write tool is called.
package verifylive

import (
	"fmt"
	"regexp"
	"strings"
)

// Exit codes (the launcher header, BUILD-LOOP.md and n4kit's exit-code table carry the same list).
const (
	ExitOK      = 0
	ExitFail    = 1 // a check failed
	ExitUsage   = 2
	ExitEnv     = 3 // no station, no credentials, or no tool to talk to it
	ExitConnect = 4 // the station could not be reached or refused the session
)

const prog = "verify-live"

const usageText = `usage: verify-live.sh --module NAME --station NAME=URL [--module-xml FILE]... [--jar FILE]...
                      [--spec FILE] [--version V] [--module-root DIR | --build-state FILE] [--no-receipt]
                      [--log-window SPAN]
                      [--credential-env PREFIX] [--insecure-tls --allow-insecure-tls-credentials NAME]
                      [--timeout SECONDS] [--server-arg ARG]... [--n4call BIN] [--mcp-n4 BIN]
Read-only live check of a deployed module through mcp-n4: connect; the module is listed with the deployed version;
every type of its module.xml resolves; declared components exist with their slots; no severe log record for the
module's log categories. Receipt: live_verify: <ts> <station> ok|fail <summary> in the module's BUILD-STATE.md.
Credentials come from <PREFIX>_USER and <PREFIX>_PASSWORD (default MCP_N4) in the environment, never from an argument.
exit: 0 ok · 1 a check failed · 2 usage · 3 no station, credentials or tool · 4 connect failed
`

type options struct {
	module, station, spec, version, buildState, root, credPrefix, window, allowInsecure string
	moduleXMLs, jars, serverArgs                                                        []string
	noReceipt, insecure                                                                 bool
	timeout                                                                             int
	n4call, mcpN4                                                                       string
}

var (
	moduleName  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	stationName = regexp.MustCompile(`^[A-Za-z0-9_]+$`)
	windowSpan  = regexp.MustCompile(`^[0-9]+[mhd]$`)
)

// parse reads the command line; done is true when the run ends here with code (--help, or a usage error).
func (v *vl) parse(args []string) (code int, done bool) {
	o := &v.opt
	o.credPrefix, o.window, o.timeout = "MCP_N4", "30m", 180
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch a {
		case "-h", "--help":
			fmt.Fprint(v.s.Out, usageText)
			return ExitOK, true
		case "--no-receipt":
			o.noReceipt = true
			continue
		case "--insecure-tls":
			o.insecure = true
			continue
		}
		dst := o.target(a)
		if dst == nil {
			fmt.Fprint(v.s.Err, usageText)
			return v.die(ExitUsage, "unknown argument: %s", a), true
		}
		if i+1 >= len(args) {
			fmt.Fprint(v.s.Err, usageText)
			return v.die(ExitUsage, "%s needs a value", a), true
		}
		i++
		if a == "--timeout" {
			if _, err := fmt.Sscanf(args[i], "%d", &o.timeout); err != nil || o.timeout < 1 {
				return v.die(ExitUsage, "--timeout wants a number of seconds above 0, got: %s", args[i]), true
			}
			continue
		}
		dst(args[i])
	}
	return 0, false
}

// target is the setter of a value option, nil for a name that is none.
func (o *options) target(name string) func(string) {
	one := map[string]*string{"--module": &o.module, "--station": &o.station, "--spec": &o.spec, "--version": &o.version,
		"--build-state": &o.buildState, "--module-root": &o.root, "--credential-env": &o.credPrefix,
		"--log-window": &o.window, "--allow-insecure-tls-credentials": &o.allowInsecure, "--n4call": &o.n4call,
		"--mcp-n4": &o.mcpN4}
	many := map[string]*[]string{"--module-xml": &o.moduleXMLs, "--jar": &o.jars, "--server-arg": &o.serverArgs}
	switch {
	case one[name] != nil:
		p := one[name]
		return func(v string) { *p = v }
	case many[name] != nil:
		p := many[name]
		return func(v string) { *p = append(*p, v) }
	case name == "--timeout":
		return func(string) {}
	}
	return nil
}

func (v *vl) err(format string, a ...any) { fmt.Fprintf(v.s.Err, prog+": "+format+"\n", a...) }
func (v *vl) say(format string, a ...any) { fmt.Fprintf(v.s.Out, prog+": "+format+"\n", a...) }
func (v *vl) die(code int, format string, a ...any) int {
	v.err(format, a...)
	return code
}

// ord is the station ORD of a slot path.
func ord(path string) string { return "station:|slot:" + path }

func oneLine(s string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(s, "#", "")), " ")
}
