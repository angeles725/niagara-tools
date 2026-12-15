// Package runtimelab is the runner of the lab experiments of build-n4-module-kit/labs (issue #1577): it drives the
// four components of the RuntimeLab test module on a lab station through the mcp-n4 write tools (via n4call, the
// live-write-check pattern) and files one JSON report per experiment. Without --run it only prints the plan.
package runtimelab

import (
	"fmt"
	"strconv"
)

// Exit codes.
const (
	ExitOK      = 0
	ExitFail    = 1 // the setup, an experiment or the cleanup failed
	ExitUsage   = 2
	ExitEnv     = 3 // a binary or a credential is missing
	ExitRefused = 4 // a real run without the confirmation, or on a station that does not look like a lab station
)

const prog = "runtime-lab"

// options is one command line.
type options struct {
	run, dryRun, confirm, allowStation, tierB, insecure bool
	station, url, parent, out, credA, credB             string
	n4call, mcpN4, jcmd, jvmPID                         string
	only                                                []int
	sleepMs, holdMs, gapMs, settleMs, timeoutS          int
	serverArgs                                          []string
}

var valueOptions = map[string]bool{"--station": true, "--url": true, "--lab-parent": true, "--out": true,
	"--credential-env": true, "--credential-env-b": true, "--n4call": true, "--mcp-n4": true, "--jcmd": true,
	"--jvm-pid": true, "--only": true, "--sleep-ms": true, "--hold-ms": true, "--gap-ms": true, "--settle-ms": true,
	"--call-timeout": true, "--server-arg": true}

// parse reads the command line; help is true for -h, and a bad argument is an error for exit 2.
func parse(args []string) (o options, help bool, err error) {
	o = options{parent: "station:|slot:/RuntimeLab", out: "runtime-lab-report", credA: "MCP_N4", sleepMs: 5000,
		holdMs: 4000, gapMs: 50, settleMs: 500, timeoutS: 30}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-h" || a == "--help":
			return o, true, nil
		case a == "--run", a == "--dry-run", a == "--i-understand-this-writes", a == "--allow-station",
			a == "--allow-tier-b", a == "--insecure-tls":
			o.setFlag(a)
		case valueOptions[a]:
			if i+1 >= len(args) {
				return o, false, fmt.Errorf("%s needs a value", a)
			}
			i++
			if err := o.setValue(a, args[i]); err != nil {
				return o, false, err
			}
		default:
			return o, false, fmt.Errorf("unknown argument: %s", a)
		}
	}
	if o.run && o.dryRun {
		return o, false, fmt.Errorf("--dry-run and --run exclude each other")
	}
	return o, false, nil
}

func (o *options) setFlag(a string) {
	switch a {
	case "--run":
		o.run = true
	case "--dry-run":
		o.dryRun = true
	case "--i-understand-this-writes":
		o.confirm = true
	case "--allow-station":
		o.allowStation = true
	case "--allow-tier-b":
		o.tierB = true
	case "--insecure-tls":
		o.insecure = true
	}
}

func (o *options) setValue(a, v string) error {
	strs := map[string]*string{"--station": &o.station, "--url": &o.url, "--lab-parent": &o.parent, "--out": &o.out,
		"--credential-env": &o.credA, "--credential-env-b": &o.credB, "--n4call": &o.n4call, "--mcp-n4": &o.mcpN4,
		"--jcmd": &o.jcmd, "--jvm-pid": &o.jvmPID}
	nums := map[string]*int{"--sleep-ms": &o.sleepMs, "--hold-ms": &o.holdMs, "--gap-ms": &o.gapMs,
		"--settle-ms": &o.settleMs, "--call-timeout": &o.timeoutS}
	switch {
	case strs[a] != nil:
		*strs[a] = v
	case nums[a] != nil:
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || (a == "--call-timeout" && n == 0) {
			return fmt.Errorf("%s needs a whole number of %s, got: %s", a, map[bool]string{true: "seconds above 0",
				false: "milliseconds"}[a == "--call-timeout"], v)
		}
		*nums[a] = n
	case a == "--only":
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 6 {
			return fmt.Errorf("--only takes 1 to 6, got: %s", v)
		}
		o.only = append(o.only, n)
	case a == "--server-arg":
		o.serverArgs = append(o.serverArgs, v)
	}
	return nil
}

// wants is true when experiment n is selected (all of them without --only).
func (o *options) wants(n int) bool {
	for _, k := range o.only {
		if k == n {
			return true
		}
	}
	return len(o.only) == 0
}
