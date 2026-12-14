package reportmodule

import (
	"reflect"
	"testing"
)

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
