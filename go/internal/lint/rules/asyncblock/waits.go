package asyncblock

import (
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/callbacks"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// futureTypes are the declared types whose get() waits for another thread.
var futureTypes = map[string]bool{"Future": true, "CompletableFuture": true, "ScheduledFuture": true, "RunnableFuture": true,
	"FutureTask": true, "ForkJoinTask": true}

// futureGet reports whether toks[i] is the name of a value declared as a Future and `.get()` or `.get(timeout, unit)`
// follows it with no `.isDone(` on that name before it in the body that starts at from.
func futureGet(toks []javasrc.Token, from, i int) bool {
	if i+3 >= len(toks) || toks[i+1].Text != "." || toks[i+2].Text != "get" || toks[i+3].Text != "(" {
		return false
	}
	if n := linescan.Args(toks, i+3); n != 0 && n != 2 {
		return false
	}
	for k := from; k+2 < i; k++ {
		if toks[k].Text == toks[i].Text && toks[k+1].Text == "." && toks[k+2].Text == "isDone" {
			return false
		}
	}
	return declaredFuture(toks, toks[i].Text)
}

// declaredFuture reports a declaration `Future<...> name` (or another of futureTypes) before one of = ; , ) :
func declaredFuture(toks []javasrc.Token, name string) bool {
	for k := 0; k+2 < len(toks); k++ {
		if !futureTypes[toks[k].Text] {
			continue
		}
		j, depth := k+1, 0
		for ; j < len(toks) && (toks[j].Text == "<" || depth > 0); j++ {
			switch toks[j].Text {
			case "<":
				depth++
			case ">":
				depth--
			}
		}
		if j+1 < len(toks) && toks[j].Text == name {
			switch toks[j+1].Text {
			case "=", ";", ",", ")", ":":
				return true
			}
		}
	}
	return false
}

// helperHits are the blocking constructs of the private methods that decls[from] calls (one level), each naming its
// method. A call written in a lambda or an anonymous class was handed over and is not followed.
func helperHits(toks []javasrc.Token, decls []javasrc.Decl, from int) []string {
	var hits []string
	seen := map[int]bool{}
	skip := callbacks.Detached(toks, decls[from].Body)
	for _, h := range linescan.Helpers(toks, decls, from) {
		if seen[h.Decl] || callbacks.In(skip, h.At) {
			continue
		}
		seen[h.Decl] = true
		d := decls[h.Decl]
		for _, hit := range blockingOutside(toks, d.Body, callbacks.Detached(toks, d.Body)) {
			hits = append(hits, hit+" in "+d.Name+"()")
		}
	}
	return hits
}
