package lint

import (
	"errors"
	"slices"
	"strings"
)

// Args is a parsed command line.
type Args struct {
	Strict bool
	Roots  []string
	File   string              // the file of Spec.FileOperand, "" for a rule without one
	Values map[string][]string // every value of each value option (Spec.Options, Spec.IntFlags), in order
	Flags  map[string]bool     // each boolean flag (Spec.Flags) given, nil when none
}

// UsageError is a wrong command line: its text ends with the usage line and its exit code is the spec's
// UsageExit. Every other Parse error but ErrHelp is an environment error (exit 3).
type UsageError struct{ Text string }

func (e *UsageError) Error() string { return e.Text }

// ErrHelp is Parse's answer to -h or --help: the caller prints the usage line and exits 0.
var ErrHelp = errors.New("lint: help asked for")

// Parse reads the command line of sp, called name in messages. Options count in any position before "--"
// (a path spelled like one is given as ./--strict) and no argument is dropped: one sp does not take is an error.
func Parse(sp Spec, name string, args []string) (Args, error) {
	var a Args
	var operands []string
	bad := func(why string) (Args, error) {
		return Args{}, &UsageError{name + ": " + why + "\n" + sp.Usage + "\n"}
	}
	for i := 0; i < len(args); i++ {
		switch arg := args[i]; {
		case arg == "--":
			operands, i = append(operands, args[i+1:]...), len(args)
		case arg == "-h" || arg == "--help":
			return Args{}, ErrHelp
		case arg == "--strict" && !sp.NoStrict:
			a.Strict = true
		case slices.Contains(sp.Flags, arg):
			if a.Flags == nil {
				a.Flags = map[string]bool{}
			}
			a.Flags[arg] = true
		case slices.Contains(sp.Options, arg) || sp.takesInt(arg):
			i++
			if why := a.addValue(sp, arg, args[i:]); why != "" {
				return bad(why)
			}
		case strings.HasPrefix(arg, "-"):
			return bad("unknown option: " + arg)
		default:
			operands = append(operands, arg)
		}
	}
	want := sp.operandCount()
	switch {
	case len(operands) < want:
		return Args{}, &UsageError{sp.Usage + "\n"}
	case len(operands) > want && !sp.ManyRoots:
		return bad("unexpected argument: " + operands[want])
	}
	return a.withOperands(sp, name, operands)
}
