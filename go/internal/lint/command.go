package lint

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

const usage = "usage: n4lint <rule>[,<rule>...] <args>... | n4lint --all [--strict] [--] <src-root>..."

// Command is the n4lint entry point over specs. "n4lint <rule> <args>..." runs one rule with the
// command line its Spec declares and the usage line and message prefix of its toolbelt wrapper; "n4lint <rule>,<rule>..."
// and "n4lint --all" run several rules over one walk with the n4lint contract (several roots and
// --strict, n4lint prefix), in the requested (or registry) order with each rule's rows contiguous. --all takes source
// roots, so it leaves out every RootRule (whose root is a module root, e.g. lint-structure's): such a
// rule runs only by name. Usage errors exit the spec's UsageExit (3 by default, always 3 for a rule list
// or --all), environment errors 3. A duplicate rule ID or a spec that is not exactly one of Rule,
// TreeRule and RootRule panics (a registration bug).
func Command(specs ...Spec) cli.Main {
	byID := map[string]Spec{}
	for _, sp := range specs {
		if err := sp.validate(); err != nil {
			panic(err.Error())
		}
		if _, dup := byID[sp.ID()]; dup {
			panic("lint: duplicate rule ID " + sp.ID())
		}
		byID[sp.ID()] = sp
	}
	return func(args []string, s cli.Stdio) int {
		if len(args) == 0 {
			fmt.Fprintln(s.Err, usage)
			return 3
		}
		if args[0] == "-h" || args[0] == "--help" {
			fmt.Fprintf(s.Out, "%s\nrules:\n", usage)
			for _, sp := range specs {
				fmt.Fprintln(s.Out, sp.ID())
			}
			return 0
		}
		selected, ok := pick(specs, byID, args[0], s.Err)
		if !ok {
			return 3
		}
		alone := len(selected) == 1 && args[0] != "--all"
		line, name := Spec{ManyRoots: true, Usage: usage}, "n4lint"
		if alone {
			line = selected[0]
			name = line.ID()
		}
		a, err := Parse(line, name, args[1:])
		var ue *UsageError
		switch {
		case errors.Is(err, ErrHelp):
			fmt.Fprintln(s.Out, line.Usage)
			return 0
		case errors.As(err, &ue):
			fmt.Fprint(s.Err, err)
			return line.usageExit()
		case err != nil:
			fmt.Fprint(s.Err, err)
			return 3
		}
		if alone {
			selected[0] = line.withInts(a)
			if c, ok := selected[0].rule().(Configurer); ok {
				r, err := c.Configure(a)
				if err != nil {
					fmt.Fprint(s.Err, err)
					return ExitCode(err, 3)
				}
				selected = []Spec{selected[0].withRule(r)}
			}
		}
		return Run(selected, name, a, s)
	}
}

// pick is the specs rules names, "--all" or a comma-separated list of IDs; ok is false, and the reason written to
// errw, for a list that cannot run.
func pick(specs []Spec, byID map[string]Spec, rules string, errw io.Writer) (selected []Spec, ok bool) {
	if rules == "--all" {
		for _, sp := range specs {
			if sp.Root == nil && !sp.ModuleRoot && sp.FileOperand == "" { // --all runs on source roots
				sp.EmptyOK = sp.EmptyOK || sp.OptionalInAll
				selected = append(selected, sp)
			}
		}
		return selected, true
	}
	for _, id := range strings.Split(rules, ",") {
		sp, ok := byID[id]
		if !ok {
			fmt.Fprintf(errw, "n4lint: unknown rule: %s\n%s\n", id, usage)
			return nil, false
		}
		selected = append(selected, sp)
	}
	for _, sp := range selected {
		if sp.FileOperand != "" && len(selected) > 1 {
			fmt.Fprintf(errw, "n4lint: %s runs only alone (it takes a %s operand)\n%s\n", sp.ID(), sp.FileOperand, usage)
			return nil, false
		}
	}
	return selected, true
}
