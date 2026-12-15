package kitdoctor

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

var wantIDs = []string{
	"java8", "niagara-installs", "signing-config", "disk-gocache", "git-hooks", "skills-drift", "gh-auth",
}

func goodHost(t *testing.T) (Host, *fake) {
	f := &fake{res: allGood()}
	h := hostWith(f)
	home := t.TempDir()
	profile(t, home, ".tridium/security", "niagara.signing.xml", 0o600)
	h.Home = home
	h.Homes = []string{install(t, t.TempDir()+"/n", "4.15.6.20")}
	return h, f
}

func TestCheckAllReturnsOneRowPerCheckInOrder(t *testing.T) {
	h, _ := goodHost(t)
	rows := CheckAll(h)
	var ids []string
	for _, r := range rows {
		ids = append(ids, r.ID)
		if r.Status != Pass || r.Check == "" || r.Detail == "" {
			t.Errorf("row %+v: want PASS with a name and detail", r)
		}
	}
	if strings.Join(ids, ",") != strings.Join(wantIDs, ",") {
		t.Errorf("ids = %v, want %v", ids, wantIDs)
	}
}

func TestExitCodeFollowsTheKitTable(t *testing.T) {
	pass, warn, fail := Row{Status: Pass}, Row{Status: Warn}, Row{Status: Fail}
	cases := []struct {
		rows   []Row
		strict bool
		want   int
	}{
		{[]Row{pass}, false, 0},
		{[]Row{pass, warn}, false, 0},
		{[]Row{pass, warn}, true, 1},
		{[]Row{warn, fail}, false, 1},
		{[]Row{fail}, true, 1},
	}
	for _, c := range cases {
		if got := ExitCode(c.rows, c.strict); got != c.want {
			t.Errorf("ExitCode(%v, strict=%v) = %d, want %d", c.rows, c.strict, got, c.want)
		}
	}
}

func TestRenderTextShowsTheFixOnlyForRowsThatNeedOne(t *testing.T) {
	rows := []Row{
		{ID: "a", Check: "Alpha", Status: Pass, Detail: "fine"},
		{ID: "b", Check: "Beta", Status: Warn, Detail: "meh", Fix: "do b"},
		{ID: "c", Check: "Gamma", Status: Fail, Detail: "bad", Fix: "do c"},
	}
	var b bytes.Buffer
	RenderText(&b, rows)
	out := b.String()
	wants := []string{"PASS  Alpha", "WARN  Beta", "FAIL  Gamma", "fix: do b", "fix: do c",
		"3 checks: 1 PASS, 1 WARN, 1 FAIL"}
	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "fix: fine") || strings.Count(out, "fix:") != 2 {
		t.Errorf("a PASS row must not print a fix:\n%s", out)
	}
}

func TestRenderJSONHasRowsAndSummary(t *testing.T) {
	rows := []Row{
		{ID: "a", Check: "Alpha", Status: Pass, Detail: "fine"},
		{ID: "b", Check: "B", Status: Fail, Detail: "x", Fix: "y"},
	}
	var b bytes.Buffer
	if err := RenderJSON(&b, rows, false); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Rows    []Row          `json:"rows"`
		Summary map[string]int `json:"summary"`
		Exit    int            `json:"exit"`
	}
	if err := json.Unmarshal(b.Bytes(), &got); err != nil {
		t.Fatalf("%v: %s", err, b.String())
	}
	if len(got.Rows) != 2 || got.Rows[1].Fix != "y" || got.Summary["pass"] != 1 || got.Summary["fail"] != 1 ||
		got.Exit != 1 {
		t.Errorf("got %+v", got)
	}
}
