package timers

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// discarded is discarded-ticket: one FAIL per code line holding a Clock.schedule(Periodically)( call
// whose result its own statement neither assigns, returns nor passes on.
func (r *run) discarded(s *source) {
	code, _ := s.blanked()
	for i, ln := range code {
		for _, loc := range scheduleCall.FindAllStringIndex(ln, -1) {
			if !kept(code, i, loc[0]) {
				r.row(lint.Fail, "discarded-ticket", s, i+1, "Clock.schedule result is discarded — assign it to a Clock.Ticket field")
				break
			}
		}
	}
}

// kept reports whether the statement holding the call at code[i][at:] assigns, returns or passes on its result:
// an assignment "=", a return or a "(" or "," just before the call (setTicket(Clock.schedule(...))) between the statement start (the last ";", "{" or "}" before the call, read back
// across lines) and the call. An "=" of an earlier statement on the same line does not count.
func kept(code []string, i, at int) bool {
	head := code[i][:at]
	for {
		if j := strings.LastIndexAny(head, ";{}"); j >= 0 {
			head = head[j+1:]
			break
		}
		if i == 0 {
			break
		}
		i--
		head = code[i] + " " + head
	}
	return assign.MatchString(head) || returned.MatchString(head)
}

var (
	assign   = regexp.MustCompile(`(^|[^=!<>])=($|[^=])|[(,]\s*$`) // an assignment "=" (not == != <= >=) or an argument
	returned = regexp.MustCompile(`(^|[^A-Za-z0-9_])return([^A-Za-z0-9_]|$)`)
)
