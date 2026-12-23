package n4kit

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

// moduleCall runs contextJSON with a fixture type index and returns the exit code, the decoded object and stderr.
func moduleCall(t *testing.T, kit, indexDir string, args ...string) (int, map[string]any, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := contextJSON(args, cli.Stdio{Out: &out, Err: &errb, Getenv: func(n string) string {
		return map[string]string{RootEnv: kit, "NIAGARA_TYPEINDEX_DIR": indexDir}[n]
	}}, nil)
	var p map[string]any
	if err := json.Unmarshal(out.Bytes(), &p); err != nil {
		t.Fatalf("%q: %v: %s", args, err, out.String())
	}
	return code, p, errb.String()
}

func TestContextJSONModuleAddsOnlyTheTypesSection(t *testing.T) {
	repo, kit := ctxRepo(t, fixFiles)
	indexDir, module := t.TempDir(), filepath.Join(t.TempDir(), "Own")
	x := &typeindex.Index{Version: "9.9.9.1", Types: map[string]string{"alpha:Point": "x.alpha.BPoint"},
		Classes: map[string]typeindex.Class{"x.alpha.BPoint": {Slots: map[string]typeindex.Slot{
			"out": {Kind: typeindex.Property, Type: "x.status.BStatusNumeric", Default: "0"}}}}}
	if _, err := typeindex.Save(indexDir, x); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(module, "BUILD-STATE.md"),
		"<!-- build-state.v1 -->\nmodule: Own\nniagara_target: 9.9\n<!-- /build-state.v1 -->\n")
	put(t, filepath.Join(module, "Own-rt/src/a/BOwn.java"), "package a;\nimport x.alpha.BPoint;\nclass BOwn {}\n")
	before := snapshot(t, repo) + snapshot(t, module)

	for _, req := range []string{"dashboard", "unsupported request"} {
		code, without, stderr := moduleCall(t, kit, indexDir, req)
		codeWith, with, stderrWith := moduleCall(t, kit, indexDir, "--module", module, req)
		if _, has := without["types"]; has {
			t.Errorf("%q without --module has types", req)
		}
		types, _ := with["types"].([]any)
		if len(types) != 3 || !slices.Contains(types, any("  out: property x.status.BStatusNumeric = 0")) {
			t.Errorf("%q: types %q", req, types)
		}
		delete(with, "types")
		if code != codeWith || stderr != stderrWith || !reflect.DeepEqual(without, with) {
			t.Errorf("%q: --module changed the rest: exit %d/%d\n%v\n%v", req, code, codeWith, without, with)
		}
	}
	if after := snapshot(t, repo) + snapshot(t, module); after != before {
		t.Error("--module wrote something")
	}
}

func TestContextJSONModuleRejectsBadValues(t *testing.T) {
	_, kit := ctxRepo(t, fixFiles)
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	put(t, file, "x")
	for _, args := range [][]string{
		{"--module"}, {"--module", dir}, {"--module", "", "dashboard"}, {"--module", file, "dashboard"},
		{"--module", filepath.Join(dir, "absent"), "dashboard"}, {"dashboard", "--module", dir},
	} {
		code, p, stderr := moduleCall(t, kit, "", args...)
		if _, has := p["types"]; code != 2 || p["status"] != "usage" || has ||
			!strings.Contains(stderr, "[--module <dir>]") {
			t.Errorf("%q: exit %d status %v stderr %q", args, code, p["status"], stderr)
		}
	}
}
