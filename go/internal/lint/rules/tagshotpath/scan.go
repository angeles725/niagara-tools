// The token scans of lint-tags-hot-path: the tag-API calls of a file and the loops around them (the rule is in tagshotpath.go).

package tagshotpath

import (
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// read is one tag-API call: the token index of its name and how a row writes it.
type read struct {
	at   int
	call string
}

// tagReads lists, in token order, the .tags().get(, .tags().contains( and .relations() calls of toks.
func tagReads(toks []javasrc.Token) []read {
	var out []read
	for k := 1; k+2 < len(toks); k++ {
		if toks[k-1].Text != "." || toks[k+1].Text != "(" || toks[k+2].Text != ")" {
			continue
		}
		switch toks[k].Text {
		case "relations":
			out = append(out, read{k, ".relations()"})
		case "tags":
			if k+5 < len(toks) && toks[k+3].Text == "." && toks[k+5].Text == "(" && (toks[k+4].Text == "get" || toks[k+4].Text == "contains") {
				out = append(out, read{k, ".tags()." + toks[k+4].Text + "("})
			}
		}
	}
	return out
}

// inLoop: token at lies in the body of a loop of the declaration d.
func inLoop(toks []javasrc.Token, d javasrc.Decl, at int) bool {
	for _, l := range linescan.Loops(toks, d.Body) {
		if at >= l.Body[0] && at < l.Body[1] {
			return true
		}
	}
	return false
}
