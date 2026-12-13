// The token scans of lint-output-image-default: which fields are output images, which methods run periodically, and where an image is sent.

package outputimagedefault

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

func itoa(n int) string { return strconv.Itoa(n) }

var (
	primitive = map[string]bool{"byte": true, "short": true, "int": true, "long": true, "boolean": true, "char": true}
	imageName = regexp.MustCompile(`(?i)out|image|buffer|buf|bits|coil|relay`)
	sendName  = regexp.MustCompile(`(?i)^(send|write|transmit|push|flush|put|emit|output|publish|post|update)`)
	markName  = regexp.MustCompile(`(?i)written|known|valid|touched|seeded|isset|hasvalue|present|initialized`)
)

// isImage: a non-static field that is a primitive array initialised by new T[n] or a {...} list, or an integer named like an output image
// initialised to a number.
func isImage(toks []javasrc.Token, f javasrc.Field) bool {
	if f.Static || f.Init[0] >= f.Init[1] {
		return false
	}
	init := toks[f.Init[0]:f.Init[1]]
	if t, ok := strings.CutSuffix(f.Type, "[]"); ok {
		return primitive[t] && (init[0].Text == "{" || init[0].Text == "new" && len(init) > 2 && init[1].Text == t && init[2].Text == "[")
	}
	return primitive[f.Type] && f.Type != "boolean" && f.Type != "char" && imageName.MatchString(f.Name) && init[len(init)-1].Kind == javasrc.TokNumber && len(init) <= 2
}

// seeded: the field is assigned outside its initialiser (name = ...) or filled (Arrays.fill(name, ...)) somewhere in the class body.
func seeded(toks []javasrc.Token, body [2]int, f javasrc.Field) bool {
	for k := body[0]; k+2 < body[1]; k++ {
		if toks[k].Text != f.Name || k >= f.Init[0]-2 && k < f.Init[1] || k == 0 || toks[k-1].Text == "." && (k < 2 || toks[k-2].Text != "this") {
			continue
		}
		if toks[k+1].Text == "=" && toks[k+2].Text != "=" && toks[k-1].Text != "=" && toks[k-1].Text != "!" {
			return true
		}
		if k >= 4 && toks[k-1].Text == "(" && toks[k-2].Text == "fill" && toks[k-3].Text == "." && toks[k-4].Text == "Arrays" {
			return true
		}
	}
	return false
}

// periodicDecls maps the index of each method that runs periodically (a ticket handler, a poll or ping callback, run() or a same-class
// method one of them calls) to how a row names it, and to the seed it is reached from.
func periodicDecls(toks []javasrc.Token, decls []javasrc.Decl) map[int]periodicAt {
	out := map[int]periodicAt{}
	var seeds []int
	for i, label := range linescan.Callbacks(toks, decls) {
		if strings.Contains(label, "ticket handler") || strings.Contains(label, "poll/ping") {
			out[i] = periodicAt{label, i}
		}
	}
	for i, d := range decls {
		if d.Name == "run" && len(d.Params) == 0 {
			seeds = append(seeds, i)
			out[i] = periodicAt{"a thread (run())", i}
		}
	}
	for i, r := range linescan.Reach(toks, decls, seeds) {
		if _, done := out[i]; !done {
			out[i] = periodicAt{decls[i].Name + "(), called from " + out[r].label, r}
		}
	}
	return out
}

type periodicAt struct {
	label string
	root  int // the index of the callback it is reached from
}

type send struct {
	at    int // the token index of the call
	where string
}

// sentFrom finds the first periodic method inside the class body that passes the field whole to a send call with no mark before it.
func sentFrom(toks []javasrc.Token, decls []javasrc.Decl, periodic map[int]periodicAt, body [2]int, name string) (send, bool) {
	for i, d := range decls {
		p, ok := periodic[i]
		if !ok || d.Body[0] < body[0] || d.Body[1] > body[1] {
			continue
		}
		for k := d.Body[0]; k+1 < d.Body[1]; k++ {
			if toks[k].Kind != javasrc.TokIdent || toks[k+1].Text != "(" || !sendName.MatchString(toks[k].Text) || !passes(toks, k+1, name) {
				continue
			}
			if !marked(toks[d.Body[0]:k]) && !marked(toks[decls[p.root].Body[0]:decls[p.root].Body[1]]) {
				return send{k, p.label}, true
			}
		}
	}
	return send{}, false
}

// passes: the call whose ( is at open has the field as a bare argument name, not as an element (name[...]).
func passes(toks []javasrc.Token, open int, name string) bool {
	for j := open + 1; j < linescan.CloseParen(toks, open) && j+1 < len(toks); j++ {
		if toks[j].Text == name && toks[j+1].Text != "[" && (toks[j-1].Text != "." || j >= 2 && toks[j-2].Text == "this") {
			return true
		}
	}
	return false
}

// marked: the tokens name a per-channel written mark.
func marked(ts []javasrc.Token) bool {
	for _, t := range ts {
		if t.Kind == javasrc.TokIdent && markName.MatchString(t.Text) {
			return true
		}
	}
	return false
}
