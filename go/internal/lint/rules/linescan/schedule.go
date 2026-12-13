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
		end, depth, from := CloseParen(toks, k+3), 0, k+4
		s := Schedule{Method: toks[k+2].Text, At: k, Line: toks[k].Line}
		for j := k + 4; j <= end && j < len(toks); j++ {
			switch t := toks[j].Text; {
			case t == "(" || t == "[" || t == "{":
				depth++
			case t == ")" && j == end && depth == 0 || t == "," && depth == 0:
				if j > from {
					s.Args = append(s.Args, [2]int{from, j})
				}
				from = j + 1
			case t == ")" || t == "]" || t == "}":
				depth--
			}
		}
		out = append(out, s)
	}
	return out
}

// ScheduledActions maps the name of each action a Clock.schedule* call names (the last name at the top level of its third
// argument) to the call as a row writes it ("Clock.schedulePeriodically").
func ScheduledActions(toks []javasrc.Token) map[string]string {
	out := map[string]string{}
	for _, s := range Schedules(toks) {
		if len(s.Args) < 3 {
			continue
		}
		depth, last := 0, ""
		for j := s.Args[2][0]; j < s.Args[2][1]; j++ {
			switch t := toks[j]; {
			case t.Text == "(" || t.Text == "[" || t.Text == "{":
				depth++
			case t.Text == ")" || t.Text == "]" || t.Text == "}":
				depth--
			case depth == 0 && t.Kind == javasrc.TokIdent:
				last = t.Text
			}
		}
		if last != "" {
			out[last] = "Clock." + s.Method
		}
	}
	return out
}
