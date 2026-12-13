package spapollrate

import (
	"regexp"

	"github.com/angeles725/niagara-tools/go/internal/jssrc"
)

// pauseName is a call that stops a poll: clearInterval, clearTimeout, or a stop/pause/suspend/cancel/halt/clear helper.
var pauseName = regexp.MustCompile(`(?i)^(stop|pause|suspend|cancel|halt|clear)[A-Za-z0-9_]*$`)

// pausesOnHidden reports whether the file has a visibilitychange handler that pauses a poll: an inline function or a
// named function of the file whose body calls clearInterval, clearTimeout or a stop-like helper. A handler the file
// does not define (this.onVisibility, an imported name) is given the benefit of the doubt.
func pausesOnHidden(toks []jssrc.Token, match []int, fns []fn) bool {
	for i, t := range toks {
		if t.Kind != jssrc.String || t.Text != "visibilitychange" || i < 2 || toks[i-1].Text != "(" || toks[i-2].Text != "addEventListener" {
			continue
		}
		args := split(toks, match, i-1)
		if len(args) < 2 {
			continue
		}
		h := toks[args[1][0]:args[1][1]]
		switch {
		case hasInline(h):
			if calls(h) {
				return true
			}
		default:
			name := h[len(h)-1].Text
			found := false
			for _, f := range fns {
				if f.name == name {
					found = true
					if calls(toks[f.from:f.to]) {
						return true
					}
				}
			}
			if !found {
				return true
			}
		}
	}
	return false
}

// hasInline: the handler argument is a function written in place.
func hasInline(h []jssrc.Token) bool {
	for _, t := range h {
		if t.Text == "function" || t.Text == "=>" {
			return true
		}
	}
	return false
}

// calls reports whether the tokens call a pausing function.
func calls(ts []jssrc.Token) bool {
	for k, t := range ts {
		if t.Kind == jssrc.Ident && k+1 < len(ts) && ts[k+1].Text == "(" && pauseName.MatchString(t.Text) {
			return true
		}
	}
	return false
}
