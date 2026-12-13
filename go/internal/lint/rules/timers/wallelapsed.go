package timers

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// wallElapsed is the two advisory rows of the comments on issue #1252, both judgement (the evidence is platform code and one
// purge in a production module: BSlidingWindowDemandCalc.java:917-929, NClockTicket.java:90-108, block 1482 §1482.5;
// Clock.ticks() is "independent of changes to system time", Clock.html:337). A wall-clock read is System.currentTimeMillis(),
// Clock.millis(), BAbsTime.now().getMillis(), or a name the file assigns from one. A subtraction of such a read and a
// non-constant name (or another read) is an age or an elapsed time taken from the wall clock, which jumps with a clock step.
// wall-clock-age-purge: the subtraction is in the condition of an if whose branch removes (remove(, removeIf(, clear(); wall-elapsed:
// otherwise, when it is stored in a variable named period, elapsed, duration, interval or age, or it (or the variable that holds
// it) is compared with a number. A class that overrides clockChanged is not read; a subtraction of a number (a query window), of
// a constant name and a Clock.ticks() difference give no row.
func (r *run) wallElapsed(s *source, toks []javasrc.Token, decls []javasrc.Decl) {
	for _, d := range decls {
		if d.Name == "clockChanged" {
			return
		}
	}
	stamps := wallStamps(toks)
	seen := map[int]bool{}
	for _, d := range decls {
		for k := d.Body[0] + 1; k+1 < d.Body[1]; k++ {
			if toks[k].Text != "-" || toks[k+1].Text == "=" || toks[k+1].Text == ">" || seen[k] {
				continue
			}
			lo, hi, ok := subtraction(toks, k, stamps)
			if !ok || linescan.WaivedAbove(s.File, toks[k].Line, timerOK, false) {
				continue
			}
			seen[k] = true
			expr := linescan.Render(toks[lo:hi])
			switch {
			case purges(toks, d.Body, lo, hi):
				r.row(lint.Warn, "wall-clock-age-purge", s, toks[k].Line+1, "an age taken from the wall clock ("+expr+") decides what to remove: it jumps with a "+
					"clock step (a controller that boots with a wrong date and is then synchronized makes every stamp look old); keep a monotone count, "+
					"purge on an operator action, or override clockChanged ("+judgement+")")
			case elapsedUse(toks, d.Body, lo, hi):
				r.row(lint.Warn, "wall-elapsed", s, toks[k].Line+1, "an elapsed time taken from the wall clock ("+expr+") jumps with a clock step; use "+
					"Clock.ticks(), or override clockChanged ("+judgement+")")
			}
		}
	}
}

const judgement = `or put "// timer-ok: <reason>" on the line above; a judgement call, not a defect; types/logic.md § Fixed wall-clock actions`

// reads are the token shapes of a wall-clock read.
var reads = [][]string{
	{"System", ".", "currentTimeMillis", "(", ")"},
	{"Clock", ".", "millis", "(", ")"},
	{"BAbsTime", ".", "now", "(", ")", ".", "getMillis", "(", ")"},
}

// wallRead is the length of the wall-clock read that starts at token k (0 when none).
func wallRead(toks []javasrc.Token, k int) int {
	if k < 0 {
		return 0
	}
next:
	for _, shape := range reads {
		if k+len(shape) > len(toks) {
			continue
		}
		for i, text := range shape {
			if toks[k+i].Text != text {
				continue next
			}
		}
		return len(shape)
	}
	return 0
}

// wallStamps are the names the file assigns from a wall-clock read.
func wallStamps(toks []javasrc.Token) map[string]bool {
	out := map[string]bool{}
	for k := 1; k+1 < len(toks); k++ {
		if toks[k].Text == "=" && toks[k+1].Text != "=" && toks[k-1].Kind == javasrc.TokIdent && wallRead(toks, k+1) > 0 {
			out[toks[k-1].Text] = true
		}
	}
	return out
}

func constant(name string) bool {
	return name == strings.ToUpper(name) && name != strings.ToLower(name)
}

// subtraction reads the `-` at k: the range [lo, hi) of "<read or stamp> - <read, stamp or non-constant name>" or of
// "<non-constant name> - <read>"; false for any other.
func subtraction(toks []javasrc.Token, k int, stamps map[string]bool) (lo, hi int, ok bool) {
	lo, hi = k, k+2
	left, right := false, false // a read or a stamp stands on that side
	for _, n := range []int{5, 9} {
		if wallRead(toks, k-n) == n {
			lo, left = k-n, true
		}
	}
	if !left && k >= 1 && toks[k-1].Kind == javasrc.TokIdent && stamps[toks[k-1].Text] && toks[k-1].Text != "this" && (k < 2 || toks[k-2].Text != ".") {
		lo, left = k-1, true
	}
	if n := wallRead(toks, k+1); n > 0 {
		hi, right = k+1+n, true
	} else if t := toks[k+1]; t.Kind == javasrc.TokIdent && stamps[t.Text] {
		right = true
	}
	switch {
	case left && right:
		return lo, hi, true
	case left: // the right side must be a name that holds a stored stamp, not a number, a constant or a call
		t := toks[k+1]
		ok = t.Kind == javasrc.TokIdent && !constant(t.Text) && (k+2 >= len(toks) || toks[k+2].Text != "(" && toks[k+2].Text != ".")
		return lo, hi, ok
	case right && k >= 1 && toks[k-1].Kind == javasrc.TokIdent && !constant(toks[k-1].Text) && toks[k-1].Text != "this":
		return k - 1, hi, true
	}
	return 0, 0, false
}

// purges: the subtraction [lo, hi) is in the condition of an if whose branch removes.
func purges(toks []javasrc.Token, body [2]int, lo, hi int) bool {
	for j := lo - 1; j > body[0] && lo-j < 12; j-- {
		if toks[j].Text == "(" && toks[j-1].Text == "if" {
			end := linescan.CloseParen(toks, j)
			if end < hi {
				return false
			}
			for _, t := range toks[end+1 : min(linescan.StmtEnd(toks, end+1), len(toks))] {
				if t.Text == "remove" || t.Text == "removeIf" || t.Text == "clear" {
					return true
				}
			}
			return false
		}
		if toks[j].Text == ";" || toks[j].Text == "{" || toks[j].Text == "}" {
			return false
		}
	}
	return false
}

var ageNames = map[string]bool{"period": true, "elapsed": true, "duration": true, "interval": true, "age": true}

// elapsedUse: the subtraction is stored in a variable named like a duration, or it (or the variable that holds it) is compared
// with a number.
func elapsedUse(toks []javasrc.Token, body [2]int, lo, hi int) bool {
	name := ""
	if lo >= 2 && toks[lo-1].Text == "=" && toks[lo-2].Kind == javasrc.TokIdent {
		name = toks[lo-2].Text
	}
	if ageNames[name] || comparedWithNumber(toks, hi) {
		return true
	}
	for k := hi; name != "" && k+1 < body[1]; k++ {
		if toks[k].Text == name && comparedWithNumber(toks, k+1) {
			return true
		}
	}
	return false
}

// comparedWithNumber: toks[i:] starts with >, >=, < or <= and a number.
func comparedWithNumber(toks []javasrc.Token, i int) bool {
	if i+1 >= len(toks) || toks[i].Text != ">" && toks[i].Text != "<" {
		return false
	}
	if i++; toks[i].Text == "=" {
		i++
	}
	return i < len(toks) && toks[i].Kind == javasrc.TokNumber
}
