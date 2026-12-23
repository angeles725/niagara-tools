package bqllex

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// runBatch lexes the queries in one JVM and prints one row each: OK <file>:<line> <query>, or FAIL with the
// tokenizer's error, else the shape error, before the query, then the SUMMARY row. The exit is 1 when any query failed.
func runBatch(s cli.Stdio, java, javac string, cp []string, qs []Query, dynamic int) int {
	var results []string
	if len(qs) > 0 {
		dir, err := ensureHelper(javac, cacheRoot(s), cp)
		if err == nil {
			results, err = lex(java, dir, cp, qs)
		}
		if err != nil {
			fmt.Fprintf(s.Err, "bql-lex: %v\n", err)
			return exitJVM
		}
	}
	fails := 0
	for i, q := range qs {
		bad := results[i]
		if bad == "" {
			bad = q.Shape
		}
		if bad == "" {
			fmt.Fprintf(s.Out, "OK    %s:%d  %s\n", q.File, q.Line, oneLine(q.Text))
			continue
		}
		fails++
		fmt.Fprintf(s.Out, "FAIL  %s:%d  %s: %s\n", q.File, q.Line, bad, oneLine(q.Text))
	}
	fmt.Fprintf(s.Out, "SUMMARY  bql-lex  queries=%d ok=%d fail=%d skipped=%d\n",
		len(qs), len(qs)-fails, fails, dynamic)
	if fails > 0 {
		return exitFail
	}
	return 0
}

// oneLine is the query on one line, cut at 100 characters.
func oneLine(q string) string {
	q = strings.Join(strings.Fields(q), " ")
	if r := []rune(q); len(r) > 100 {
		return string(r[:99]) + "…"
	}
	return q
}
