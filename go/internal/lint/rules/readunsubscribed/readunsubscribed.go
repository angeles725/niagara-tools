// Package readunsubscribed is lint-read-unsubscribed (issue #1558, corpus B1306 §1306.1 C1): a readUnsubscribed
// callback that polls or sends and never unregisters. BProxyExt calls readUnsubscribed when the point leaves the
// subscribed state; the contract is that the driver "should unregister for changes or cease polling"
// (BProxyExt.java:889-897; devguide driverPoint.txt:40), so a body that sends a poll request there keeps the load on
// the device for a point nobody reads. WARN. toolbelt/lint-read-unsubscribed.sh is the wrapper and its header is the
// user-facing contract; the guide is types/driver-authoring.md § 2.
//
// A per-file rule over *.java (srcTest/ and a part's own test/ and build/ not entered), read as javasrc tokens. The
// body of each method named readUnsubscribed, plus the methods of its class that it calls by bare name (to any depth),
// is read. A poll or send is a call named poll, doPoll, pollNow, pollOnce, buildPollRequest, postPoll, send,
// sendRequest, sendMessage or sendAsync; an unregister is a call whose name starts with unsubscribe, unregister,
// deregister, remove or cancel. One row per method that has a poll or send and no unregister, at the first poll or
// send of its own body (a helper's: at the method name). `// read-unsubscribed-ok: <reason>` on the comment line
// directly above that line waives it.
//
// Limits: one file, no data flow. A poll through a name this rule does not list, or an unregister through an object
// the rule cannot tell from a poll, is not read; a method that calls an unregister of another class is clean.
package readunsubscribed

import (
	"regexp"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-read-unsubscribed"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-read-unsubscribed.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var (
	polls = map[string]bool{"poll": true, "doPoll": true, "pollNow": true, "pollOnce": true, "buildPollRequest": true,
		"postPoll": true, "send": true, "sendRequest": true, "sendMessage": true, "sendAsync": true}
	unregisters = regexp.MustCompile(`^(?:unsubscribe|unregister|deregister|remove|cancel)`)
	marker      = regexp.MustCompile(`read-unsubscribed-ok:[ \t]+\S`)
)

const tail = " in readUnsubscribed and no unregister: the point left the subscribed state, so the driver must " +
	"unregister for changes or cease polling, not read it once more -- unregister the point (poll scheduler " +
	"unsubscribe, COV unregister), or put \"// read-unsubscribed-ok: <reason>\" on the line above " +
	"(types/driver-authoring.md § 2)"

// Check reports each readUnsubscribed that polls or sends and never unregisters.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	decls := javasrc.Decls(toks)
	var out []lint.Finding
	for i, d := range decls {
		if d.Name != "readUnsubscribed" {
			continue
		}
		line, call, unreg := d.Line, "", false // a poll only a helper makes is reported at the method name
		reach := linescan.Reach(toks, decls, []int{i})
		reached := []int{i} // the method itself first, then the helpers it reaches, in source order
		for j := range decls {
			if _, ok := reach[j]; ok && j != i {
				reached = append(reached, j)
			}
		}
		for _, j := range reached {
			b := toks[decls[j].Body[0]:decls[j].Body[1]]
			for k, t := range b {
				if t.Kind != javasrc.TokIdent || k+1 >= len(b) || b[k+1].Text != "(" || k > 0 && b[k-1].Text == "new" {
					continue
				}
				unreg = unreg || unregisters.MatchString(t.Text)
				if polls[t.Text] && call == "" {
					call = t.Text
					if j == i {
						line = t.Line
					}
				}
			}
		}
		if call == "" || unreg || linescan.WaivedAbove(f, line, marker, false) {
			continue
		}
		out = append(out, lint.Finding{Line: line + 1, Msg: call + "() call" + tail})
	}
	return out, nil
}
