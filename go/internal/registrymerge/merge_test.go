package registrymerge

import (
	"strings"
	"testing"
)

func TestMergeByToolName(t *testing.T) {
	for _, c := range []struct {
		name                string
		base, ours, theirs  string
		want, wantErrSubstr string
	}{
		{name: "both append: ours first, theirs after", base: reg("a", "b"), ours: reg("a", "b", "c"),
			theirs: reg("a", "b", "d"), want: reg("a", "b", "c", "d")},
		{name: "only theirs appends", base: reg("a"), ours: reg("a"), theirs: reg("a", "d"), want: reg("a", "d")},
		{name: "only ours appends", base: reg("a"), ours: reg("a", "c"), theirs: reg("a"), want: reg("a", "c")},
		{name: "both append, several each", base: reg("a"), ours: reg("a", "c1", "c2"),
			theirs: reg("a", "d1", "d2"), want: reg("a", "c1", "c2", "d1", "d2")},
		{name: "theirs inserts in the middle after its predecessor", base: reg("a", "b"), ours: reg("a", "b"),
			theirs: reg("a", "x", "b"), want: reg("a", "x", "b")},
		{name: "theirs edits a tool ours left alone", base: reg("a:old", "b"), ours: reg("a:old", "b", "c"),
			theirs: reg("a:new", "b"), want: reg("a:new", "b", "c")},
		{name: "ours edits a tool theirs left alone", base: reg("a:old"), ours: reg("a:mine"),
			theirs: reg("a:old", "d"), want: reg("a:mine", "d")},
		{name: "theirs edit wins over ours edit", base: reg("a:old"), ours: reg("a:mine"),
			theirs: reg("a:new"), want: reg("a:new")},
		{name: "identical sides", base: reg("a", "b"), ours: reg("a", "b"), theirs: reg("a", "b"), want: reg("a", "b")},
		{name: "both add the same tool alike", base: reg("a"), ours: reg("a", "c:x"), theirs: reg("a", "c:x"),
			want: reg("a", "c:x")},
		{name: "both add the same name differently", base: reg("a"), ours: reg("a", "c:x"), theirs: reg("a", "c:y"),
			wantErrSubstr: "tool c was added differently"},
		{name: "theirs removes a base tool", base: reg("a", "b"), ours: reg("a", "b"), theirs: reg("a"),
			wantErrSubstr: "tool b was removed by theirs"},
		{name: "ours removed a tool theirs edited", base: reg("a", "b"), ours: reg("a"), theirs: reg("a", "b:new"),
			wantErrSubstr: "tool b was removed by ours and edited by theirs"},
		{name: "ours removes a tool theirs left alone", base: reg("a", "b"), ours: reg("a"), theirs: reg("a", "b", "d"),
			want: reg("a", "d")},
		{name: "theirs changed server", base: reg("a"), ours: reg("a"),
			theirs: registry("2", "u", []string{entry("a", "")}, nil), wantErrSubstr: "server or cli changed"},
		{name: "ours changed cli", base: reg("a"), ours: registry("1", "v", []string{entry("a", "")}, nil),
			theirs: reg("a", "d"), wantErrSubstr: "server or cli changed"},
		{name: "ours is not JSON", base: reg("a"), ours: "{\n \"server\": {\n", theirs: reg("a"),
			wantErrSubstr: "ours is not valid JSON"},
		{name: "theirs is not JSON", base: reg("a"), ours: reg("a"), theirs: "nope", wantErrSubstr: "theirs is not valid JSON"},
		{name: "base is not JSON", base: "", ours: reg("a"), theirs: reg("a"), wantErrSubstr: "base is not valid JSON"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := Merge([]byte(c.base), []byte(c.ours), []byte(c.theirs))
			if c.wantErrSubstr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErrSubstr) {
					t.Fatalf("err = %v, want one containing %q (merged %q)", err, c.wantErrSubstr, got)
				}
				return
			}
			if err != nil || string(got) != c.want {
				t.Fatalf("err = %v\n got %q\nwant %q", err, got, c.want)
			}
		})
	}
}

// TestMergeKeepsWriteToolsApart: the read and the write list merge independently.
func TestMergeKeepsWriteToolsApart(t *testing.T) {
	one := func(n string) []string { return []string{entry(n, "")} }
	base := registry("1", "u", one("r"), one("w"))
	ours := registry("1", "u", one("r"), []string{entry("w", ""), entry("w2", "")})
	theirs := registry("1", "u", []string{entry("r", ""), entry("r2", "")}, one("w"))
	want := registry("1", "u", []string{entry("r", ""), entry("r2", "")}, []string{entry("w", ""), entry("w2", "")})
	got, err := Merge([]byte(base), []byte(ours), []byte(theirs))
	if err != nil || string(got) != want {
		t.Fatalf("err = %v\n got %q\nwant %q", err, got, want)
	}
}
