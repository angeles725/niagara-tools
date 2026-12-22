package lint

import (
	"slices"
	"strings"
)

// scanValued is Mode Valued: the bash `while [ $# -gt 0 ]; case "$1" in <option>) [ $# -ge 2 ] || usage; v=$2;
// shift 2 ;; -*) usage ;; *) [ -z "$root" ] || usage; root=$1 ;; esac`. It returns at most one root.
func scanValued(name, usage string, vo ValueOptions, args []string) (Args, []string, error) {
	var a Args
	var roots []string
	for i := 0; i < len(args); i++ {
		switch arg := args[i]; {
		case arg != "" && (arg == vo.Option || slices.Contains(vo.Repeat, arg)):
			if i+1 >= len(args) {
				return Args{}, nil, valuedError(vo, usage, name+": "+arg+" requires a file argument")
			}
			if arg == vo.Option {
				a.Option = args[i+1]
			} else {
				if a.Values == nil {
					a.Values = map[string][]string{}
				}
				a.Values[arg] = append(a.Values[arg], args[i+1])
			}
			i++
		case slices.Contains(vo.Flags, arg):
			if a.Flags == nil {
				a.Flags = map[string]bool{}
			}
			a.Flags[arg] = true
		case arg == "--strict" && vo.Strict:
			a.Strict = true
		case strings.HasPrefix(arg, "-"):
			return Args{}, nil, valuedError(vo, usage, name+": unknown option: "+arg)
		case vo.Named && len(roots) == 1 && roots[0] == "": // `[ -z "$ROOT" ]`: an empty root is unset
			roots[0] = arg
		case len(roots) == 1:
			return Args{}, nil, valuedError(vo, usage, name+": unexpected argument: "+arg)
		default:
			roots = append(roots, arg)
		}
	}
	if vo.Named && len(roots) == 1 && roots[0] == "" {
		roots = nil // the usage line
	}
	return a, roots, nil
}

// valuedError is a Mode Valued argument error: the usage line alone, or under vo.Named the named text.
func valuedError(vo ValueOptions, usage, named string) error {
	if vo.Named {
		return &UsageError{named + "\n"}
	}
	return &UsageError{usage + "\n"}
}
