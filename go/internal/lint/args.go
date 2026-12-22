package lint

import (
	"slices"
	"strings"
)

// Mode is how a lint takes its arguments. In every mode that knows --strict the flag counts in any position before
// "--" (a path of that name is given as ./--strict), and no mode drops an argument: one it does not take is an error.
type Mode int

const (
	One       Mode = iota // [--strict] [--] <root>: exactly one root
	First                 // as One
	Each                  // [--strict] [--] <root>...: every root is checked first, then scanned in order
	Raw                   // <root>: exactly one argument; no flag is parsed (-h, -- or --strict alone is the root)
	Exact                 // <root>: exactly one argument, no flag is parsed (-h, -- or --strict is the root)
	Trailing              // <root> [--strict]: the root as given; any other argument is an unknown option
	Leading               // [--strict] <root>: -h and -- are roots, not flags
	Anywhere              // [--strict] <root>: another "-" argument or a second root is an env error naming it (lint-wb-threading)
	Valued                // [<option> <value>]... <root>: Spec.Option in any position, the last value wins; each Spec.Options option keeps every value; each Spec.Flags flag sets Args.Flags; --strict only with Spec.ValuedStrict; any other "-" argument, a missing value or a second root is the usage line alone
	FileFirst             // [--strict] <file> <root>...: the file (Spec.Option names it in its error) must be a regular file, then every root is checked; Args.Option is the file
)

// withRawOptions switches a raw command to its opt-in valued syntax only for a leading
// registered option. All other invocations keep the original raw roots and usage line.
func (sp Spec) withRawOptions(args []string) Spec {
	if sp.Mode == Raw && sp.RawOptionUsage != "" && len(args) > 0 && slices.Contains(sp.Options, args[0]) {
		sp.Mode, sp.Usage = Valued, sp.RawOptionUsage
	}
	return sp
}

// Args is a parsed command line.
type Args struct {
	Strict bool
	Roots  []string
	Option string              // the value of Spec.Option (Mode Valued) or the file (Mode FileFirst), "" when absent
	Values map[string][]string // every value of each repeatable option (Spec.Options), in order
	Flags  map[string]bool     // each boolean flag (Spec.Flags) given, nil when none
}

// ValueOptions is the option contract of Mode Valued: Option takes one value (the last wins), each Repeat
// option keeps every value, each Flags flag takes no value (given as "--flag=v" it is an unknown option), and
// Strict accepts --strict. Under Mode FileFirst, Option is the noun of the
// file operand in its error ("<name>: <Option> not found: <file>"); Repeat and Strict do not apply.
type ValueOptions struct {
	Option   string
	Repeat   []string
	Flags    []string
	Strict   bool
	Named    bool                   // lint-write-path's named errors and empty-argument root (Spec.ValuedNamed)
	FileRoot func(path string) bool // the regular-file roots a spec accepts (Spec.FileRoot); nil accepts none
}

// UsageError is a Parse error that prints the usage line (a wrong argument count or an unknown flag);
// its exit code is the spec's UsageExit. Every other Parse error is an environment error (exit 3).
type UsageError struct{ Text string }

func (e *UsageError) Error() string { return e.Text }

// Parse reads args under mode. The error text is what the bash lint printed on stderr before exiting 3: the usage
// line, "<name>: unknown flag: <flag>" plus the usage line, "<name>: unknown option: <arg>" (Trailing), or
// "<name>: not a directory: <root>" (a regular file too, unless Spec.FileRoot accepts it).
func Parse(mode Mode, name, usage string, args []string) (Args, error) {
	return ParseOption(mode, name, usage, "", args)
}

// ParseOption is Parse for a mode that takes a value option (Valued: option is its name, e.g. "--wiring-map")
// or a file operand (FileFirst: option is its noun in "<name>: <option> not found: <file>", e.g. "manual").
func ParseOption(mode Mode, name, usage, option string, args []string) (Args, error) {
	return ParseValued(mode, name, usage, ValueOptions{Option: option}, args)
}

// ParseValued is Parse under the full Mode Valued contract (vo); Mode FileFirst reads vo.Option as its file noun.
func ParseValued(mode Mode, name, usage string, vo ValueOptions, args []string) (Args, error) {
	switch mode {
	case FileFirst:
		strict, rest := takeStrict(args)
		a, err := parseFileFirst(name, usage, vo.Option, rest)
		a.Strict = strict && err == nil
		return a, err
	case Valued:
		a, roots, err := scanValued(name, usage, vo, args)
		if err != nil {
			return Args{}, err
		}
		return withRoots(a, Raw, name, usage, vo.FileRoot, roots) // one root, as typed
	}
	a, roots, err := scanPositional(mode, name, usage, args)
	if err != nil {
		return Args{}, err
	}
	return withRoots(a, mode, name, usage, vo.FileRoot, roots)
}

// withRoots sets a.Roots to the operands left after the flags: one, or under Mode Each any number; each must exist.
func withRoots(a Args, mode Mode, name, usage string, fileRoot func(string) bool, roots []string) (Args, error) {
	if len(roots) == 0 {
		return Args{}, &UsageError{usage + "\n"}
	}
	if mode != Each && len(roots) > 1 {
		extra := roots[1]
		if strings.HasPrefix(roots[0], "-") { // -x <root>: the option is the one too many
			extra = roots[0]
		}
		return Args{}, &UsageError{name + ": unexpected argument: " + extra + "\n" + usage + "\n"}
	}
	a.Roots = roots
	if err := checkRoots(name, a.Roots, fileRoot); err != nil {
		return Args{}, err
	}
	return a, nil
}
