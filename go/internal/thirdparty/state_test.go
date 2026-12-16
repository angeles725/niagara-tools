package thirdparty

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const moduleState = "<!-- build-state.v1 -->\nmodule: Demo\nretro_required: true\nretro_pending: false\n" +
	"vendored_roots: lib/a, lib/b, own/sub, lib/c, lib/a, own-addon # local packages\n<!-- /build-state.v1 -->\n"

func TestModuleStateAddsRoots(t *testing.T) {
	base := tree(t, "Demo/BUILD-STATE.md="+moduleState,
		"Demo/Demo-ux/src/rc/lib/a/app.js", "Demo/Demo-ux/src/rc/lib/b/app.js",
		"Demo/Demo-ux/src/rc/lib/c/LICENSE", "Demo/Demo-ux/src/rc/own/LICENSE",
		"Demo/Demo-ux/src/rc/own/sub/app.js", "Demo/Demo-ux/src/rc/extra/file.js",
		"Demo/Demo-ux/src/rc/own-addon/addon.js",
		"Demo/Demo-ux/src/rc/vendor/THIRD-PARTY.md=vendored-root: extra\n")
	t.Chdir(base)
	want := []string{"extra", "lib/a", "lib/b", "lib/c", "own", "own-addon"}
	for _, rc := range []string{"Demo/Demo-ux/src/rc", filepath.Join(base, "Demo/Demo-ux/src/rc")} {
		if got := Roots(rc); !slices.Equal(got, want) {
			t.Errorf("Roots(%q) = %q, want %q", rc, got, want)
		}
	}
}

func TestStateUsesPhysicalModuleFromLinkedWorkingDirectory(t *testing.T) {
	aliasState := strings.NewReplacer("Demo", "Alias", "lib/a", "own").Replace(moduleState)
	base := tree(t, "Demo/BUILD-STATE.md="+moduleState, "Alias/BUILD-STATE.md="+aliasState,
		"Demo/Demo-ux/src/rc/lib/a/app.js", "Demo/Demo-ux/src/rc/own/app.js")
	physical := filepath.Join(base, "Demo/Demo-ux")
	alias := filepath.Join(base, "Alias/Alias-ux")
	must(t, os.Symlink(physical, alias))
	t.Chdir(alias)
	t.Setenv("PWD", alias)
	for _, rc := range []string{"src/rc", alias + "/src/rc", physical + "/src/rc"} {
		if got := Roots(rc); !slices.Equal(got, []string{"lib/a"}) {
			t.Errorf("Roots(%q) = %q, want physical module's lib/a", rc, got)
		}
	}
}

func TestStateNeverSelectsUnsafeRoots(t *testing.T) {
	const paths = "lib/good, lib/link/js, lib/alias, lib/missing, vendor/x, ext/x, .hidden, lib/g[1], ../other, /abs, ., lib/../own"
	base := tree(t, "Demo/Demo-ux/src/rc/lib/good/a.js", "Demo/Demo-ux/src/rc/vendor/x/a.js",
		"Demo/Demo-ux/src/rc/ext/x/a.js", "Demo/Demo-ux/src/rc/.hidden/a.js", "Demo/Demo-ux/src/rc/own/a.js",
		"Demo/Demo-ux/src/rc/lib/g[1]/a.js", "other/js/a.js")
	rc := filepath.Join(base, "Demo/Demo-ux/src/rc")
	for _, name := range []string{"link", "alias"} {
		must(t, os.Symlink(filepath.Join(base, "other"), filepath.Join(rc, "lib", name)))
	}
	file := filepath.Join(base, "Demo/BUILD-STATE.md")
	text := "<!-- build-state.v1 -->\nmodule: Demo\nretro_required: true\nretro_pending: false\nvendored_roots: " + paths + "\n<!-- /build-state.v1 -->\n"
	must(t, os.WriteFile(file, []byte(text), 0o600))
	if got := Roots(rc); !slices.Equal(got, []string{"lib/good"}) {
		t.Fatalf("unsafe or missing roots: %q", got)
	}
	must(t, os.Rename(file, file+".saved"))
	must(t, os.Symlink(file+".saved", file))
	if got := Roots(rc); len(got) != 0 {
		t.Fatalf("symlinked state selected %q", got)
	}
}
