package lint

import (
	"errors"
	"slices"
	"strings"
)

// takeStrict takes every "--strict" before the first "--" out of args and reports whether there was one.
func takeStrict(args []string) (bool, []string) {
	end := slices.Index(args, "--")
	if end < 0 {
		end = len(args)
	}
	rest := slices.DeleteFunc(slices.Clone(args[:end]), func(arg string) bool { return arg == "--strict" })
	return len(rest) < end, append(rest, args[end:]...)
}

// scanPositional splits args into the flags and the operands of a mode that takes no value option.
func scanPositional(mode Mode, name, usage string, args []string) (Args, []string, error) {
	var a Args
	switch mode {
	case Raw, Exact:
		return a, args, nil
	case Anywhere:
		return scanAnywhere(name, usage, args)
	}
	a.Strict, args = takeStrict(args)
	switch {
	case mode == Trailing && len(args) > 1:
		return Args{}, nil, &UsageError{name + ": unknown option: " + args[1] + "\n"}
	case mode == Trailing || mode == Leading:
		return a, args, nil
	}
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		if args[0] == "--" {
			return a, args[1:], nil
		}
		return Args{}, nil, &UsageError{name + ": unknown flag: " + args[0] + "\n" + usage + "\n"}
	}
	return a, args, nil
}

// scanAnywhere is Mode Anywhere: a bad argument is an env error that names it, not a usage error.
func scanAnywhere(name, usage string, args []string) (Args, []string, error) {
	if len(args) == 0 {
		return Args{}, nil, &UsageError{usage + "\n"}
	}
	var a Args
	var roots []string
	for _, arg := range args {
		switch {
		case arg == "--strict":
			a.Strict = true
		case strings.HasPrefix(arg, "-"):
			return Args{}, nil, errors.New(name + ": unknown option: " + arg + "\n")
		case len(roots) == 1:
			return Args{}, nil, errors.New(name + ": unexpected argument: " + arg + "\n")
		default:
			roots = append(roots, arg)
		}
	}
	return a, roots, nil
}
