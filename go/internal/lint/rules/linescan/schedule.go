package linescan

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// Schedule is one Clock.schedule* call: the method name, the token index of its Clock and the 0-based line of that, and
// the token ranges [from, to) of its top-level arguments.
type Schedule struct {
	Method string
	At     int
	Line   int
	Args   [][2]int
}

// Schedules lists the Clock.schedule* calls of a token stream, in source order.
func Schedules(toks []javasrc.Token) []Schedule {
	var out []Schedule
	for k := 0; k+3 < len(toks); k++ {
		if toks[k].Text != "Clock" || toks[k+1].Text != "." || !strings.HasPrefix(toks[k+2].Text, "schedule") || toks[k+3].Text != "(" {
			continue
		}
		s := Schedule{Method: toks[k+2].Text, At: k, Line: toks[k].Line, Args: ArgRanges(toks, k+3)}
		out = append(out, s)
	}
	return out
}

// LastName is the last name at the top level of the argument toks[from:to) of a call ("tick" for `tick` and for
// `this.tick`; "" when it names nothing, as a lone call or literal).
func LastName(toks []javasrc.Token, rng [2]int) string {
	depth, last := 0, ""
	for j := rng[0]; j < rng[1]; j++ {
		switch t := toks[j]; {
		case t.Text == "(" || t.Text == "[" || t.Text == "{":
			depth++
		case t.Text == ")" || t.Text == "]" || t.Text == "}":
			depth--
		case depth == 0 && t.Kind == javasrc.TokIdent:
			last = t.Text
		}
	}
	return last
}

// ScheduledActions maps the name of each action a Clock.schedule* call names (the last name at the top level of its third
// argument) to the call as a row writes it ("Clock.schedulePeriodically").
func ScheduledActions(toks []javasrc.Token) map[string]string {
	out := map[string]string{}
	for _, s := range Schedules(toks) {
		if len(s.Args) < 3 {
			continue
		}
		if last := LastName(toks, s.Args[2]); last != "" {
			out[last] = "Clock." + s.Method
		}
	}
	return out
}
