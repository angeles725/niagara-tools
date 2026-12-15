// Package unboundedthread is lint-unbounded-thread (issue #1549): a thread or an executor that nothing bounds, in main
// sources. `new Thread(...)` starts a thread the framework never stops and no cap limits; Executors.newCachedThreadPool
// starts a thread for every task that finds none idle; Executors.newFixedThreadPool and newSingleThreadExecutor queue
// their tasks in a LinkedBlockingQueue with no capacity. Tridium's off-engine ladder is Clock.schedule for short timed
// callbacks, a BJob for a long run and a BWorker over a bounded Queue for a stream of work (devguide
// execution.txt:46-62; javax/baja/util/Queue.java:9-15: the no-argument Queue holds Integer.MAX_VALUE, so the bound is
// the constructor's argument). WARN, never a verdict: a named dedicated thread is production-grade when it is the only
// one and is stopped. toolbelt/lint-unbounded-thread.sh is the wrapper and its header is the user-facing contract; the
// guide is types/background-worker.md § 2.
//
// A per-file rule over *.java (srcTest/ and a part's own test/ and build/ not entered), read as javasrc tokens, so a
// call in a comment or a string is not code. A row is each `new [pkg.]Thread(` and each `Executors.<factory>(` of the
// three above, at its line. `// unbounded-thread-ok: <reason>` on the line above, or at the end of the line, waives it;
// a marker with no reason, one further up and one in a string do not. A ThreadPoolExecutor built with a bounded queue
// is no row; an unbounded queue handed to one is lint-unbounded-queue's. The `new Thread(` of a ThreadFactory's
// newThread(Runnable) is no row either: that factory is how a bounded pool names its threads.
package unboundedthread

import (
	"fmt"
	"regexp"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-unbounded-thread"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-unbounded-thread.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

const tail = "; hand the work to a BWorker over a bounded Queue (new Queue(capacity)) and stop it in stopped(), " +
	"or put \"// unbounded-thread-ok: <reason>\" on the line above (types/background-worker.md § 2)"

const (
	threadMsg = "new Thread(...) starts a thread that nothing bounds: a caller can start as many as it likes, and the " +
		"framework never stops one a component started" + tail
	cachedMsg = "Executors.newCachedThreadPool() starts a new thread for every task that finds none idle, with no upper " +
		"limit" + tail
	queuedMsg = "Executors.%s() queues its tasks in a LinkedBlockingQueue with no capacity, so a producer that outruns " +
		"the pool grows it without limit" + tail
)

// factories are the Executors methods that are unbounded, with the row each gives.
var factories = map[string]string{
	"newCachedThreadPool":     cachedMsg,
	"newFixedThreadPool":      queuedMsg,
	"newSingleThreadExecutor": queuedMsg,
}

var marker = regexp.MustCompile(`unbounded-thread-ok:[ \t]+\S`)

// Check reports each new Thread( and each unbounded Executors factory call that no marker waives.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	decls := javasrc.Decls(toks)
	var out []lint.Finding
	for k, t := range toks {
		msg := ""
		switch {
		case t.Kind != javasrc.TokIdent:
		case t.Text == "new" && (k == 0 || toks[k-1].Text != ".") && newsThread(toks, k) && !inFactory(toks, decls, k):
			msg = threadMsg
		case t.Text == "Executors" && k+3 < len(toks) && toks[k+1].Text == "." && toks[k+3].Text == "(":
			if m := factories[toks[k+2].Text]; m == queuedMsg {
				msg = fmt.Sprintf(queuedMsg, toks[k+2].Text)
			} else {
				msg = m
			}
		}
		if msg != "" && !waived(f, t.Line) {
			out = append(out, lint.Finding{Line: t.Line + 1, Msg: msg})
		}
	}
	return out, nil
}

// newsThread: toks[k] is `new`; `new Thread (`, with any package prefix, is a thread.
func newsThread(toks []javasrc.Token, k int) bool {
	j := k + 1
	for j+2 < len(toks) && toks[j].Kind == javasrc.TokIdent && toks[j+1].Text == "." {
		j += 2
	}
	return j+1 < len(toks) && toks[j].Text == "Thread" && toks[j+1].Text == "("
}

// inFactory: token k sits in a ThreadFactory.newThread(Runnable) body, the way a bounded pool names its threads.
func inFactory(toks []javasrc.Token, decls []javasrc.Decl, k int) bool {
	i, ok := linescan.Enclosing(decls, k)
	return ok && decls[i].Name == "newThread" && len(decls[i].Params) == 1 && decls[i].Params[0] == "Runnable"
}

// waived: a marker with a reason on the comment line above (0-based line), or in a comment at the end of the line.
func waived(f *javasrc.File, line int) bool {
	if linescan.WaivedAbove(f, line, marker, false) {
		return true
	}
	return line < len(f.Raw) && marker.MatchString(f.Raw[line]) && !marker.MatchString(f.Stripped()[line])
}
