package retrorows

import (
	"strings"
	"testing"
)

// The issue number lands at the end of the delta cell, whatever pipes the cell holds.
func TestAppendIssueGoesAtTheEndOfACellWithPipes(t *testing.T) {
	wants := map[int]string{
		4: "| Δ1 | Open alarms by `alarm:|bql:select * from openAlarms` (or `getOpenAlarms()`) #1389 | `types/d.md` § `Real alarms` | `[ev: x]` |",
		5: "| Δ2 | The operators `\\|\\|=` and a \\| b are kept #7 | toolbelt/x.sh | t |",
		6: "| Δ3 | A lone ` tick and a #8 | pipe | nowhere | t |",
		7: "| Δ4 | Two ticks ``a`|`b`` then plain #9 | `x` | t |",
	}
	ns := map[int]int{4: 1389, 5: 7, 6: 8, 7: 9}
	lines := strings.Split(pipeRetro, "\n")
	for line, want := range wants {
		out, err := AppendIssue(pipeRetro, line, ns[line])
		if err != nil {
			t.Fatalf("line %d: %v", line, err)
		}
		got := strings.Split(out, "\n")
		if got[line-1] != want {
			t.Errorf("line %d:\n got %q\nwant %q", line, got[line-1], want)
		}
		for i := range lines {
			if i != line-1 && got[i] != lines[i] {
				t.Errorf("line %d changed while writing line %d: %q", i+1, line, got[i])
			}
		}
		rows := Parse(out)
		for _, r := range rows {
			if r.Line == line && (r.Issue != ns[line] || r.Text != Parse(pipeRetro)[line-4].Text) {
				t.Errorf("line %d reads back as %+v", line, r)
			}
		}
	}
}

// A row with no closing pipe still takes the number at the end of its delta cell; a CRLF ending and an indented row stay.
func TestAppendIssueKeepsCRLFIndentAndOpenEnds(t *testing.T) {
	data := "## Deltas\r\n| Δ | Delta | Target |\r\n|---|---|---|\r\n  | Δ1 | uses `a|b` here | x |\r\n| Δ2 | last cell is the delta\r\n"
	out, err := AppendIssue(data, 4, 5)
	if err != nil {
		t.Fatal(err)
	}
	if want := "  | Δ1 | uses `a|b` here #5 | x |\r\n"; !strings.Contains(out, want) {
		t.Errorf("got %q", out)
	}
	out, err = AppendIssue(out, 5, 6)
	if err != nil {
		t.Fatal(err)
	}
	if want := "| Δ2 | last cell is the delta #6\r\n"; !strings.Contains(out, want) {
		t.Errorf("open end: got %q", out)
	}
	if rows := Parse(out); len(rows) != 2 || rows[0].Issue != 5 || rows[0].Text != "uses `a|b` here" {
		t.Errorf("rows %+v", rows)
	}
}

// A backtick that opens in one cell and closes in a later one would swallow the separator between them; the header's
// width picks the escape-only reading, and AppendIssue writes into the same delta cell Parse read.
func TestStrayBackticksAcrossCellsFallBackToTheHeaderWidth(t *testing.T) {
	data := "## Proposed kit deltas\n| Δ | Delta | Target file / § | Token |\n|---|---|---|---|\n| Δ5 | Start `x | tgt` | ev |\n"
	rows := Parse(data)
	if len(rows) != 1 || rows[0].Text != "Start `x" || rows[0].Target != "tgt`" || rows[0].Evidence != "ev" {
		t.Fatalf("rows %+v", rows)
	}
	out, err := AppendIssue(data, 4, 11)
	if err != nil {
		t.Fatal(err)
	}
	if want := "| Δ5 | Start `x #11 | tgt` | ev |\n"; !strings.Contains(out, want) {
		t.Errorf("got %q", out)
	}
	if rows := Parse(out); len(rows) != 1 || rows[0].Issue != 11 || rows[0].Text != "Start `x" {
		t.Errorf("read back %+v", rows)
	}
}
