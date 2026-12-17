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

type rootCounter struct{ joinedFake }

func (rootCounter) NewRootScan() JoinedScan { return &counter{} }

func TestRootScanFinishesBeforeTheNextRoot(t *testing.T) {
	a := tree(t, map[string]string{"A.java": "x\n", "B.java": "y\n"})
	b := tree(t, map[string]string{"C.java": "z\n"})
	var calls []int
	sp := treeSpec(rootCounter{joinedFake{&calls}})
	sp.Joined = false
	s, out, errs := stdio()
	code := Run([]Spec{sp}, "lint-j", Args{Roots: []string{a, b}}, s)
	if code != 0 || out.String() != "SUMMARY  lint-j  files=2\nSUMMARY  lint-j  files=1\n" || errs.Len() != 0 || len(calls) != 0 {
		t.Fatalf("exit %d stdout %q stderr %q CheckTree calls %v", code, out, errs, calls)
	}
}
