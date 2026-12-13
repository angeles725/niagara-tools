package reportmodule

import (
	"reflect"
	"testing"
)

func TestLicenceFile(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]bool{"LICENSE": true, "LICENSE.md": true, "license.txt": true, "LICENCE": true,
		"COPYING": true, "NOTICE.txt": true, "LICENSE-MIT": true, "LICENSEE.js": false, "licenses.js": false,
		"notice.js": true, "app.js": false, "": false} {
		if got := licenceFile(name); got != want {
			t.Errorf("licenceFile(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestThirdPartyRoots(t *testing.T) {
	t.Parallel()
	rc := tree(t,
		"LICENSE",                             // the module's own, at the rc root: never a root
		"app/lib/three/LICENSE", "g/LICENSE/", // outermost wins; a directory named LICENSE is no licence file
		"app/lib/three/addons/LICENSE.md",
		"b/lib/x/LICENSE.md", "c/own.js", "vendor/y/LICENSE", "ext/z/LICENSE", ".hid/w/LICENSE",
		"d/e[1]/LICENSE", "f/NOTICE")
	want := []string{"app/lib/three", "b/lib/x", "f"}
	if got := thirdPartyRoots(rc); !reflect.DeepEqual(got, want) {
		t.Errorf("thirdPartyRoots = %q, want %q", got, want)
	}
	if got := thirdPartyRoots(tree(t, "a.js", "js/b.js")); got != nil {
		t.Errorf("a tree with no licence file has no root: %q", got)
	}
}

func TestHasOwnJSBelowRoots(t *testing.T) {
	t.Parallel()
	rc := tree(t, "app/lib/three/addons/o.js", "app/lib/three/LICENSE")
	if !hasOwnJS(rc) {
		t.Error("without roots the library is own js")
	}
	if hasOwnJS(rc, "app/lib/three") {
		t.Error("js below a third-party root is not own js")
	}
	if !hasOwnJS(tree(t, "app/lib/three/a.js", "app/main.js"), "app/lib/three") {
		t.Error("js beside a root is still own js")
	}
}

func TestIgnoreArgs(t *testing.T) {
	t.Parallel()
	if got := ignoreArgs(nil); got != nil {
		t.Errorf("no roots, no arguments: %q", got)
	}
	want := []string{"--ignore-pattern", "a/b/**", "--ignore-pattern", "c/**"}
	if got := ignoreArgs([]string{"a/b", "c"}); !reflect.DeepEqual(got, want) {
		t.Errorf("ignoreArgs = %q, want %q", got, want)
	}
}
