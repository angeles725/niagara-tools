package rcscan

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// formRows runs rc-scan on one file and returns "<line>:<id>" for each of its rows.
func formRows(t *testing.T, name, body string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "rc"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "rc", name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	var o, e bytes.Buffer
	Main([]string{root}, cli.Stdio{Out: &o, Err: &e})
	if e.Len() != 0 {
		t.Fatalf("stderr %q", e.String())
	}
	var rows []string
	for _, m := range regexp.MustCompile(regexp.QuoteMeta(name)+`:(\d+)  ([a-z-]+):`).FindAllStringSubmatch(o.String(), -1) {
		rows = append(rows, m[1]+":"+m[2])
	}
	return strings.Join(rows, " ")
}

const (
	formLit  = `const u = {name: "x", message: "y", label: "z"};` + "\n"
	formSink = `el.innerHTML = "<b>" + u.name;`
)

// A name declared by any form hides the page's literal of the same name, so the server value gives its row.
func TestShadowedLiteral(t *testing.T) {
	t.Parallel()
	for _, code := range []string{
		"const u = srv; " + formSink,
		"const { u } = srv; " + formSink,
		"const [u] = srv; " + formSink,
		"const {a: u} = srv; " + formSink,
		"function f({u}) { " + formSink + " }",
		"srv.then(([u]) => { " + formSink + " });",
		"for (const [k, u] of Object.entries(srv)) { " + formSink + " }",
		"var o = { draw(u) { " + formSink + " } };",
		"class P { draw(u) { " + formSink + " } }",
		`try { go(); } catch (u) { el.innerHTML = "<b>" + u.message; }`,
	} {
		if got := formRows(t, "a.js", formLit+code+"\n"); got != "2:innerhtml-server" {
			t.Errorf("%s: rows %q", code, got)
		}
	}
	for _, code := range []string{
		"if (u.name) { " + formSink + " }",
		"while (more(u)) { " + formSink + " }",
		"var o = { draw(k) { " + formSink + " } };",
		"const {label: k} = u; " + formSink,
		"for (const [k] of srv) { k(); }\n" + formSink,
	} {
		if got := formRows(t, "a.js", formLit+code+"\n"); got != "" {
			t.Errorf("clean %s: rows %q", code, got)
		}
	}
}

// A spread or a computed key may replace a field written before it.
func TestOverwrittenLiteral(t *testing.T) {
	t.Parallel()
	for _, obj := range []string{
		`{label: "none", ...srv}`,
		`{label: "none", [k]: srv}`,
		`{label: "none", label}`,
		`{d: {...srv}}`,
	} {
		path := "u.label"
		if strings.HasPrefix(obj, "{d") {
			path = "u.d"
		}
		for _, code := range []string{
			"const u = " + obj + ";\n" + `el.innerHTML = "<b>" + ` + path + ";\n",
			"const u = [1].map(x => (" + obj + "))[0];\n" + `el.innerHTML = "<b>" + ` + path + ";\n",
		} {
			if got := formRows(t, "a.js", code); got != "2:innerhtml-server" {
				t.Errorf("%s: rows %q", code, got)
			}
		}
	}
	for _, obj := range []string{`{...srv, label: "none"}`, `{[k]: srv, label: "none"}`, `{label: "none", srv}`} {
		code := "const u = " + obj + ";\n" + `el.innerHTML = "<b>" + u.label;` + "\n"
		if got := formRows(t, "a.js", code); got != "" {
			t.Errorf("clean %s: rows %q", code, got)
		}
	}
}

// A destructuring or for-of target is a write like a plain assignment.
func TestWriteTargets(t *testing.T) {
	t.Parallel()
	for _, write := range []string{
		"u.label = d.x;",
		"[u.label] = [d.x];",
		"[a, [u.label]] = d.x;",
		"({x: u.label} = d);",
		"({...u.label} = d);",
		"if (d) [u.label] = [d.x];",
		"for (u.label of d) {}",
		"for (u.label in d) {}",
		"for ([u.label] of d) {}",
		"for ({x: u.label} of d) {}",
	} {
		if got := formRows(t, "a.js", formLit+write+"\n"+`el.innerHTML = "<b>" + u.label;`+"\n"); got != "3:innerhtml-server" {
			t.Errorf("%s: rows %q", write, got)
		}
	}
	for _, read := range []string{
		"other[u.label] = 1;",
		"d.x[0][u.label] = 1;",
		"if (u.label in d) {}",
		"const {a = u.label} = d;",
		"for (const k of u.label) {}",
		"[a] = [u.label];",
	} {
		if got := formRows(t, "a.js", formLit+read+"\n"+`el.innerHTML = "<b>" + u.label;`+"\n"); got != "" {
			t.Errorf("clean %s: rows %q", read, got)
		}
	}
}

// Every <script> of a line is read, whatever closed before it on that line.
func TestScriptTagsOnOneLine(t *testing.T) {
	t.Parallel()
	const sink = `el.innerHTML = "<b>" + srv.name;`
	big := strings.Repeat("a();\n", 301)
	for _, tc := range []struct{ html, want string }{
		{"<script>\n" + sink + "\n</script>\n", "2:innerhtml-server"},
		{"<script>a();</script><script>\n" + sink + "\n</script>\n", "2:innerhtml-server"},
		{"<script>a();</script><script>" + sink + "</script>\n", "1:innerhtml-server"},
		{`<script src="a.js?v=1"></script><script>` + sink + "</script>\n", "1:innerhtml-server"},
		{`<script src="a.js?v=1"></script><script>` + "\n" + sink + "\n</script>\n", "2:innerhtml-server"},
		{"<script>\na();\n</script><script>\n" + sink + "\n</script>\n", "4:innerhtml-server"},
		{"<style>a{}</style><script>\n" + sink + "\n</script>\n", "2:innerhtml-server"},
		{"<script>a();</script><script>\n" + big + "</script>\n", "1:inline-block-size"},
		{"<script>\n" + big + "</script><script>\n</script>\n", "1:inline-block-size"},
		{"<script src=\"a.js?v=1\"></script>\n<p>" + sink + "</p>\n", ""},
		{"<script>a();</script>\n<p>" + sink + "</p>\n", ""},
	} {
		if got := formRows(t, "index.html", tc.html); got != tc.want {
			head, _, _ := strings.Cut(tc.html, "\na();")
			t.Errorf("%q: rows %q, want %q", head, got, tc.want)
		}
	}
}
