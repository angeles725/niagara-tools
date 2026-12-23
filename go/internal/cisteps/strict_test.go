package cisteps

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

func ciSteps(t *testing.T, yml string) (int, string, string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "w.yml")
	if err := os.WriteFile(p, []byte(yml), 0o644); err != nil {
		t.Fatal(err)
	}
	var o, e bytes.Buffer
	code := Main([]string{p}, cli.Stdio{Out: &o, Err: &e})
	return code, o.String(), string(bytes.ReplaceAll(e.Bytes(), []byte(p), []byte("w.yml")))
}

// A line inside steps: that the reader does not consume is an error naming it: no step is dropped, joined or cut.
func TestUnreadLineInSteps(t *testing.T) {
	t.Parallel()
	const a = head + "      - name: a\n        run: echo a\n" // lines 7 and 8
	for name, c := range map[string]struct{ yml, at string }{
		"flow mapping":             {a + "      - { name: b, run: exit 1 }\n", `9: not understood inside steps: "- { name: b, run: exit 1 }"`},
		"quoted key":               {a + "      - name: b\n        \"run\": exit 1\n", `10: not understood inside steps: "\"run\": exit 1"`},
		"lone dash":                {a + "      -\n        run: exit 1\n", `9: not understood inside steps: "-"`},
		"plain run over 2 lines":   {a + "          exit 1\n", `9: not understood inside steps: "exit 1"`},
		"continuation like a key":  {a + "          b: c\n", `9: not understood inside steps: "b: c"`},
		"continuation like a dash": {a + "          - d: e\n", `9: not understood inside steps: "- d: e"`},
		"value on the next line":   {head + "      - name: b\n        run:\n          exit 1\n", `9: not understood inside steps: "exit 1"`},
		"name over 2 lines":        {head + "      - name: b\n          c\n        run: x\n", `8: not understood inside steps: "c"`},
		"steps on one line":        {"jobs:\n  a:\n    steps: [{run: exit 1}]\n", `3: not understood inside steps: "steps: [{run: exit 1}]"`},
	} {
		code, out, errs := ciSteps(t, c.yml)
		if want := "w.yml:" + c.at + "\n"; code != ExitBad || out != "" || errs != want {
			t.Errorf("%s: exit %d out %q err %q, want %d and %q", name, code, out, errs, ExitBad, want)
		}
	}
}

// Comments, blank lines, the block under with: and a key that ends the list are still read.
func TestReadLinesInSteps(t *testing.T) {
	t.Parallel()
	yml := head + "      - uses: a/b@v1\n        with:\n          path: |\n            ~/x\n\n# low comment\n" +
		"          key: k\n# between\n\n      - run: echo a\n  \"other\":\n    steps: # none\n      - run: b\n"
	code, out, errs := ciSteps(t, yml)
	want := "uses\x00a/b@v1\x00a/b@v1\x00run\x00echo a\x00echo a\x00run\x00b\x00b\x00"
	if code != 0 || errs != "" || out != want {
		t.Errorf("exit %d out %q err %q, want %q", code, out, errs, want)
	}
}
