package retroissues

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	buildRow = "| Δ1 | **Build lint.** A lint for the descriptor | `toolbelt/lint-descriptor.sh` | t |\n"
	mcpRow   = "| Δ1 | **Slots filter.** The n4_read_slots filter loses a key | `go/internal/mcpn4/slots.go` | t |\n"
)

// sameStem writes a retro named x in build-n4-module-kit/retros and one named x in mcp-n4-kit/retros.
func sameStem(e *env) (build, mcp string) {
	dir := filepath.Join(filepath.Dir(e.kit), "mcp-n4-kit", "retros")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		e.t.Fatal(err)
	}
	build = e.kitRetro("2026-02-01-x.md", retroWith("pending", buildRow))
	mcp = e.write(filepath.Join(dir, "2026-02-02-x.md"), retroWith("pending", mcpRow))
	return build, mcp
}

// issuesJSON renders the labeled listing of the fake gh.
func issuesJSON(t *testing.T, bodies ...string) string {
	t.Helper()
	var list []map[string]any
	for i, b := range bodies {
		list = append(list, map[string]any{"number": 201 + i, "title": "t", "state": "OPEN", "body": b, "labels": []any{}, "comments": []any{}})
	}
	out, err := json.Marshal(list)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// Two kit retros that share a stem are qualified by their kit, so their markers differ and a rerun finds both.
func TestSameStemInTwoKitsGetsKitQualifiedMarkersAndReruns(t *testing.T) {
	e := newEnv(t)
	b, m := sameStem(e)
	code, out, errs := e.run("--apply", b, m)
	if code != 0 || errs != "" || !strings.Contains(out, "2 created") {
		t.Fatalf("exit %d, stderr %q\n%s", code, errs, out)
	}
	bodies := strings.Join(e.gh.stdins, "\n")
	for _, want := range []string{
		"<!-- retro-delta: build-n4-module-kit/x Δ1 -->", "<!-- retro-delta: mcp-n4-kit/x Δ1 -->",
		"retro build-n4-module-kit/x Δ1", "retro mcp-n4-kit/x Δ1",
	} {
		if !strings.Contains(bodies, want) {
			t.Errorf("no %q in what gh was given:\n%s", want, bodies)
		}
	}
	if strings.Contains(bodies, "retro-delta: x ") {
		t.Errorf("a bare marker was written:\n%s", bodies)
	}
	var first, second string
	for _, s := range e.gh.stdins {
		if strings.Contains(s, "build-n4-module-kit/x Δ1 -->") {
			first = s
		}
		if strings.Contains(s, "mcp-n4-kit/x Δ1 -->") {
			second = s
		}
	}
	e.gh.calls, e.gh.stdins, e.gh.next = nil, nil, 0
	e.gh.labeled = issuesJSON(t, first, second)
	code, out, errs = e.run("--apply", b, m)
	if code != 0 || errs != "" || !strings.Contains(out, "0 created") || !strings.Contains(out, "2 exist") || e.gh.called("issue create") != 0 {
		t.Errorf("rerun: exit %d, stderr %q, calls %q\n%s", code, errs, e.gh.calls, out)
	}
}

// A stem that is unique in the run keeps its bare marker, so every issue filed before is still found.
func TestUniqueKitStemKeepsItsBareMarker(t *testing.T) {
	e := newEnv(t)
	b, _ := sameStem(e)
	code, out, errs := e.run("--apply", b)
	if code != 0 || errs != "" || !strings.Contains(out, "1 created") {
		t.Fatalf("exit %d, stderr %q\n%s", code, errs, out)
	}
	if bodies := strings.Join(e.gh.stdins, "\n"); !strings.Contains(bodies, "<!-- retro-delta: x Δ1 -->") || strings.Contains(bodies, "-kit/x") {
		t.Errorf("the marker of a unique stem changed:\n%s", bodies)
	}
	e.gh.calls, e.gh.stdins = nil, nil
	e.gh.labeled = issuesJSON(t, buildRow+"\n**Source:** retro x Δ1\n\n<!-- retro-delta: x Δ1 -->\n")
	if code, out, _ = e.run(b); code != 0 || !strings.Contains(out, "1 exist") || !strings.Contains(out, "0 to create") {
		t.Errorf("an old marker was not found: exit %d\n%s", code, out)
	}
}

// An issue filed under the bare stem, before the stem was shared, is taken for the retro whose row text it holds, and
// only that one: the other retro's row is a new delta (never a second issue for the first).
func TestBareMarkerOfAnEarlierRunIsTakenByTheRetroWhoseRowItHolds(t *testing.T) {
	e := newEnv(t)
	b, m := sameStem(e)
	e.gh.labeled = issuesJSON(t, "**Build lint.** A lint for the descriptor\n\n**Target:** `toolbelt/lint-descriptor.sh`\n\n**Source:** retro x Δ1\n\n<!-- retro-delta: x Δ1 -->\n")
	code, out, errs := e.run(b, m)
	if code != 0 || errs != "" || !strings.Contains(out, "1 exist") || !strings.Contains(out, "1 to create") ||
		!strings.Contains(out, "retro build-n4-module-kit/x Δ1") || !strings.Contains(out, "create: mcp-n4: ") {
		t.Errorf("exit %d, stderr %q\n%s", code, errs, out)
	}
}

// --only names a qualified retro by its qualified name; the bare stem names the row of both retros.
func TestQualifiedRetroIsNamedByEitherSpellingOfOnly(t *testing.T) {
	e := newEnv(t)
	b, m := sameStem(e)
	for spec, want := range map[string]string{"x:1": "2 to create", "mcp-n4-kit/x:1": "1 to create", "build-n4-module-kit/x:1": "1 to create"} {
		code, out, errs := e.run("--only", spec, b, m)
		if code != 0 || errs != "" || !strings.Contains(out, want) {
			t.Errorf("--only %s: exit %d, stderr %q\n%s", spec, code, errs, out)
		}
	}
}
