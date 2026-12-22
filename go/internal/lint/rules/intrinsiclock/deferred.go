package intrinsiclock

import "github.com/angeles725/niagara-tools/go/internal/javasrc"

// deferredBodies are the bodies that run later, not where they are written: each block lambda body (its "{" after
// "->") and each method body of an anonymous class. A lock taken inside one is not held under a lock around it.
func deferredBodies(toks []javasrc.Token, decls []javasrc.Decl) []region {
	var out []region
	for _, d := range decls {
		if d.Anonymous {
			out = append(out, region{d.Body[0], d.Body[1]})
		}
	}
	for k := 0; k+2 < len(toks); k++ {
		if toks[k].Text == "-" && toks[k+1].Text == ">" && toks[k+2].Text == "{" && toks[k].Kind == javasrc.TokPunct {
			if end := javasrc.CloseOf(toks, k+2); end < len(toks) {
				out = append(out, region{k + 2, end})
			}
		}
	}
	return out
}

// runsLater: a deferred body that starts inside lock region r holds token at, so the code at at does not run under r.
// The strict r.from < d.from keeps an anonymous synchronized method's own lock: its body is both r and d.
func runsLater(deferred []region, r region, at int) bool {
	for _, d := range deferred {
		// Mutation: IL3-deferred -- a lambda or anonymous method inside synchronized counts as a nested lock again
		if r.from < d.from && d.to <= r.to && d.from <= at && at < d.to {
			return true
		}
	}
	return false
}
