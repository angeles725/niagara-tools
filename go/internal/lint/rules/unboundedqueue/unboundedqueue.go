// Package unboundedqueue is lint-unbounded-queue (issues #1204, #1565): `new Queue()` or `new CoalesceQueue()` with no
// size, in a file that also uses a Worker, and the unbounded JDK equivalents in any file: Executors.newSingleThread-
// Executor and newFixedThreadPool (a LinkedBlockingQueue with no capacity behind them), `new LinkedBlockingQueue()`
// with no capacity, `new LinkedBlockingDeque()` with none, and any `new ConcurrentLinkedQueue`. Both no-argument
// constructors of the Baja classes set a max size of Integer.MAX_VALUE
// (javax/baja/util/Queue.java:35-37, CoalesceQueue.java:37-39), so a queue behind a blocked worker grows in the heap
// without limit; the station's own alarm service fails that way (corpus B667 §667.2, §667.3). toolbelt/
// lint-unbounded-queue.sh is the wrapper and its header is the user-facing contract.
//
// A per-file rule over *.java, srcTest/ and a part's own test/ and build/ not entered. Java is read as javasrc
// tokens (comments blanked, a literal one token), so a call in a comment or a string is not code. A row is each
// `new [pkg.]Queue()` and `new [pkg.]CoalesceQueue()` with an empty argument list, at the line of `new`, when the
// file names Worker or BWorker as an identifier: the queue "feeds a worker" is read from the file, not followed
// through the data flow.
package unboundedqueue

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the lint name printed in every row.
const ID = "lint-unbounded-queue"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-unbounded-queue.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

const msg = " has no size, so its max size is Integer.MAX_VALUE: behind a Worker it grows in the heap for as long as the worker is blocked;" +
	" pass a size, new Queue(200), and decide what a full queue does, enqueue throws QueueFullException" +
	" (types/logic-authoring.md § Provider-in-service pattern)"

// queues are the two classes of javax.baja.util whose no-argument constructor is unbounded.
var queues = map[string]bool{"Queue": true, "CoalesceQueue": true}

// Check reports each empty-argument construction of a Queue or CoalesceQueue in a file that names a Worker, and,
// in any file, an unbounded JDK executor or queue (jdk.go).
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	worker := namesWorker(toks)
	var out []lint.Finding
	for k, t := range toks {
		if t.Kind != javasrc.TokIdent {
			continue
		}
		if t.Text == "Executors" {
			if m, ok := executorRow(toks, k); ok {
				out = append(out, lint.Finding{Line: t.Line + 1, Msg: m})
			}
			continue
		}
		if t.Text != "new" || (k > 0 && toks[k-1].Text == ".") {
			continue
		}
		name, args, ok := construction(toks, k)
		switch {
		case !ok:
		case queues[name] && args == 0 && worker:
			out = append(out, lint.Finding{Line: t.Line + 1, Msg: "new " + name + "()" + msg})
		case jdkQueues[name] != "" && (args == 0 || name == "ConcurrentLinkedQueue"):
			out = append(out, lint.Finding{Line: t.Line + 1, Msg: fmt.Sprintf(jdkMsg, name, jdkQueues[name])})
		}
	}
	return out, nil
}

// namesWorker: the file uses the identifier Worker (javax.baja.util.Worker) or BWorker.
func namesWorker(toks []javasrc.Token) bool {
	for _, t := range toks {
		if t.Kind == javasrc.TokIdent && (t.Text == "Worker" || t.Text == "BWorker") {
			return true
		}
	}
	return false
}
