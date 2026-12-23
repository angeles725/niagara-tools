package modulecontext

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

const factVersion = "9.9.9.1"

// factIndex is an invented index: no Tridium data.
func factIndex() *typeindex.Index {
	prop := func(typ, def, flags string) typeindex.Slot {
		return typeindex.Slot{Kind: typeindex.Property, Type: typ, Default: def, Flags: flags}
	}
	return &typeindex.Index{
		Version: factVersion, Flags: true,
		Modules: map[string]typeindex.Module{"alpha": {}, "baja": {}},
		Types: map[string]string{"alpha:Point": "x.alpha.BPoint", "alpha:Poll": "x.alpha.BPoll",
			"alpha:Bare": "x.alpha.BBare", "baja:Component": "x.sys.BComponent"},
		Classes: map[string]typeindex.Class{
			"x.sys.BComponent": {},
			"x.alpha.BPoll":    {Super: "x.sys.BComponent"},
			"x.alpha.BPoint": {Super: "x.sys.BComponent", Slots: map[string]typeindex.Slot{
				"out":   prop("x.status.BStatusNumeric", "new BStatusNumeric(0)", "ts"),
				"reset": {Kind: typeindex.Action, Flags: "o"},
				"set":   {Kind: typeindex.Action, Type: "x.sys.BDouble", Default: "BDouble.DEFAULT", Flags: "-"},
				"fired": {Kind: typeindex.Topic, Type: "x.sys.BEvent"},
			}},
		},
	}
}

func saveIndex(t *testing.T, x *typeindex.Index) string {
	t.Helper()
	dir := t.TempDir()
	if _, err := typeindex.Save(dir, x); err != nil {
		t.Fatal(err)
	}
	return dir
}

func moduleDir(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, body := range files {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// facts records version as the module's niagara_target ("" leaves it unrecorded) and returns the types section.
func facts(t *testing.T, module, version, indexDir string) []string {
	t.Helper()
	if version != "" {
		state := "<!-- build-state.v1 -->\nmodule: " + filepath.Base(module) + "\nniagara_target: " + version +
			"\n<!-- /build-state.v1 -->\n"
		if err := os.WriteFile(filepath.Join(module, "BUILD-STATE.md"), []byte(state), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return Select(Request{Text: "x", Budget: DefaultBudget, Module: module, IndexDir: indexDir}, nil, nil).Types
}

var usedModule = map[string]string{
	"Own-rt/module-include.xml": `<types><type class="com.acme.BOwn" name="Own"><agent><on type="alpha:Bare"/></agent>` +
		`</type></types>`,
	"Own-rt/src/com/acme/BOwn.java": `package com.acme;
import x.alpha.BPoint;
import x.alpha.BPoll;
import x.sys.BComponent;
import com.acme.BHelper;
@NiagaraProperty(name = "poll", type = "BPoll", defaultValue = "new BPoll()")
public class BOwn extends BComponent {
  BPoint a; BPoint b;
  String s = "alpha:Poll", own = "Own:Own", word = "Mode:Auto";
}
`,
	"Own-rt/src/com/acme/BHelper.java": "package com.acme;\nimport x.alpha.*;\npublic class BHelper { BPoll p; }\n",
	"Own-rt/srcTest/com/acme/T.java":   "package com.acme;\nimport x.gone.BTestOnly;\n",
}

func TestTypeFactsListEachUsedTypeWithItsSlotsMostUsedFirst(t *testing.T) {
	got := facts(t, moduleDir(t, usedModule), "9.9", saveIndex(t, factIndex()))
	want := []string{
		"Type facts for Niagara 9.9 (niagara_target in BUILD-STATE.md), type index 9.9.9.1, most used first. " +
			"Each slot: kind, type, default and [flags] as the index holds them; no brackets: the source states no flag.",
		"alpha:Poll (4 uses): no slots",
		"alpha:Point (3 uses)",
		"  fired: topic x.sys.BEvent [flags unknown]",
		"  out: property x.status.BStatusNumeric = new BStatusNumeric(0) [TRANSIENT|SUMMARY]",
		"  reset: action [OPERATOR]",
		"  set: action x.sys.BDouble = BDouble.DEFAULT",
		"baja:Component (2 uses): no slots",
		"alpha:Bare (1 use): slots not indexed",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestTypeFactsMarkATypeThatIsNotInTheIndex(t *testing.T) {
	root := moduleDir(t, map[string]string{"A-rt/src/a/BA.java": `package a;
import x.vendor.BThing;
@NiagaraProperty(name = "g", type = "BGhost")
class BA { Object o = Sys.getType("ghost:Type"); String s = "alpha:Nope"; String q = "select * from alpha:Lost"; }
`})
	got := facts(t, root, factVersion, saveIndex(t, factIndex()))
	for _, name := range []string{"BGhost", "alpha:Lost", "alpha:Nope", "ghost:Type", "x.vendor.BThing"} {
		if !slices.Contains(got, name+": not found in the index") {
			t.Errorf("no not-found row for %s in:\n%s", name, strings.Join(got, "\n"))
		}
	}
}

func TestTypeFactsWithoutAnIndexIsOneLineNamingTheBuildCommand(t *testing.T) {
	const build = "build-n4-module-kit/toolbelt/type-index.sh build --niagara-home <niagara-home> " +
		"(add --source <docSource-dir> for defaults)"
	other := saveIndex(t, factIndex())
	for name, c := range map[string]struct{ dir, version, want string }{
		"no index": {t.TempDir(), "4.15", "type facts: not verified: no type index for Niagara 4.15 " +
			"(from niagara_target in BUILD-STATE.md); build it: " + build},
		"another version": {other, "4.15", "type facts: not verified: no type index for Niagara 4.15 " +
			"(from niagara_target in BUILD-STATE.md) (indexed: " + factVersion + "); build it: " + build},
	} {
		if got := facts(t, moduleDir(t, usedModule), c.version, c.dir); !slices.Equal(got, []string{c.want}) {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
	bad := t.TempDir()
	if err := os.WriteFile(filepath.Join(bad, "4.15.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := facts(t, moduleDir(t, usedModule), "4.15", bad); len(got) != 1 ||
		!strings.Contains(got[0], "cannot be read") || !strings.HasSuffix(got[0], "build it: "+build) {
		t.Errorf("unreadable: %q", got)
	}
}

func TestTypeFactsRefuseAMalformedTargetAndAnEmptyModule(t *testing.T) {
	dir := saveIndex(t, factIndex())
	if got := facts(t, moduleDir(t, usedModule), "latest", dir); len(got) != 1 ||
		!strings.HasPrefix(got[0], "type facts: not verified: BUILD-STATE.md: ") {
		t.Errorf("malformed: %q", got)
	}
	want := []string{"type facts: not verified: no Java, script or module-include.xml under the module root"}
	if got := facts(t, moduleDir(t, map[string]string{"README.md": "x"}), factVersion, dir); !slices.Equal(got, want) {
		t.Errorf("empty module: %q", got)
	}
}
