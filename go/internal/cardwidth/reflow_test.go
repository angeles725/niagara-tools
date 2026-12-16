package cardwidth_test

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/angeles725/niagara-tools/go/internal/cardwidth"
	"github.com/angeles725/niagara-tools/go/internal/cli"
)

func check(t *testing.T, args []string, in io.Reader, code int, stdout, stderr string) {
	t.Helper()
	var out, err strings.Builder
	got := cardwidth.ReflowMain(args, cli.Stdio{Out: &out, Err: &err}, in)
	if got != code || out.String() != stdout || err.String() != stderr {
		t.Fatalf("got (%d, %q, %q), want (%d, %q, %q)", got, out.String(), err.String(), code, stdout, stderr)
	}
}

func TestReflowUsage(t *testing.T) {
	const usage = "usage: card-reflow < card.md > wrapped.md\nWrap guide prose at 120 characters; review the result before replacing the card.\n"
	for _, flag := range []string{"-h", "--help"} {
		check(t, []string{flag}, nil, 0, usage, "")
	}
	check(t, []string{"card.md"}, nil, 2, "", usage)
	check(t, nil, iotest.ErrReader(errors.New("broken")), 3, "", "card-reflow: broken\n")
}

func TestReflow(t *testing.T) {
	full := strings.Repeat("Ω", cardwidth.Limit)
	long, wrapped := full+" more words", full+"\nmore words"
	first := strings.Repeat("x", 110)
	for _, tc := range []struct{ name, in, want string }{
		{"empty", "", ""},
		{"characters, no final newline", long, wrapped},
		{"hard breaks", long + "  \r\n" + long + "\\\r\n", full + "\r\nmore words  \r\n" + full + "\r\nmore words\\\r\n"},
		{"list", "  2) " + first + " next then last", "  2) " + first + " next\n     then last"},
		{"bullet", "- " + first + " next then last", "- " + first + " next\n  then last"},
		{"continuation", "  " + first + " next then last", "  " + first + " next\n  then last"},
		{"multiple breaks", long + " " + long, wrapped + "\n" + wrapped},
		{"no new heading", first + " end # heading then more", first + " end #\nheading then more"},
		{"no new list", first + " end 1. another item", first + " end 1.\nanother item"},
		{"code then prose", "    ```\n    text\n    ```\n\n" + long, "    ```\n    text\n    ```\n\n" + wrapped},
		{"fence", "````md\n```\n" + long + "\n~~~~\n````\n" + long, "````md\n```\n" + long + "\n~~~~\n````\n" + wrapped},
		{"comment", "<!--\n\n" + long + "\n-->\n" + long, "<!--\n\n" + long + "\n-->\n" + wrapped},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check(t, nil, strings.NewReader(tc.in), 0, tc.want, "")
			check(t, nil, strings.NewReader(tc.want), 0, tc.want, "")
		})
	}
	for _, atom := range []string{"`code with spaces`", "``code ` literal``", "[ev: corpus B1]", "[deferred: more work]",
		`[named link](a(b) "a title")`, "[some reference][other label]", "`" + long + "`"} {
		want := first + "\n" + atom + "\n" + full
		check(t, nil, strings.NewReader(first+" "+atom+" "+full), 0, want, "")
		check(t, nil, strings.NewReader(want), 0, want, "")
	}
}

func TestReflowLeavesProtectedTextAlone(t *testing.T) {
	long := strings.Repeat("word ", 33) + "end"
	for _, in := range []string{
		"# " + long, long + "\n===", long + "\n---", "    " + long, "\t" + long, "> " + long,
		"--- " + strings.Repeat("a", 119) + " end", "- - " + long, "`text | value\n" + long + "\nend`",
		"```\n\t```\n" + long + "\n```", "<!-- begin\n" + long + "\n-->",
		"| " + long + " |", "name | " + long, "- ~~~go\n  " + long + "\n  ~~~", "~~~\n" + long,
		"<pre>\n\n" + long + "\n</pre>", "<div>\n" + long + "\n</div>", "before <!--\n" + long + "\n-->",
		"[ref]: /path \"" + long + "\"", "`" + long, "[ev: " + long, "text `code\n" + long + "\nend`",
		"[label](path\n" + long + ")", strings.Repeat("x", 119) + " b", strings.Repeat("x", 120) + "  ",
	} {
		check(t, nil, strings.NewReader(in), 0, in, "")
	}
}
