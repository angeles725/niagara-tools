package timers

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// timerOK waives a wall-clock-timer or tick-resolves-ord row: a `// timer-ok: <reason>` comment line directly above the line
// of the call; a marker with no reason, one further up and one that trails code do not.
var timerOK = regexp.MustCompile(`timer-ok:[ \t]+\S`)

const waiverHint = `put "// timer-ok: <reason>" on the line above`

// wallTickPass is the two advisory rows of issue #1252, both WARN and never a change of the exit status. wall-clock-timer: a
// Clock.schedule or schedulePeriodically call whose time argument is a BAbsTime built in the same method (BAbsTime.make(...),
// Clock.time(), Clock.nextTopOfMinute() or a local declared BAbsTime) in a class with no clockChanged override: wall-clock
// work belongs to a TriggerSchedule, and an absolute ticket must be realigned after a clock change (Clock.java:223, :258;
// BTriggerSchedule.java:274, :524-527). tick-resolves-ord: a BOrd.make( or .resolve( inside the do<Action> handler of an
// action that a Clock.schedule* call of the class names: a poll inside the station, a resolve on the engine thread at every
// tick (execution.txt:30, :32, :64-66). The second row is a judgement call (module-best-practices §7 rule F1): the cost is
// certified, calling it a smell is ours.
func (r *run) wallTickPass(srcs []*source) {
	for _, s := range srcs {
		toks := javasrc.Tokens(s.Stripped())
		decls := javasrc.Decls(toks)
		r.wallClock(s, toks, decls)
		r.tickResolves(s, toks, decls)
	}
}

// absolute reports whether the time argument of a schedule call (token range a) is a BAbsTime built here.
func absolute(toks []javasrc.Token, a [2]int, decls []javasrc.Decl, at int) bool {
	for j := a[0]; j < a[1]; j++ {
		switch toks[j].Text {
		case "BAbsTime", "nextTopOfMinute":
			return true
		case "Clock":
			if j+2 < a[1] && toks[j+1].Text == "." && toks[j+2].Text == "time" {
				return true
			}
		}
	}
	if a[1]-a[0] != 1 || toks[a[0]].Kind != javasrc.TokIdent {
		return false
	}
	for _, d := range decls {
		if at < d.Body[0] || at >= d.Body[1] {
			continue
		}
		for j := d.Body[0]; j+1 < at; j++ {
			if toks[j].Text == "BAbsTime" && toks[j+1].Text == toks[a[0]].Text {
				return true
			}
		}
	}
	return false
}

func (r *run) wallClock(s *source, toks []javasrc.Token, decls []javasrc.Decl) {
	for _, d := range decls {
		if d.Name == "clockChanged" {
			return
		}
	}
	for _, c := range linescan.Schedules(toks) {
		arg := 1
		if c.Method != "schedule" && c.Method != "schedulePeriodically" || len(c.Args) <= arg ||
			c.Method == "schedulePeriodically" && len(c.Args) < 5 {
			continue
		}
		if absolute(toks, c.Args[arg], decls, c.At) && !linescan.WaivedAbove(s.File, c.Line, timerOK, false) {
			r.row(lint.Warn, "wall-clock-timer", s, c.Line+1, "Clock."+c.Method+" is armed to an absolute time in a class with no clockChanged "+
				"override: wall-clock work belongs to a TriggerSchedule; if you keep this timer, override clockChanged (or "+waiverHint+
				"; types/logic.md § Fixed wall-clock actions)")
		}
	}
}

func (r *run) tickResolves(s *source, toks []javasrc.Token, decls []javasrc.Decl) {
	acts := linescan.ScheduledActions(toks)
	seen := map[int]bool{}
	for _, d := range decls {
		if !strings.HasPrefix(d.Name, "do") || len(d.Name) < 3 {
			continue
		}
		call, ok := acts[strings.ToLower(d.Name[2:3])+d.Name[3:]]
		if !ok {
			continue
		}
		for j := d.Body[0]; j+2 < d.Body[1]; j++ {
			hit := toks[j].Text == "BOrd" && toks[j+1].Text == "." && toks[j+2].Text == "make" || toks[j].Text == "." && toks[j+1].Text == "resolve" && toks[j+2].Text == "("
			line := toks[j].Line
			if !hit || seen[line] || linescan.WaivedAbove(s.File, line, timerOK, false) {
				continue
			}
			seen[line] = true
			r.row(lint.Warn, "tick-resolves-ord", s, line+1, d.Name+"() runs from "+call+" ("+strings.ToLower(d.Name[2:3])+d.Name[3:]+
				") and resolves an ORD every period: use a link or a Subscriber, or resolve once and keep the reference (a judgement call, "+
				"not a defect: "+waiverHint+" to waive it; types/logic.md § Fixed wall-clock actions)")
		}
	}
}
