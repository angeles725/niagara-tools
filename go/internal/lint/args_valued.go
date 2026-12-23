package lint

import (
	"slices"
	"strings"
)

func (sp Spec) takesInt(arg string) bool {
	return slices.ContainsFunc(sp.IntFlags, func(f IntFlag) bool { return f.Name == arg })
}

// addValue records rest[0] as a value of option; why is the fault when there is none or it is not the
// non-negative integer an IntFlags option takes.
func (a *Args) addValue(sp Spec, option string, rest []string) (why string) {
	switch {
	case sp.takesInt(option) && (len(rest) == 0 || rest[0] == "" || strings.Trim(rest[0], "0123456789") != ""):
		return option + " needs a non-negative integer"
	case len(rest) == 0:
		return option + " requires a value"
	}
	if a.Values == nil {
		a.Values = map[string][]string{}
	}
	a.Values[option] = append(a.Values[option], rest[0])
	return ""
}

// Last is the last value given for the value option, "" when it was not given.
func (a Args) Last(option string) string {
	if vs := a.Values[option]; len(vs) > 0 {
		return vs[len(vs)-1]
	}
	return ""
}

// Last is the value a repeated valued option keeps: the last one, "" when it was not given.
func Last(vals []string) string {
	if len(vals) == 0 {
		return ""
	}
	return vals[len(vals)-1]
}
