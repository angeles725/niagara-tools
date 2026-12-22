package thirdparty

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// tree makes a directory holding the given files ("x" content); a name ending in "/" is an empty directory;
// a "name=text" entry writes text.
func tree(t *testing.T, files ...string) string {
	t.Helper()
	root := t.TempDir()
	for _, f := range files {
		content := "x"
		for i := range f {
			if f[i] == '=' {
				f, content = f[:i], f[i+1:]
				break
			}
		}
		p := filepath.Join(root, f)
		if f[len(f)-1] == '/' {
			must(t, os.MkdirAll(p, 0o755))
			continue
		}
		must(t, os.MkdirAll(filepath.Dir(p), 0o755))
		must(t, os.WriteFile(p, []byte(content), 0o644))
	}
	return root
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestLicenceFile(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]bool{"LICENSE": true, "LICENSE.md": true, "license.txt": true, "LICENCE": true,
		"COPYING": true, "NOTICE.txt": true, "LICENSE-MIT": true, "LICENSEE.js": false, "licenses.js": false,
		"notice.js": true, "app.js": false, "": false} {
		if got := LicenceFile(name); got != want {
			t.Errorf("LicenceFile(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestRootsByLicenceFile(t *testing.T) {
	t.Parallel()
	rc := tree(t,
		"LICENSE",                             // the module's own, at the rc root: never a root
		"app/lib/three/LICENSE", "g/LICENSE/", // outermost wins; a directory named LICENSE is no licence file
		"app/lib/three/addons/LICENSE.md",
		"b/lib/x/LICENSE.md", "c/own.js", "vendor/y/LICENSE", "ext/z/LICENSE", ".hid/w/LICENSE",
		"d/e[1]/LICENSE", "f/NOTICE")
	want := []string{"app/lib/three", "b/lib/x", "f"}
	if got := Roots(rc); !reflect.DeepEqual(got, want) {
		t.Errorf("Roots = %q, want %q", got, want)
	}
	if got := Roots(tree(t, "a.js", "js/b.js")); got != nil {
		t.Errorf("a tree with no licence file has no root: %q", got)
	}
}

func TestRootsDeclaredInThirdPartyMd(t *testing.T) {
	t.Parallel()
	md := "# third party\n" +
		"vendored-root: lib/a\n" + // plain
		"- vendored-root: `lib/b`\n" + // list item, code span
		"  * vendored-root: lib/c/  \n" + // trailing slash and spaces
		"vendored-root: lib/missing\n" + // not a directory
		"vendored-root: ../outside\n" + // leaves rc
		"vendored-root: /abs\n" +
		"vendored-root: vendor/inner\n" + // vendor/ is already read
		"vendored-root: ext/inner\n" +
		"vendored-root: .hid\n" +
		"vendored-root: lib/g[1]\n" + // glob character
		"vendored-root: app/lib/three/addons\n" + // inside a licence root: the outer one wins
		"vendored-root: .\n" + // the rc root is the module's own
		"vendored-root:\n" + // empty
		"see vendored-root: lib/d\n" + // not at the start of a line
		"# vendored-root: lib/e\n"
	rc := tree(t, "vendor/THIRD-PARTY.md="+md, "lib/a/x.js", "lib/b/x.js", "lib/c/x.js", "lib/d/x.js", "lib/e/x.js", "lib/g[1]/x.js",
		"vendor/inner/x.js", "ext/inner/x.js", ".hid/x.js", "app/lib/three/LICENSE", "app/lib/three/addons/o.js")
	want := []string{"app/lib/three", "lib/a", "lib/b", "lib/c"}
	if got := Roots(rc); !reflect.DeepEqual(got, want) {
		t.Errorf("Roots = %q, want %q", got, want)
	}
}

func TestRootsDropNestedDeclarationAcrossSibling(t *testing.T) {
	t.Parallel()
	rc := tree(t, "lib/LICENSE", "lib-addon/LICENSE", "lib/js/app.js",
		"vendor/THIRD-PARTY.md=vendored-root: lib/js\n")
	want := []string{"lib", "lib-addon"}
	if got := Roots(rc); !reflect.DeepEqual(got, want) {
		t.Errorf("Roots = %q, want %q", got, want)
	}
}

func TestRootsIgnoreAThirdPartyMdThatIsNoFile(t *testing.T) {
	t.Parallel()
	rc := tree(t, "vendor/THIRD-PARTY.md/", "lib/a/x.js")
	if got := Roots(rc); got != nil {
		t.Errorf("a directory named THIRD-PARTY.md declares nothing: %q", got)
	}
}

func TestBelow(t *testing.T) {
	t.Parallel()
	roots := []string{"app/lib/three", "f"}
	for path, want := range map[string]bool{"app/lib/three": true, "app/lib/three/a.js": true, "f/x/y.js": true,
		"app/lib/threejs/a.js": false, "app/main.js": false, "ff/a.js": false, "": false} {
		if got := Below(roots, path); got != want {
			t.Errorf("Below(%q) = %v, want %v", path, got, want)
		}
	}
}

// A directory that cannot be read may hold a library: the listing reports it, never drops it.
func TestFilesReportUnreadableDir(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: chmod 000 does not block reads")
	}
	rc := tree(t, "lib/LICENSE", "other/x.js")
	for _, locked := range []string{rc + "/lib", rc + "/other", rc} {
		must(t, os.Chmod(locked, 0))
		var bad []string
		list := func(dir string) ([]string, []error) {
			if _, err := os.ReadDir(dir); err != nil {
				return nil, []error{err}
			}
			return nil, nil
		}
		for tr := range Files(rc).Walk(false, list) {
			if len(tr.Errors) > 0 {
				bad = append(bad, strings.TrimSuffix(tr.Dir, "/."))
			}
		}
		must(t, os.Chmod(locked, 0o755))
		if len(bad) != 1 || bad[0] != locked {
			t.Errorf("%s locked: unreadable %q", locked, bad)
		}
	}
}
