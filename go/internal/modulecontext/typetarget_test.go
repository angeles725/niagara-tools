package modulecontext

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/scaffoldmodule"
	"github.com/angeles725/niagara-tools/go/internal/typeindex"
	"github.com/angeles725/niagara-tools/go/internal/winpath"
)

// indexes saves one fixture index per version.
func indexes(t *testing.T, versions ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, v := range versions {
		x := factIndex()
		x.Version = v
		if _, err := typeindex.Save(dir, x); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// install is a fabricated Niagara installation of version: only modules/baja.jar.
func install(t *testing.T, root, version string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, "modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(root, "modules", "baja.jar"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	w, err := zw.Create("META-INF/module.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(`<module name="baja" vendorVersion="` + version + `"/>`)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return root
}

// stated is the used module plus files that may state its target.
func stated(t *testing.T, files map[string]string) string {
	t.Helper()
	all := map[string]string{}
	for k, v := range usedModule {
		all[k] = v
	}
	for k, v := range files {
		all[k] = v
	}
	return moduleDir(t, all)
}

func first(t *testing.T, module, indexDir string) string {
	t.Helper()
	return facts(t, module, "", indexDir)[0]
}

func pin(plugin string) string {
	return "  // -PniagaraPluginVersion=7.3.40\n" +
		`  val gradlePluginVersion: String = providers.gradleProperty("niagaraPluginVersion").getOrElse("` +
		plugin + `")` + "\n  val settingsPluginVersion: String = \"7.6.3\"\n"
}

func state(version string) string {
	return "<!-- build-state.v1 -->\nmodule: Own\nniagara_target: " + version + "\n<!-- /build-state.v1 -->\n"
}

func TestTypeFactsTakeTheTargetTheModulesFilesState(t *testing.T) {
	dir := indexes(t, "4.13.9.1", "4.14.9.1", "4.15.9.1")
	old := install(t, t.TempDir(), "4.13.9.1")
	home := "niagara_home = " + old + "\n"
	targets := "# c\n[a]\nniagara_target = 4.14.9.1\n[b]\njdk = /j\n"
	for name, c := range map[string]struct {
		files         map[string]string
		version, from string
	}{
		"state first": {map[string]string{"BUILD-STATE.md": state("4.15"), ".build-targets": targets,
			"gradle.properties": home}, "4.15", "niagara_target in BUILD-STATE.md), type index 4.15.9.1"},
		"build targets": {map[string]string{".build-targets": targets, "gradle.properties": home,
			"settings.gradle.kts": pin("7.6.22")}, "4.14.9.1", "niagara_target in .build-targets)"},
		"target's home": {map[string]string{".build-targets": "[a]\nniagara_home = " + old + "\n",
			"settings.gradle.kts": pin("7.6.22")}, "4.13.9.1", "niagara_home in .build-targets)"},
		"gradle home": {map[string]string{"gradle.properties": "#niagara_home=/nowhere\n" + home,
			"settings.gradle.kts": pin("7.6.22")}, "4.13.9.1", "niagara_home in gradle.properties)"},
		"pinned plugin": {map[string]string{"gradle.properties": "niagaraPluginVersion=7.6.22\n",
			"settings.gradle.kts": pin("7.6.17")}, "4.15",
			"the Gradle plugin 7.6.22 pinned in gradle.properties), type index 4.15.9.1"},
		"default plugin": {map[string]string{"gradle.properties": "niagara_home=/no/such/home\n",
			"settings.gradle.kts": pin("7.6.17")}, "4.14",
			"the Gradle plugin 7.6.17 pinned in settings.gradle.kts), type index 4.14.9.1"},
	} {
		want := "Type facts for Niagara " + c.version + " (" + c.from
		if got := first(t, stated(t, c.files), dir); !strings.HasPrefix(got, want) {
			t.Errorf("%s: got %q, want prefix %q", name, got, want)
		}
	}
}

func TestTypeFactsReadAWindowsNiagaraHome(t *testing.T) { // not parallel: it points the drive mount at a directory
	mount, was := t.TempDir(), winpath.Mount
	winpath.Mount = mount
	defer func() { winpath.Mount = was }()
	install(t, filepath.Join(mount, "c", "Niagara", "N"), "4.15.9.1")
	root := stated(t, map[string]string{"gradle.properties": `niagara_home=C\:\\Niagara\\N` + "\n"})
	want := "Type facts for Niagara 4.15.9.1 (niagara_home in gradle.properties)"
	if got := first(t, root, indexes(t, "4.15.9.1")); !strings.HasPrefix(got, want) {
		t.Errorf("got %q", got)
	}
}

func TestTypeFactsSayWhichOfSeveralIndexesOfARelease(t *testing.T) {
	got := first(t, stated(t, map[string]string{"BUILD-STATE.md": state("4.15")}), indexes(t, "4.15.1.2", "4.15.6.20"))
	want := "Type facts for Niagara 4.15 (niagara_target in BUILD-STATE.md), type index 4.15.6.20, " +
		"the newest of 2 that match 4.15, most used first."
	if !strings.HasPrefix(got, want) {
		t.Errorf("got %q", got)
	}
}

func TestTypeFactsUseTheOnlyInstalledIndexWhenNothingStatesATarget(t *testing.T) {
	want := "Type facts for Niagara 4.15.6.20 (the only installed type index; the module states no target), " +
		"type index 4.15.6.20, most used first."
	root := stated(t, map[string]string{"settings.gradle.kts": pin("9.9.9")})
	if got := first(t, root, indexes(t, "4.15.6.20")); !strings.HasPrefix(got, want) {
		t.Errorf("got %q", got)
	}
}

func TestTypeFactsNeverGuessAcrossReleases(t *testing.T) {
	both := indexes(t, "4.14.9.1", "4.15.9.1")
	const no = "type facts: not verified: "
	const nothing = no + "the module states no target Niagara version (niagara_target in BUILD-STATE.md or " +
		".build-targets, niagara_home or the plugin pin in its gradle files) and "
	for name, c := range map[string]struct {
		files     map[string]string
		dir, want string
	}{
		"two releases installed": {nil, both, nothing + "2 type indexes are installed (4.14.9.1, 4.15.9.1)"},
		"none installed":         {nil, t.TempDir(), nothing + "no type index is installed; build it: " + buildIndex},
		"another release": {map[string]string{"settings.gradle.kts": pin("7.6.17")}, indexes(t, "4.15.9.1"),
			no + "no type index for Niagara 4.14 (from the Gradle plugin 7.6.17 pinned in settings.gradle.kts) " +
				"(indexed: 4.15.9.1); build it: " + buildIndex},
		"targets disagree": {map[string]string{".build-targets": "[a]\nniagara_target=4.14\n[b]\nniagara_target=4.15\n",
			"settings.gradle.kts": pin("7.6.22")}, both,
			no + ".build-targets records 4.14 and 4.15 (niagara_target): record one in BUILD-STATE.md"},
		"targets unreadable": {map[string]string{".build-targets": "niagara_target=4.14\n"}, both,
			no + `.build-targets: line 1: "niagara_target=4.14" is outside a [target] block`},
	} {
		got := facts(t, stated(t, c.files), "", c.dir)
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

// The plugin pin is all a fresh scaffold records, so the table that reads it must follow scaffold-module's.
func TestTypeFactsReadTheTargetOfAFreshScaffold(t *testing.T) {
	kit, err := filepath.Abs("../../../build-n4-module-kit/toolbelt")
	if err != nil {
		t.Fatal(err)
	}
	dir := indexes(t, "4.13.9.1", "4.14.9.1", "4.15.9.1")
	for _, v := range []string{"4.13", "4.14", "4.15"} {
		out := t.TempDir()
		s := cli.Stdio{Out: io.Discard, Err: io.Discard, Getenv: func(n string) string {
			if n == scaffoldmodule.ToolbeltEnv {
				return kit
			}
			return ""
		}}
		if code := scaffoldmodule.Main([]string{"AcmeDrv", out, "--vendor", "Acme", "--type", "driver",
			"--target-version", v}, s); code != 0 {
			t.Fatalf("scaffold %s: exit %d", v, code)
		}
		got := first(t, filepath.Join(out, "AcmeDrv"), dir)
		if !strings.HasPrefix(got, "Type facts for Niagara "+v+" (the Gradle plugin ") {
			t.Errorf("%s: got %q", v, got)
		}
	}
}

// A sibling part whose module-include.xml cannot be read is an error, not a part that declares nothing.
func TestUnreadableIncludeIsNamed(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads every file")
	}
	root := stated(t, map[string]string{"BUILD-STATE.md": "# state\n", "x-wb/module-include.xml": "<types/>"})
	path := filepath.Join(root, "x-wb", "module-include.xml")
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := stateTarget(root); err == nil || !strings.Contains(err.Error(), path) {
		t.Errorf("stateTarget: %v", err)
	}
	if _, err := typeUses(root, factIndex()); err == nil || !strings.Contains(err.Error(), path) {
		t.Errorf("typeUses: %v", err)
	}
}
