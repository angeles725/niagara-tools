package docnoteaudit_test

import (
	"bytes"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/docnoteaudit"
	"github.com/angeles725/niagara-tools/go/internal/testutil"
)

func check(t *testing.T, args []string, code int, stdout, stderr string) {
	t.Helper()
	var out, err bytes.Buffer
	got := docnoteaudit.Main(args, cli.Stdio{Out: &out, Err: &err})
	if got != code || out.String() != stdout || err.String() != stderr {
		t.Fatalf("got %d %q %q; want %d %q %q", got, out.String(), err.String(), code, stdout, stderr)
	}
}

func TestReviewQueue(t *testing.T) {
	t.Chdir(t.TempDir())
	testutil.WriteTree(t, ".", map[string]string{
		"guides/types/actions.md": "[CERT-doc] `a.txt:1` describes `OtherType`. Not documented by\n" +
			"Tridium (`lint-example`): `doX()` vs `doX(Context)`\n" +
			"and `@ActionType` in `Flags.java`.\n\n" +
			"- Not documented by Tridium: only `lint-foo` and `help/b.txt:1`.\n" +
			"- **Not documented by Tridium:** `Flags.NO_AUDIT`.\n" +
			"- `doX()` order (not documented by Tridium).\n",
		"guides/skip.txt":      "Not documented by Tridium: `OtherType`",
		"help/a.txt":           "OtherType ActionTypes actionType doXyz\ndoX doX\n@ActionType",
		"help/sub/b.txt":       "doX\nNO_AUDIT2 doX\ndoX\n",
		"help/sub/source.java": "NO_AUDIT",
	})
	check(t, []string{"guides", "help"}, 0,
		"REVIEW types/actions.md:1 doX a.txt:2 sub/b.txt:1 sub/b.txt:2\n"+
			"REVIEW types/actions.md:1 ActionType a.txt:3\n"+
			"UNSEARCHABLE types/actions.md:5\n"+
			"NO_HIT types/actions.md:6 NO_AUDIT\n"+
			"REVIEW types/actions.md:7 doX a.txt:2 sub/b.txt:1 sub/b.txt:2\n", "")
}

func TestInputStates(t *testing.T) {
	t.Chdir(t.TempDir())
	testutil.WriteTree(t, ".", map[string]string{
		"guides/n.md": "Not documented by Tridium: `Callback`",
		"other/n.md":  "nothing to check",
		"help/a.txt":  "Callback",
		"help/b.txt":  "\x00",
		"blank/a.txt": "\n",
	})
	const usage = "usage: doc-note-audit <guide-dir> <help-dir>\n"
	for _, tt := range []struct {
		name string
		args []string
		code int
		out  string
		err  string
	}{
		{"help", []string{"--help"}, 0, usage, ""},
		{"missing argument", []string{"guides"}, 2, "", usage},
		{"wrong guide tree", []string{"help", "blank"}, 3, "", "doc-note-audit: help: no nonempty .md files\n"},
		{"no notes", []string{"other", "guides"}, 3, "", "doc-note-audit: other: no guide notes found\n"},
		{"empty help", []string{"guides", "blank"}, 3, "", "doc-note-audit: blank: no nonempty .txt files\n"},
		{"not a directory", []string{"guides", "help/a.txt"}, 3, "", "doc-note-audit: help/a.txt: expected a directory\n"},
		{"no partial results", []string{"guides", "help"}, 3, "", "doc-note-audit: help/b.txt: expected UTF-8 text without NUL\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			check(t, tt.args, tt.code, tt.out, tt.err)
		})
	}
}
