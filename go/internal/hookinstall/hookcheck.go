package hookinstall

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/installtools"
)

const usageText = "Usage: install-hooks.sh [--force] [--uninstall | --check | --ensure]\n"

// exclusiveMode returns the --check or --ensure the command line starts with and the first other option
// given beside it ("" when none): the two modes take no other option.
func exclusiveMode(args []string) (mode, other string) {
	for _, arg := range args {
		if arg == "--check" || arg == "--ensure" {
			mode = arg
			break
		}
	}
	for _, arg := range args {
		if mode != "" && arg != mode && arg != "-h" && arg != "--help" {
			return mode, arg
		}
	}
	return mode, ""
}

// finding is one kit config key whose local value is not the kit's.
type finding struct {
	item configItem
	have string // "" when unset
}

// drift lists the kitConfig keys that are unset or have another value, in table order. A git that cannot
// read the configuration is an error, never "unset".
func drift(s cli.Stdio) ([]finding, error) {
	var out []finding
	for _, item := range kitConfig {
		have, err := installtools.GitConfig(".", s.Err, installtools.Local, item.key)
		if err != nil {
			return nil, err
		}
		if have != item.value {
			out = append(out, finding{item, have})
		}
	}
	return out, nil
}

// quoted renders a config value for a message: unset, or the value in quotes.
func quoted(have string) string {
	if have == "" {
		return "unset"
	}
	return fmt.Sprintf("%q", have)
}

// runCheck is --check: read-only; exit 0 when core.hooksPath and every kitConfig key are the kit's, else
// exit 1 with one line per item that is not, each naming the fix. current is the local core.hooksPath.
func runCheck(current string, s cli.Stdio) int {
	found, err := drift(s)
	if err != nil {
		fmt.Fprintf(s.Err, "%s: cannot read the git config (%v); nothing changed\n", hooksTool, err)
		return 3
	}
	fix := "scripts/install-hooks.sh --ensure"
	if current != hooksDir {
		fix = "scripts/install-hooks.sh"
		if current != "" {
			fix += " --force" // a custom hooksPath is only replaced on request
		}
		fmt.Fprintf(s.Out, "%s: %s is %s (expected %s) — fix: %s\n", hooksTool, hooksPathKey, quoted(current), hooksDir, fix)
	}
	for _, f := range found {
		fmt.Fprintf(s.Out, "%s: %s is %s (expected %q) — fix: %s\n", hooksTool, f.item.key, quoted(f.have), f.item.value, fix)
	}
	if current == hooksDir && len(found) == 0 {
		return 0
	}
	return 1
}

// runEnsure is --ensure: for a clone whose hooks are already active (core.hooksPath is the kit's) write
// the kitConfig keys that are unset or different, one line each; silent when nothing is to do. A clone
// that did not opt in (unset or custom core.hooksPath) is left alone. It never runs .githooks/post-merge:
// that hook calls this mode.
func runEnsure(current string, s cli.Stdio) int {
	if current != hooksDir {
		return 0
	}
	found, err := drift(s)
	if err != nil {
		fmt.Fprintf(s.Err, "%s: cannot read the git config (%v); nothing changed\n", hooksTool, err)
		return 3
	}
	for _, f := range found {
		if _, status := installtools.GitStatus(".", s.Err, "config", "--local", f.item.key, f.item.value); status != 0 {
			return status
		}
		fmt.Fprintf(s.Out, "%s: ensure: set %s\n", hooksTool, f.item.key)
	}
	return 0
}
