// Package callbacks reads the places of a Niagara component class where code runs on a shared thread: the
// lifecycle and slot callbacks the framework calls (changed, started, stopped, atSteadyState, onExecute) and the
// do<Name> of an action that a Clock.schedule* call in the class names (a timer tick). lint-async-blocking (a
// blocking call in them) and lint-log-flood (a log call that runs on every call of them) share it, so both
// judge the same set of methods. Corpus B1474 §1474.7 K2, K4; B1470 §1470.4.
package callbacks

import (
	"strings"
	"unicode"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// Lifecycle are the callbacks the framework calls on the thread that set a slot, the engine thread or a driver
// thread, whatever their parameters.
var Lifecycle = map[string]bool{"changed": true, "started": true, "stopped": true, "atSteadyState": true, "onExecute": true}

// literalWord are the identifiers of an argument list that name no action.
var literalWord = map[string]bool{"this": true, "super": true, "null": true, "true": true, "false": true, "new": true}

// Scheduled are the do<Name> method names of the actions that a Clock.schedule* call inside class c names as
// an argument (`Clock.schedule(this, delay, tick, null)` names doTick); a name is returned whether or not the
// class declares the method.
func Scheduled(toks []javasrc.Token, c javasrc.Class) map[string]bool {
	out := map[string]bool{}
	for i := c.Body[0]; i+3 < c.Body[1]; i++ {
		if toks[i].Text != "Clock" || toks[i+1].Text != "." || !strings.HasPrefix(toks[i+2].Text, "schedule") || toks[i+3].Text != "(" {
			continue
		}
		depth := 0
		for k := i + 3; k < c.Body[1]; k++ {
			switch t := toks[k]; {
			case t.Text == "(":
				depth++
			case t.Text == ")":
				if depth--; depth == 0 {
					i = k
				}
			case t.Kind == javasrc.TokIdent && !literalWord[t.Text] && !(k+1 < len(toks) && (toks[k+1].Text == "(" || toks[k+1].Text == ".")) &&
				!(toks[k-1].Text == "."):
				out["do"+string(unicode.ToUpper(rune(t.Text[0])))+t.Text[1:]] = true
			}
			if depth == 0 {
				break
			}
		}
	}
	return out
}

// Detached lists the token ranges of body that do not run where they are written: the body of a lambda and of an
// anonymous class. Work in them was handed to something else (an executor, a thread), which is the sanctioned
// way out of a callback.
func Detached(toks []javasrc.Token, body [2]int) [][2]int {
	var out [][2]int
	for i := body[0]; i < body[1]; i++ {
		switch {
		case toks[i].Text == "-" && i+1 < body[1] && toks[i+1].Text == ">":
			from, to := i+2, i+2
			if from < body[1] && toks[from].Text == "{" {
				to = closing(toks, from, body[1])
			} else {
				for depth := 0; to < body[1]; to++ {
					if t := toks[to].Text; t == "(" || t == "[" || t == "{" {
						depth++
					} else if t == ")" || t == "]" || t == "}" {
						if depth--; depth < 0 {
							break
						}
					} else if depth == 0 && (t == ";" || t == ",") {
						break
					}
				}
			}
			out = append(out, [2]int{from, to})
		case toks[i].Text == "new" && i+1 < body[1] && toks[i+1].Kind == javasrc.TokIdent:
			k := i + 1
			for k+1 < body[1] && toks[k+1].Text == "." {
				k += 2
			}
			if k+1 >= body[1] || toks[k+1].Text != "(" {
				continue
			}
			end := closing(toks, k+1, body[1])
			if end+1 < body[1] && toks[end+1].Text == "{" {
				out = append(out, [2]int{end + 1, closing(toks, end+1, body[1])})
			}
		}
	}
	return out
}

// In reports whether token i lies in one of the ranges.
func In(ranges [][2]int, i int) bool {
	for _, r := range ranges {
		if i >= r[0] && i < r[1] {
			return true
		}
	}
	return false
}

// closing is the index of the bracket that closes the one at toks[open], or end when it never closes.
func closing(toks []javasrc.Token, open, end int) int {
	depth := 0
	for k := open; k < end; k++ {
		switch toks[k].Text {
		case "(", "{", "[":
			depth++
		case ")", "}", "]":
			if depth--; depth == 0 {
				return k
			}
		}
	}
	return end
}
