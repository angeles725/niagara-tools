package timers

import (
	"regexp"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// unnamed are the Executors factories that name no thread, with the argument count that omits the ThreadFactory
// (newFixedThreadPool(n) and newScheduledThreadPool(n) take the factory second; the others take it first).
var unnamed = map[string]int{
	"newSingleThreadExecutor": 0, "newCachedThreadPool": 0, "newSingleThreadScheduledExecutor": 0,
	"newFixedThreadPool": 1, "newScheduledThreadPool": 1,
}

const threadNameWhy = " -- no name: a thread dump shows Thread-N or pool-N-thread-M and cannot tell the module " +
	"apart; name it with new Thread(r, \"<module>-<purpose>\") or give the executor a ThreadFactory that names its " +
	"threads (types/logic.md Name every thread)"

// unnamedThreads are Thread and the Thread subclasses of the file that cannot name themselves: no constructor and
// no setName in the class.
func unnamedThreads(toks []javasrc.Token) map[string]bool {
	classes := javasrc.Classes(toks)
	sub := javasrc.Descendants(classes, "Thread")
	for _, c := range classes {
		if slices.ContainsFunc(toks[c.Body[0]:c.Body[1]], func(t javasrc.Token) bool { return t.Text == "setName" }) {
			delete(sub, c.Name)
		}
	}
	for _, d := range javasrc.Decls(toks) {
		if d.Name == d.Class {
			delete(sub, d.Class)
		}
	}
	sub["Thread"] = true
	return sub
}

// newThreadCode is the pattern of a `new Thread(`, or of a `new` of a subclass of Thread the file declares.
func newThreadCode(toks []javasrc.Token) string {
	built := []string{"Thread"}
	for name := range javasrc.Descendants(javasrc.Classes(toks), "Thread") {
		built = append(built, regexp.QuoteMeta(name))
	}
	slices.Sort(built)
	return notWord + `new` + sp + `+(` + strings.Join(built, "|") + `)` + sp + `*\(`
}

// threadNameRows is thread-name (WARN, issue #1565 D3): a thread built with new Thread() or new Thread(r) (or a
// subclass of unnamedThreads), and an Executors factory called with no ThreadFactory. The class is the B* class of the file. One row per site, at its line.
func (r *run) threadNameRows(s *source, class string) {
	toks := javasrc.Tokens(s.lines())
	threads := unnamedThreads(toks)
	for k, t := range toks {
		if t.Kind != javasrc.TokIdent || k+2 >= len(toks) {
			continue
		}
		switch {
		case t.Text == "new" && threads[toks[k+1].Text] && toks[k+2].Text == "(" && linescan.Args(toks, k+2) <= 1:
			args := "()"
			if linescan.Args(toks, k+2) == 1 {
				args = "(r)"
			}
			r.row(lint.Warn, "thread-name", s, t.Line+1, class+" creates a thread with new Thread"+args+threadNameWhy)
		case t.Text == "Executors" && toks[k+1].Text == "." && k+3 < len(toks) && toks[k+3].Text == "(":
			if n, ok := unnamed[toks[k+2].Text]; ok && linescan.Args(toks, k+3) == n {
				what := " creates an executor with Executors." + toks[k+2].Text + "()"
				r.row(lint.Warn, "thread-name", s, t.Line+1, class+what+threadNameWhy)
			}
		}
	}
}
