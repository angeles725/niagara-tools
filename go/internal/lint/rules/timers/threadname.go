package timers

import (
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

// threadNameRows is thread-name (WARN, issue #1565 D3): a thread built with new Thread() or new Thread(r), and an
// Executors factory called with no ThreadFactory. The class is the B* class of the file. One row per site, at its line.
func (r *run) threadNameRows(s *source, class string) {
	toks := javasrc.Tokens(s.Stripped())
	for k, t := range toks {
		if t.Kind != javasrc.TokIdent || k+2 >= len(toks) {
			continue
		}
		switch {
		case t.Text == "new" && toks[k+1].Text == "Thread" && toks[k+2].Text == "(" && linescan.Args(toks, k+2) <= 1:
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
