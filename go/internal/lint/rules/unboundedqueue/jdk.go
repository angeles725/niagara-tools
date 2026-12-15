package unboundedqueue

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

const (
	guide = " (types/logic-authoring.md § Provider-in-service pattern)"

	executorMsg = "Executors.%s() queues its work in an unbounded LinkedBlockingQueue, so a blocked task lets the " +
		"queue grow in the heap without limit; build the executor from new ThreadPoolExecutor(n, n, 0L, " +
		"TimeUnit.MILLISECONDS, new ArrayBlockingQueue<>(capacity), factory, new ThreadPoolExecutor.AbortPolicy()) " +
		"and decide what a full queue does" + guide

	jdkMsg = "new %s() %s: a producer that outruns its consumer grows it in the heap without limit; use new " +
		"ArrayBlockingQueue<>(capacity) or new LinkedBlockingQueue<>(capacity) and decide what a full queue does " +
		"(offer returns false)" + guide
)

// jdkQueues are the JDK queues that are unbounded when built without a capacity (ConcurrentLinkedQueue: always),
// with the reason each row gives.
var jdkQueues = map[string]string{
	"LinkedBlockingQueue":   "has no capacity, so it holds Integer.MAX_VALUE elements",
	"LinkedBlockingDeque":   "has no capacity, so it holds Integer.MAX_VALUE elements",
	"ConcurrentLinkedQueue": "has no bound at all",
}

// executors are the Executors factories whose pool queues work in an unbounded LinkedBlockingQueue.
var executors = map[string]bool{"newSingleThreadExecutor": true, "newFixedThreadPool": true}

// executorRow: toks[k] is the identifier Executors; `Executors . newFixedThreadPool (` is a row.
func executorRow(toks []javasrc.Token, k int) (string, bool) {
	if k+3 < len(toks) && toks[k+1].Text == "." && executors[toks[k+2].Text] && toks[k+3].Text == "(" {
		return fmt.Sprintf(executorMsg, toks[k+2].Text), true
	}
	return "", false
}

// construction reads `new a.b.Name [<...>] (` at toks[k] and returns the simple name and the number of tokens between
// the parentheses (0 for an empty argument list); ok is false when it is not a construction with an argument list.
func construction(toks []javasrc.Token, k int) (name string, args int, ok bool) {
	j := k + 1
	for j+2 < len(toks) && toks[j].Kind == javasrc.TokIdent && toks[j+1].Text == "." {
		j += 2
	}
	if j >= len(toks) || toks[j].Kind != javasrc.TokIdent {
		return "", 0, false
	}
	name, j = toks[j].Text, j+1
	if j < len(toks) && toks[j].Text == "<" { // a type argument list, possibly nested or empty (the diamond)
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
	if j+1 >= len(toks) || toks[j].Text != "(" {
		return "", 0, false
	}
	if toks[j+1].Text == ")" {
		return name, 0, true
	}
	return name, 1, true
}
