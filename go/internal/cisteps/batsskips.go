package cisteps

import (
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/checkbatsskips"
	"github.com/angeles725/niagara-tools/go/internal/cli"
)

const (
	skipAllowlist = "tests/bats-skip-allowlist.txt"
	skipsUsage    = "usage: ci-steps bats-skips [--range <from>..<to>]\n"
)

// batsSkipsMain implements `ci-steps bats-skips [--range <from>..<to>]`, the --changed twin of CI's
// scripts/check-bats-skips.sh: CI matches the skip reasons a bats run printed against tests/bats-skip-allowlist.txt;
// this matches the reasons the changed files spell (a static scan: checkbatsskips.StaticSkips) with the same
// matcher. A reason is checked when the change adds it (it is not in the file's base text), or when it is one the
// base allowlist allowed and the changed allowlist no longer does: a skip that was never listed and is not touched
// (one that must never skip in CI) stays quiet. A reason built from variables is reported as unchecked, not a failure.
// Exit 0 clean, 1 an unlisted reason, 2 usage, 3 git, an unreadable file or an allowlist that is not the dialect.
func batsSkipsMain(args []string, s cli.Stdio) int {
	fl := flag.NewFlagSet("ci-steps bats-skips", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	rng := fl.String("range", "", "")
	if err := fl.Parse(args); err != nil || fl.NArg() != 0 {
		fmt.Fprint(s.Err, skipsUsage)
		return ExitBad
	}
	env := func(format string, a ...any) int {
		fmt.Fprintf(s.Err, "check-bats-skips: "+format+"\n", a...)
		return ExitEnv
	}
	set, err := listChanges(*rng, s.Err)
	if err != nil {
		return env("%v", err)
	}
	allowChanged := slices.Contains(set.paths, skipAllowlist) || slices.Contains(set.deleted, skipAllowlist)
	scope := set.paths
	if allowChanged { // every skip of the tree is read against the changed list
		if scope, err = set.allFiles(); err != nil {
			return env("%v", err)
		}
	}
	var files []string
	for _, f := range scope {
		if strings.HasPrefix(f, "tests/") && isLintedBats(f) {
			files = append(files, f)
		}
	}
	if len(files) == 0 && !allowChanged {
		fmt.Fprint(s.Out, "check-bats-skips: no changed tests/*.bats and no allowlist change; nothing to check\n")
		return 0
	}
	text, err := set.read(skipAllowlist)
	if err != nil && !slices.Contains(set.deleted, skipAllowlist) {
		if all, lerr := set.allFiles(); lerr == nil && !slices.Contains(all, skipAllowlist) {
			fmt.Fprintf(s.Out, "check-bats-skips: no %s in this tree; nothing to check\n", skipAllowlist)
			return 0
		}
	}
	if err != nil {
		return env("cannot read %s: %v", skipAllowlist, err)
	}
	allow, fault := checkbatsskips.ParseAllowlist(string(text))
	if fault != "" {
		return env("%s", fault)
	}
	oldAllow := baseAllowlist(set)
	examined, unlisted, unchecked := 0, 0, 0
	for _, f := range files {
		body, err := set.read(f)
		if err != nil {
			return env("%v", err)
		}
		before, _ := set.readBase(f)
		known := map[string]int{}
		for _, b := range checkbatsskips.StaticSkips(before) {
			known[b.Reason]++
		}
		for _, sk := range checkbatsskips.StaticSkips(string(body)) {
			added := known[sk.Reason] == 0
			known[sk.Reason]--
			switch {
			case !sk.Checked:
				if added {
					unchecked++
					fmt.Fprintf(s.Out, "unchecked skip: %s:%d — %s (built from variables)\n", f, sk.Line, sk.Reason)
				}
			case added || (allowChanged && oldAllow.Allows(sk.Reason)):
				examined++
				if !allow.Allows(sk.Reason) {
					unlisted++
					fmt.Fprintf(s.Out, "UNLISTED skip: %s:%d — %s\n", f, sk.Line, sk.Reason)
				}
			}
		}
	}
	if unlisted > 0 {
		fmt.Fprintf(s.Err, "check-bats-skips: %d of %d changed skip(s) match no line of %s\n", unlisted, examined, skipAllowlist)
		return 1
	}
	note := ""
	if unchecked > 0 {
		note = fmt.Sprintf(" (%d unchecked)", unchecked)
	}
	fmt.Fprintf(s.Out, "check-bats-skips: %d changed skip(s), all allowlisted%s\n", examined, note)
	return 0
}

// baseAllowlist is the allowlist where the change started; one that was absent or is not the dialect allows nothing.
func baseAllowlist(set changeSet) checkbatsskips.Allowlist {
	text, ok := set.readBase(skipAllowlist)
	if !ok {
		return nil
	}
	allow, fault := checkbatsskips.ParseAllowlist(text)
	if fault != "" {
		return nil
	}
	return allow
}
