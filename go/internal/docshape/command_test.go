package docshape_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/docshape"
)

const (
	usage = "usage: doc-html-shape <doc-dir>\n"
	valid = "<!DOCTYPE html>\r\n<html>\r\n <HEAD lang='en'>\r\n</head>\r\n<BODY>\r\n" +
		"<!-- <body> --><script>let s = '</body>';</script><p title=\"<body>\">ñ</p>\r\n</body>\r\n</html>"
	toc = `<toc><tocitem target="pages/a%20b.html#help"/></toc>`
)

func check(t *testing.T, args []string, code int, out, errOut string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	got := docshape.Main(args, cli.Stdio{Out: &stdout, Err: &stderr})
	if got != code || stdout.String() != out || stderr.String() != errOut {
		t.Fatalf("got (%d, %q, %q); want (%d, %q, %q)", got, stdout.String(), stderr.String(), code, out, errOut)
	}
}

func TestUsage(t *testing.T) {
	check(t, nil, 2, "", usage)
	check(t, []string{"--help"}, 0, usage, "")
}

func TestPages(t *testing.T) {
	for _, tc := range []struct {
		name, index, page string
		code              int
		out, err          string
	}{
		{"valid", toc, valid, 0, "", ""},
		{"utf8", toc, "\xff", 1, "FAIL  pages/a b.html: invalid UTF-8\n", ""},
		{"inline", toc, "<html><head>\n</head><body>\ntext</body>", 1,
			"WARN  pages/a b.html:1: start <head> on a new line\n" +
				"WARN  pages/a b.html:2: start <body> on a new line\n" +
				"WARN  pages/a b.html:3: start </body> on a new line\n", ""},
		{"missing target", `<toc><tocitem><tocitem target="gone.html"/></tocitem></toc>`, valid, 1,
			"FAIL  toc.xml:1: missing target \"gone.html\"\n", ""},
		{"outside", `<toc><tocitem target="%2e%2e/out.html"/></toc>`, valid, 1,
			"FAIL  toc.xml:1: invalid local target \"%2e%2e/out.html\"\n", ""},
		{"external", `<toc><tocitem target="https://example.invalid/doc"/></toc>`, valid, 1,
			"WARN  toc.xml:1: external target not checked\n", ""},
		{"malformed", `<toc>`, "\xff", 3, "", "doc-html-shape: invalid toc.xml\n"},
		{"wrong root", `<html/>`, valid, 3, "", "doc-html-shape: invalid toc.xml\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, "pages"), 0755); err != nil {
				t.Fatal(err)
			}
			files := map[string]string{"toc.xml": tc.index, "pages/a b.html": tc.page}
			for name, data := range files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0444); err != nil {
					t.Fatal(err)
				}
			}
			check(t, []string{dir}, tc.code, tc.out, tc.err)
			for name, data := range files {
				if b, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(b) != data {
					t.Fatalf("changed %s", name)
				}
			}
		})
	}
}
