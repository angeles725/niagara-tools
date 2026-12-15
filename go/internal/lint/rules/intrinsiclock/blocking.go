package intrinsiclock

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/asyncblock"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// il4 is the row for a blocking call made while a lock is held (issue #1565 D4).
const il4 = "IL4 blocking call while the lock is held (%s): every thread that needs the lock waits as long as this " +
	"one does; wait or read first and take the lock only to update the state" + where

// lock is one held lock: the line token of its synchronized keyword, the tokens it covers and what it locks
// ("this" for a synchronized method, the expression text for a block).
type lock struct {
	at   int
	r    region
	name string
}

// render is the tokens' text without spaces.
func render(ts []javasrc.Token) string {
	var b strings.Builder
	for _, t := range ts {
		b.WriteString(t.Text)
	}
	return b.String()
}

// blockingRows reports, per lock, the blocking calls made directly under it: asyncblock's list (Thread.sleep, an
// HTTP or stream call, sendSync, a BQL get) plus Future.get(), join() and a wait() on an object other than the lock
// itself (the own-monitor wait releases the lock). A lambda or anonymous-class body and a nested lock are left out:
// the first runs later, the second is judged on its own row.
func blockingRows(toks []javasrc.Token, locks []lock, deferred []region) []lint.Finding {
	futures := futureNames(toks)
	var out []lint.Finding
	for _, l := range locks {
		var skip [][2]int
		for _, d := range deferred {
			skip = append(skip, [2]int{d.from, d.to})
		}
		for _, n := range locks {
			if n.r.from > l.r.from && n.r.to <= l.r.to {
				skip = append(skip, [2]int{n.r.from, n.r.to})
			}
		}
		hits := asyncblock.Blocking(toks, [2]int{l.r.from, l.r.to}, skip)
		hits = append(hits, waits(toks, l, skip, futures)...)
		if len(hits) > 0 {
			out = append(out, lint.Finding{Line: toks[l.at].Line + 1, Msg: fmt.Sprintf(il4, strings.Join(hits, ", "))})
		}
	}
	return out
}

// waits are the Future.get(), join() and foreign wait() calls under lock l, one per label.
func waits(toks []javasrc.Token, l lock, skip [][2]int, futures map[string]bool) []string {
	var out []string
	seen := map[string]bool{}
	for k := l.r.from + 1; k+2 < l.r.to; k++ {
		if toks[k].Kind != javasrc.TokIdent || toks[k+1].Text != "(" || inRange(skip, k) {
			continue
		}
		recv, dotted := "", k > 0 && toks[k-1].Text == "."
		if dotted && k > 1 && toks[k-2].Kind == javasrc.TokIdent {
			recv = toks[k-2].Text
		}
		label := ""
		switch name := toks[k].Text; {
		case name == "get" && recv != "" && futures[recv] && linescan.Args(toks, k+1) != 1:
			label = "Future.get()"
		case name == "join" && dotted && linescan.Args(toks, k+1) <= 1:
			label = "join()"
		case name == "wait" && (dotted && recv != "" && recv != l.name || !dotted && l.name != "this"):
			label = "wait()"
		}
		if label != "" && !seen[label] {
			seen[label] = true
			out = append(out, fmt.Sprintf("%s line %d", label, toks[k].Line+1))
		}
	}
	return out
}

func inRange(rs [][2]int, k int) bool {
	for _, r := range rs {
		if r[0] <= k && k < r[1] {
			return true
		}
	}
	return false
}

// futureNames are the names declared with a type that ends in Future (Future, CompletableFuture, IFuture), with or
// without type arguments: `Future<String> f`, `IFuture reply`. A name is not scoped; two methods that reuse it
// share it.
func futureNames(toks []javasrc.Token) map[string]bool {
	out := map[string]bool{}
	for k, t := range toks {
		if t.Kind != javasrc.TokIdent || !strings.HasSuffix(t.Text, "Future") {
			continue
		}
		j := k + 1
		if j < len(toks) && toks[j].Text == "<" {
			for depth := 0; j < len(toks); j++ {
				if toks[j].Text == "<" {
					depth++
				} else if toks[j].Text == ">" {
					if depth--; depth == 0 {
						j++
						break
					}
				}
			}
		}
		if j < len(toks) && toks[j].Kind == javasrc.TokIdent {
			out[toks[j].Text] = true
		}
	}
	return out
}
