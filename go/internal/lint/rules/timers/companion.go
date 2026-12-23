package timers

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// companionPass is companion-flag: a boolean/int/long class FIELD (declared at brace depth 1) assigned
// true in the same method body as a Clock.schedule* call must be assigned false in stopped() or
// started(); a clear only in the expiry handler does not survive a stop/restart cycle. A flag the arming method,
// or a method that is no timer's expiry handler, also sets false has a life of its own and is skipped. It reads code
// (comments and literal contents blanked); the row points at the line that sets the flag true.
func (r *run) companionPass(srcs []*source) {
	for _, s := range srcs {
		code, ms := s.blanked()
		if flag, line := r.stuckFlag(code, ms); flag != "" {
			r.row(lint.Fail, "companion-flag", s, line, "flag '"+flag+"' set beside Clock.schedule* not cleared in stopped()/started()")
		}
	}
}

// stuckFlag returns the first field flag set true beside a schedule and never cleared in a lifecycle
// callback, with the line that sets it, or "".
func (r *run) stuckFlag(st []string, ms []javasrc.Method) (string, int) {
	fields := r.depthOneFields(st)
	if len(fields) == 0 {
		return "", 0
	}
	flag, line := "", 0
	handlers := r.expiryHandlers(st)
	for _, m := range ms {
		body := joinLines(st, m.Start, m.End, " ", "")
		if !strings.Contains(body, "Clock.schedule") {
			continue
		}
		r.rx.each(body, `[a-zA-Z_][a-zA-Z0-9_]*`+sp+`*=`+sp+`*true`+sp+`*;`, func(_, frag, _ string) bool {
			id := r.rx.gsub(r.rx.sub(frag, sp+`*=.*`), sp)
			if id != "" && fields[id] && !r.ownState(st, ms, m, handlers, id) {
				flag = id
				return false
			}
			return true
		})
		if flag != "" {
			line = r.setLine(st, m, flag)
			break
		}
	}
	if flag == "" || r.clearedInLifecycle(st, flag) {
		return "", 0
	}
	return flag, line
}

// expiryHandlers are the do<Act> methods of the actions the file's Clock.schedule* calls name.
func (r *run) expiryHandlers(st []string) map[string]bool {
	out := map[string]bool{}
	r.rx.each(strings.Join(st, " "), `Clock`+sp+`*\.`+sp+`*schedule[A-Za-z]*`+sp+`*\(`, func(_, _, rest string) bool {
		if act := thirdArg(rest); act != "" {
			act = act[strings.LastIndexByte(act, '.')+1:]
			if identOnly.MatchString(act) {
				out["do"+strings.ToUpper(act[:1])+act[1:]] = true
			}
		}
		return true
	})
	return out
}

// ownState: the arming method, or a method that is no expiry handler and no stopped()/started(), sets flag false.
func (r *run) ownState(st []string, ms []javasrc.Method, arm javasrc.Method, handlers map[string]bool, flag string) bool {
	for _, m := range ms {
		if m.Start != arm.Start && (handlers[m.Name] || m.Name == "stopped" || m.Name == "started") {
			continue
		}
		if r.rx.has(joinLines(st, m.Start, m.End, " ", ""), notRef+flag+sp+`*=`+sp+`*false`) {
			return true
		}
	}
	return false
}

// setLine is the first line of method m that assigns flag = true, or m's brace line when the
// assignment spans lines.
func (r *run) setLine(st []string, m javasrc.Method, flag string) int {
	for i := m.Start; i <= m.End; i++ {
		if r.rx.has(st[i-1], notRef+flag+sp+`*=`+sp+`*true`) {
			return i
		}
	}
	return m.Start
}

// depthOneFields is Phase 1: boolean/int/long names declared on a line that starts at brace depth 1
// (code lines: a brace in a literal or a comment is not counted).
func (r *run) depthOneFields(st []string) map[string]bool {
	fields := map[string]bool{}
	depth := 0
	for _, ln := range st {
		prev := depth
		depth += strings.Count(ln, "{") - strings.Count(ln, "}")
		if prev != 1 || !r.rx.has(ln, sp+`(boolean|int|long)`+sp+`[a-zA-Z_][a-zA-Z0-9_]*`+sp+`*[;=]`) {
			continue
		}
		t := r.rx.sub(ln, `^`+sp+`+`)
		for r.rx.has(t, `^(private|protected|public|static|final|volatile|transient)`+sp) {
			t = r.rx.sub(t, `^[a-z]+`+sp+`+`)
		}
		t = r.rx.sub(t, `^(boolean|int|long)`+sp+`+`)
		if id, ok := r.rx.find(t, `^[a-zA-Z_][a-zA-Z0-9_]*`); ok {
			fields[id] = true
		}
	}
	return fields
}

// clearedInLifecycle is Pass 2: some line of a stopped()/started() body (from its signature line to the
// brace that returns its depth to 0) assigns flag = false.
func (r *run) clearedInLifecycle(st []string, flag string) bool {
	inLC, depth := false, 0
	for _, ln := range st {
		if !inLC && r.rx.has(ln, `void`+sp+`+(stopped|started)`+sp+`*\(`) {
			inLC, depth = true, 0
		}
		if !inLC {
			continue
		}
		if r.rx.has(ln, flag+sp+`*=`+sp+`*false`) {
			return true
		}
		for j := 0; j < len(ln); j++ {
			if ln[j] == '{' {
				depth++
			}
			if ln[j] == '}' && depth > 0 {
				if depth--; depth == 0 {
					inLC = false
					break
				}
			}
		}
	}
	return false
}
