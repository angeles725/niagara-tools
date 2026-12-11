package retroissues

import (
	"strings"
	"testing"
)

// S3 of kit-retro-issues-auto-and-folds: a re-run files nothing. Both keys are covered, with the remote holding what the
// first run created: the retro row's #N (tracked, no gh call needed) and, when the write-back never happened, the
// hidden marker in the issue (exists, open or closed, never reopened).
func TestRerunFilesNothingByWriteBackAndByMarker(t *testing.T) {
	for _, state := range []string{"OPEN", "CLOSED"} {
		e := newEnv(t)
		p := e.kitRetro("2026-02-01-alpha.md", retroWith("pending", rowOpen+rowOpenMCP))
		original := e.read(p)
		if code, out, _ := e.run("--apply", "--write-back", p); code != 0 || !strings.Contains(out, "2 created") {
			t.Fatalf("first run: exit %d\n%s", code, out)
		}
		filed := e.read(p)
		e.gh.calls, e.gh.stdins, e.gh.next = nil, nil, 0
		e.gh.labeled = "[" +
			`{"number":101,"title":"t1","state":"` + state + `","body":"x\n<!-- retro-delta: alpha Δ4 -->","labels":[],"comments":[]},` +
			`{"number":102,"title":"t2","state":"` + state + `","body":"x\n<!-- retro-delta: alpha Δ5 -->","labels":[],"comments":[]}]`

		// 1. the row carries #N: tracked, nothing planned
		code, out, _ := e.run("--apply", "--write-back", p)
		if code != 0 || !strings.Contains(out, "0 created") || !strings.Contains(out, "2 tracked") || e.read(p) != filed {
			t.Errorf("%s, written back: exit %d\n%s", state, code, out)
		}
		// 2. the write-back is lost (a reverted retro): the marker still says the issue exists
		e.write(p, original)
		code, out, _ = e.run("--apply", "--write-back", p)
		if code != 0 || !strings.Contains(out, "0 created") || !strings.Contains(out, "2 exist") {
			t.Errorf("%s, marker only: exit %d\n%s", state, code, out)
		}
		for _, w := range []string{"issue create", "issue comment", "issue reopen", "issue edit", "issue close"} {
			if e.gh.called(w) != 0 {
				t.Errorf("%s: a re-run called %q: %q", state, w, e.gh.calls)
			}
		}
		if !strings.Contains(e.read(p), "no issue yet #101 |") {
			t.Errorf("%s: the marker match should restore the row's #N:\n%s", state, e.read(p))
		}
	}
}

func TestAppliedAndDismissedRowsAreNeverFiledEvenUnderApply(t *testing.T) {
	e := newEnv(t)
	p := e.kitRetro("2026-02-01-alpha.md", retroWith("pending", rowApplied+rowDismissed))
	before := e.read(p)
	code, out, _ := e.run("--apply", "--write-back", p)
	if code != 0 || !strings.Contains(out, "0 created") || !strings.Contains(out, "2 skipped (applied)") || e.gh.called("issue create") != 0 || e.read(p) != before {
		t.Errorf("exit %d, calls %q\n%s", code, e.gh.calls, out)
	}
}
