package helppage

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

const palette = `<bajaObjectGraph>
<p m="b=baja" t="b:UnrestrictedFolder">
  <p m="x=demo" t="x:Fan"><p t="x:Setting"/></p>
  <p m="b=baja" t="b:Folder">
    <p t="x:Fan"/><p m="z=foreign" t="z:Fan"/>
    <p t="x:Pump"/>
  </p>
</p></bajaObjectGraph>`

func TestMainCommand(t *testing.T) {
	const usage = "usage: help-page-missing <module> <module.palette> <doc-dir>\n"
	const summary = "INFO  demo: distinct types checked: 2; foreign types not checked: 1\n"
	for _, tt := range []struct {
		name, input string
		pages       []string
		code        int
		out, err    string
	}{
		{"external doc directory", palette, []string{"demo-Fan.html", "demo-Pump.html"}, 0, summary, ""},
		{"missing", palette, []string{"demo-Fan.html", "foreign-Pump.html", "demo-pump.html"}, 1, "WARN  help-page-missing  module.palette:6  demo-Pump.html absent from supplied directory\n" + summary, ""},
		{"alias conflict", strings.Replace(palette, "z=foreign", "x=other", 1), nil, 3, "", "help-page-missing: invalid palette mapping at line 5\n"},
		{"undeclared", strings.Replace(palette, "x:Pump", "y:Pump", 1), nil, 3, "", "help-page-missing: unresolved palette type at line 6\n"},
		{"malformed", palette + "<", nil, 3, "", "help-page-missing: invalid palette XML\n"},
		{"no local types", strings.Replace(palette, "x=demo", "x=other", 1), nil, 3, "", "help-page-missing: no palette entries for demo\n"},
		{"usage", "", nil, 2, "", usage},
		{"help", "", nil, 0, usage, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			doc := filepath.Join(dir, "other module")
			if err := os.Mkdir(doc, 0755); err != nil {
				t.Fatal(err)
			}
			pal := filepath.Join(dir, "module.palette")
			write(t, pal, tt.input)
			for _, name := range tt.pages {
				write(t, filepath.Join(doc, name), "page")
			}
			args := []string{"demo", pal, doc}
			if tt.name == "usage" {
				args = nil
			}
			if tt.name == "help" {
				args = []string{"--help"}
			}
			var out, stderr bytes.Buffer
			code := Main(args, cli.Stdio{Out: &out, Err: &stderr})
			if code != tt.code || out.String() != tt.out || stderr.String() != tt.err {
				t.Fatalf("exit %d stdout %q stderr %q", code, out.String(), stderr.String())
			}
			unchanged(t, pal, tt.input)
			for _, name := range tt.pages {
				unchanged(t, filepath.Join(doc, name), "page")
			}
			entries, err := os.ReadDir(doc)
			if err != nil || len(entries) != len(tt.pages) {
				t.Fatal("unexpected output in doc directory", err)
			}
		})
	}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0444); err != nil {
		t.Fatal(err)
	}
}
func unchanged(t *testing.T, path, text string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != text {
		t.Fatal("input changed", path, err)
	}
}

func TestIncompleteCheck(t *testing.T) {
	const limit = 4 << 20
	for _, tc := range []struct {
		name     string
		extra    int
		code     int
		out, err string
	}{
		{"limit", 0, 1, "WARN  help-page-missing  module.palette:3  demo-Fan.html absent from supplied directory\nWARN  help-page-missing  module.palette:6  demo-Pump.html absent from supplied directory\nINFO  demo: distinct types checked: 2; foreign types not checked: 1\n", ""},
		{"too large", 1, 3, "", "help-page-missing: expected a regular palette of at most 4 MiB\n"},
		{"nonregular page", 0, 3, "", "help-page-missing: expected a regular file: demo-Pump.html\n"},
		{"missing directory", 0, 3, "", "help-page-missing: cannot read doc directory\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := t.TempDir()
			pal := filepath.Join(t.TempDir(), "module.palette")
			input := palette
			switch tc.name {
			case "nonregular page":
				if err := os.Mkdir(filepath.Join(doc, "demo-Pump.html"), 0755); err != nil {
					t.Fatal(err)
				}
			case "missing directory":
				doc = filepath.Join(doc, "absent")
			default:
				input += strings.Repeat(" ", limit-len(palette)+tc.extra)
			}
			write(t, pal, input)
			var out, stderr bytes.Buffer
			code := Main([]string{"demo", pal, doc}, cli.Stdio{Out: &out, Err: &stderr})
			if code != tc.code || out.String() != tc.out || stderr.String() != tc.err {
				t.Fatalf("exit %d stdout %q stderr %q", code, out.String(), stderr.String())
			}
			unchanged(t, pal, input)
		})
	}
}
