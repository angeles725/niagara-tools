package servicetypes

import (
	"regexp"
	"strings"
)

// classify reads a whitespace-free array expression; anything but an array literal or null is unresolved.
func classify(e, cls string) verdict {
	for len(e) >= 2 && e[0] == '(' && e[len(e)-1] == ')' {
		e = e[1 : len(e)-1] // outer parentheses, matched or not, as the awk dropped them
	}
	var inner string
	switch {
	case e == "null" || e == "{}" || e == "newType[0]" || e == "newType[]{}":
		return empty
	case strings.HasPrefix(e, "newType[]{") && strings.HasSuffix(e, "}"):
		inner = e[len("newType[]{") : len(e)-1]
	case len(e) >= 2 && e[0] == '{' && e[len(e)-1] == '}':
		inner = e[1 : len(e)-1]
	default:
		return unresolved
	}
	for _, p := range strings.Split(inner, ",") {
		if ownPart.MatchString(p) || p == cls+".TYPE" {
			return own
		}
	}
	return other
}

// resolve follows a returned field (`a`, `Own.a`, `this.a`, `(Type[]) a.clone()`) through every `a = …;` in
// the file: any empty -> empty, any other -> other, all own -> own, no assignment found -> unresolved.
func resolve(e string, code []string, cls string) verdict {
	e = strings.TrimSuffix(strings.TrimPrefix(e, "(Type[])"), ".clone()")
	if cls != "" && strings.HasPrefix(e, cls+".") {
		e = e[len(cls)+1:]
	}
	e = strings.TrimPrefix(e, "this.")
	if !ident.MatchString(e) {
		return unresolved
	}
	assign := regexp.MustCompile(`(^|[^A-Za-z0-9_])` + e + `[[:space:]]*=([^=]|$)`)
	out, seen := own, false
	for i, ln := range code {
		loc := assign.FindStringIndex(ln)
		if loc == nil {
			continue
		}
		init := noSpace(untilChar(code, i, loc[0], ';'))
		v := classify(init[strings.IndexByte(init, '=')+1:], cls)
		seen = true
		if v == empty {
			return empty
		}
		if v != own {
			if v == other || out == other {
				out = other
			} else {
				out = unresolved
			}
		}
	}
	if !seen {
		return unresolved
	}
	return out
}
