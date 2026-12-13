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
		r.wallElapsed(s, toks, decls)
	}
}

// absolute reports whether the time argument of a schedule call (token range a) is a BAbsTime: built in the expression
// (BAbsTime..., Clock.time(), nextTopOfMinute), or a name the file declares as a BAbsTime (a local, a field or a parameter).
func absolute(toks []javasrc.Token, a [2]int, types map[string]string) bool {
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
	return a[1]-a[0] == 1 && toks[a[0]].Kind == javasrc.TokIdent && types[toks[a[0]].Text] == "BAbsTime"
}

// scheduledField is the name a schedule call's result is assigned to (`t = Clock.schedule(`), "" when it is not.
func scheduledField(toks []javasrc.Token, c linescan.Schedule) string {
	if c.At >= 2 && toks[c.At-1].Text == "=" && toks[c.At-2].Kind == javasrc.TokIdent && (c.At < 3 || toks[c.At-3].Text != "=") {
		return toks[c.At-2].Text
	}
	return ""
}

// wallClock reports each absolute ticket the class does not realign: one row per ticket field (at its first call that no waiver
// covers), and one per call that is assigned to no field. A clockChanged override clears a ticket only when its body names the
// ticket field (reads, assigns or cancels it); with no field to name, any override clears it.
func (r *run) wallClock(s *source, toks []javasrc.Token, decls []javasrc.Decl) {
	var hooks []javasrc.Decl
	for _, d := range decls {
		if d.Name == "clockChanged" {
			hooks = append(hooks, d)
		}
	}
	types := linescan.Declared(toks)
	done := map[string]bool{}
	for _, c := range linescan.Schedules(toks) {
		arg := 1
		if c.Method != "schedule" && c.Method != "schedulePeriodically" || len(c.Args) <= arg ||
			c.Method == "schedulePeriodically" && len(c.Args) < 5 || !absolute(toks, c.Args[arg], types) {
			continue
		}
		field := scheduledField(toks, c)
		how := "the class has no clockChanged override"
		if len(hooks) > 0 {
			if field == "" || touches(toks, hooks, field) {
				continue
			}
			how = "the class has a clockChanged that does not touch ticket " + field
		}
		if field != "" && done[field] || linescan.WaivedAbove(s.File, c.Line, timerOK, false) {
			continue
		}
		done[field] = field != ""
		r.row(lint.Warn, "wall-clock-timer", s, c.Line+1, "Clock."+c.Method+" is armed to an absolute time and "+how+": wall-clock work belongs to "+
			"a TriggerSchedule; if you keep this timer, override clockChanged to cancel and re-arm it (it is not called for a daylight-saving change or "+
			"a step under 1 s, and a periodic absolute ticket is not recomputed from now) (or "+waiverHint+"; types/logic.md § Fixed wall-clock actions)")
	}
}

// touches: a clockChanged body names the ticket field.
func touches(toks []javasrc.Token, hooks []javasrc.Decl, field string) bool {
	for _, d := range hooks {
		for _, t := range toks[d.Body[0]:d.Body[1]] {
			if t.Text == field {
				return true
			}
		}
	}
	return false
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
