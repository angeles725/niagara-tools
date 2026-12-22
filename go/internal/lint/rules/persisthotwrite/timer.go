package persisthotwrite

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/hotwrite"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// The timer row (issue #1323): a persisted slot with neither Flags.NON_CRITICAL nor Flags.TRANSIENT whose setter is
// called from a method a Clock.schedule* call runs at an interval under a minute, or from a zero-arg method that method
// calls (one hop, as for changed(), and a private method with parameters too). Every recorded change of such a slot is a synchronous append to the
// DataRecoveryService's small non-volatile store, so a slot rewritten on a timer fills it and forces early station saves
// (BDataRecoveryComponentRecorder.java:123-166; types/logic.md, the Non-Critical slot rule). The callback is the method
// do<Action> of the action the call names; its interval is read only from a literal (BRelTime.makeSeconds(5),
// make(5000)): a named constant or an expression is not judged. The write must be one hotwrite.Hot judges can dirty
// the station every cycle. `// persist-timer-ok: <reason>` on the line above the setter call waives the row.

const timerLimit = 60 // seconds: an interval under it is timer rate

var timerOK = regexp.MustCompile(`persist-timer-ok:[ \t]+\S`)

const timerTail = ": each recorded change is a synchronous append to the DataRecoveryService store, so a slot rewritten on a " +
	"timer fills it and forces early station saves -- flag a rebuildable slot Flags.NON_CRITICAL and a computed one " +
	"Flags.TRANSIENT, never a setpoint; or put \"// persist-timer-ok: <reason>\" on the line above (types/logic.md, the " +
	"Non-Critical slot rule)"

// seconds reads a literal BRelTime interval: make(<ms>), makeSeconds(<n>), makeMinutes(<n>) or makeHours(<n>).
func seconds(toks []javasrc.Token) (float64, bool) {
	for k := 0; k+3 < len(toks); k++ {
		unit, ok := map[string]float64{"make": 0.001, "makeSeconds": 1, "makeMinutes": 60, "makeHours": 3600}[toks[k].Text]
		if !ok || toks[k+1].Text != "(" || toks[k+3].Text != ")" || k > 0 && toks[k-1].Text != "." {
			continue
		}
		if n, err := strconv.ParseFloat(strings.TrimRight(toks[k+2].Text, "lLdDfF"), 64); err == nil {
			return n * unit, true
		}
	}
	return 0, false
}

// timerRows reports each hot setter call of a persisted slot reached from a callback timed under timerLimit.
func timerRows(f *javasrc.File, acc map[string]bool) []lint.Finding {
	var props []hotwrite.Prop
	lines := hotwrite.View(f)
	for _, p := range hotwrite.Properties(lines) {
		if !p.Transient && !p.NonCritical {
			props = append(props, p)
		}
	}
	toks := javasrc.Tokens(f.Stripped())
	var out []lint.Finding
	seen := map[int]bool{}
	for _, s := range linescan.Schedules(toks) {
		secs, ok := 0.0, len(s.Args) >= 3
		if ok {
			secs, ok = seconds(toks[s.Args[1][0]:s.Args[1][1]])
		}
		action := ""
		if ok && secs < timerLimit {
			action = linescan.LastName(toks, s.Args[2])
		}
		if action == "" {
			continue
		}
		cb := "do" + strings.ToUpper(action[:1]) + action[1:]
		call := "a timer callback scheduled every " + strconv.FormatFloat(secs, 'f', -1, 64) + " s by Clock." + s.Method
		for _, m := range f.Methods() {
			if m.Name != cb {
				continue
			}
			body := hotwrite.Body{Start: m.Start - 1, End: m.End - 1}
			sig := strings.TrimSpace(lines[body.Start])
			where := map[hotwrite.Body]string{body: " in " + cb + sigArgs(sig, cb) + ", " + call}
			bodies := []hotwrite.Body{body}
			for _, name := range hotwrite.Callees(lines, body.Start, body.End) {
				if b, ok := hotwrite.ZeroArg(f, lines, name); ok {
					bodies = append(bodies, b)
					where[b] = " in " + name + "(), called by " + cb + sigArgs(sig, cb) + ", " + call
				}
			}
			helpers := helperBodies(lines, toks, cb, body, bodies)
			for _, h := range helpers {
				bodies = append(bodies, h.body)
				where[h.body] = " in " + h.name + "(), called by " + cb + sigArgs(sig, cb) + ", " + call
			}
			for _, p := range props {
				for _, b := range bodies {
					if checkedAt(lines, body, helpers, b, p, acc) {
						continue
					}
					for _, i := range hotwrite.HotCalls(lines, b, p, acc) {
						if seen[i] || linescan.WaivedAbove(f, i, timerOK, false) {
							continue
						}
						seen[i] = true
						out = append(out, lint.Finding{Path: f.Path, Line: i + 1, Msg: hotwrite.Setter(p.Name) + "(...) writes persisted slot '" +
							p.Name + "' (neither Flags.NON_CRITICAL nor Flags.TRANSIENT)" + where[b] + timerTail})
					}
				}
			}
		}
	}
	return out
}

// sigArgs is "()" or "(Context cx)": the parameter list of the callback as its signature line writes it.
func sigArgs(sig, name string) string {
	i := strings.Index(sig, name+"(")
	if i < 0 {
		return "()"
	}
	j := strings.Index(sig[i:], ")")
	if j < 0 {
		return "()"
	}
	return sig[i+len(name) : i+j+1]
}
