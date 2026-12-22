// Package spapollrate is lint-spa-poll-rate (issue #1207, corpus B1474 §1474.7 K8, B806 §806.5, B1271 §1271.4): a
// browser poll that runs faster than a floor (default 2000 ms) in a file where no visibilitychange handler pauses
// it. A dashboard that polls every second from each open tab costs the station 60 requests per minute per tab, and
// all HTTP shares 30 Jetty workers; the frontend standard asks for the pause in prose only. toolbelt/lint-spa-poll-
// rate.sh is the wrapper and its header is the user-facing contract.
//
// A per-file rule over *.js and the <script> text of *.html, read as jssrc tokens (comments, strings and regex
// literals are never code). WARN only. A poll is a setInterval(fn, delay) call, or a setTimeout(fn, delay) call that
// re-arms the function it stands in (its callback is that function, or an inline callback that calls it). The delay
// is read when it is a number, a product of numbers, a name bound once to one by const/let/var in the file, or a
// member (`cfg.pollMs`) whose property name has one numeric value in the part's rc/ files (props.go); any other delay
// is a row of its own ("interval not readable"), never a pass. delay.go reads it, funcs.go finds the enclosing
// functions and handler.go the visibilitychange handlers.
package spapollrate

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/jssrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the lint name printed in every row.
const ID = "lint-spa-poll-rate"

const minIntervalFlag = "--min-interval-ms"

// Spec registers the rule with the argument contract of toolbelt/lint-spa-poll-rate.sh. OptionalInAll keeps
// n4lint --all quiet on a -rt root, which has no *.html or *.js.
func Spec() lint.Spec {
	return lint.Spec{
		Rule:          rule{floor: 2000},
		Mode:          lint.One,
		Usage:         "usage: lint-spa-poll-rate.sh [--strict] [--min-interval-ms <n>] <ux-src-root>",
		Select:        lint.Selection{Names: []string{"*.html", "*.js"}, Except: []string{"*.min.js"}, Prune: []string{"build", "node_modules"}},
		EmptyError:    lint.EmptyRow{Msg: "no files to scan (K20: wrong path or empty scaffold)"},
		IntFlags:      []lint.IntFlag{{Name: minIntervalFlag, Default: 2000}},
		Configure:     func(v map[string]int) lint.Rule { return rule{floor: v[minIntervalFlag]} },
		OptionalInAll: true,
	}
}

type rule struct{ floor int }

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

const (
	tail = " and no visibilitychange handler pauses it while document.hidden: raise the interval, or clear it on " +
		"visibilitychange and resume with an immediate poll (types/frontend-standard.md § LAN profile)"
	unreadable = "%s(…, %s): interval not readable (not a number, a product of numbers, a const of this file or a config property with one numeric value in rc/), " +
		"so the poll rate is not judged: write the interval as a literal or a const (types/frontend-standard.md § LAN profile)"
)

// Check reports each poll under the floor, and each poll whose interval cannot be read, on the call's line.
func (r rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	src := f.Raw
	if strings.HasSuffix(f.Path, ".html") {
		src = jssrc.HTMLScripts(src)
	}
	toks := jssrc.Tokens(src)
	match := jssrc.Match(toks)
	fns := functions(toks, match)
	consts := bindings(toks)
	var out []lint.Finding
	paused, known := false, false
	var blind error // the property search could not read a source: the run is incomplete (exit 3)
	for i, t := range toks {
		if t.Kind != jssrc.Ident || (t.Text != "setInterval" && t.Text != "setTimeout") || i+1 >= len(toks) || toks[i+1].Text != "(" {
			continue
		}
		args := split(toks, match, i+1)
		if len(args) < 2 || (t.Text == "setTimeout" && !rearms(toks, fns, i, args[0])) {
			continue
		}
		delay := toks[args[1][0]:args[1][1]]
		text := join(delay)
		ms, ok := interval(delay, consts)
		if !ok && len(delay) > 2 {
			vals, err := siblingProps(f.Path)
			if err != nil {
				blind = err
			}
			ms, ok = member(delay, vals)
		}
		switch {
		case !ok:
			out = append(out, lint.Finding{Line: t.Line + 1, Msg: fmt.Sprintf(unreadable, t.Text, text)})
		case ms < float64(r.floor):
			if !known {
				paused, known = pausesOnHidden(toks, match, fns), true
			}
			if !paused {
				out = append(out, lint.Finding{Line: t.Line + 1, Msg: fmt.Sprintf(
					"%s(…, %s) polls every %s ms (%s requests per minute per open tab, floor %d ms)%s", t.Text, text, num(ms), perMinute(ms), r.floor, tail)})
			}
		}
	}
	return out, blind
}

// num prints a number without a trailing ".0".
func num(x float64) string { return strconv.FormatFloat(x, 'f', -1, 64) }

// perMinute is the requests per minute of a poll every ms milliseconds, to one decimal.
func perMinute(ms float64) string {
	if ms <= 0 {
		return "no limit on the"
	}
	return num(math.Round(60000/ms*10) / 10)
}

// join is the source text of the tokens, without spaces.
func join(ts []jssrc.Token) string {
	var b strings.Builder
	for _, t := range ts {
		b.WriteString(t.Text)
	}
	return b.String()
}

// split returns the token ranges [from, to) of the arguments of the call whose "(" is toks[open].
func split(toks []jssrc.Token, match []int, open int) [][2]int {
	var out [][2]int
	from, end := open+1, match[open]
	for k := open + 1; k <= end && k < len(toks); k++ {
		if k == end || toks[k].Text == "," {
			if k > from {
				out = append(out, [2]int{from, k})
			}
			from = k + 1
		} else if match[k] > k {
			k = match[k]
		}
	}
	return out
}
