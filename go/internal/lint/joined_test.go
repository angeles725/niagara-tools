package lint

import (
	"fmt"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// A joined scan must not fall back to collecting all the input files for CheckTree.
type countingRule struct{ joinedFake }

type counter struct{ files int }

func (countingRule) NewJoinedScan() JoinedScan { return &counter{} }
func (c *counter) Add(*javasrc.File)           { c.files++ }
func (c *counter) Finish() ([]Finding, error) {
	return []Finding{{Severity: Summary, Msg: fmt.Sprintf("files=%d", c.files)}}, nil
}

func TestJoinedScanIsPerRunAndDiscardsStoppedResults(t *testing.T) {
	a := tree(t, map[string]string{"A.java": "x\n"})
	b := tree(t, map[string]string{"B.java": "y\n"})
	empty := t.TempDir()
	var calls []int
	sp := treeSpec(countingRule{joinedFake{&calls}})
	sp.Joined, sp.EmptyError = true, EmptyRow{Msg: "no sources"}
	for _, tc := range []struct {
		roots []string
		code  int
		want  string
	}{
		{[]string{a, b}, 0, "SUMMARY  lint-j  files=2\n"},
		{[]string{a, empty}, 3, "ERROR  lint-j  " + empty + "  no sources\n"},
		{[]string{b}, 0, "SUMMARY  lint-j  files=1\n"},
	} {
		s, out, errs := stdio()
		code := Run([]Spec{sp}, "lint-j", Args{Roots: tc.roots}, s)
		if code != tc.code || out.String() != tc.want || errs.Len() != 0 || len(calls) != 0 {
			t.Fatalf("roots %v: exit %d stdout %q stderr %q CheckTree calls %v", tc.roots, code, out, errs, calls)
		}
	}
}
