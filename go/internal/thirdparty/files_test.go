package thirdparty

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func TestFiles(t *testing.T) {
	t.Parallel()
	rc := tree(t, "vendor/THIRD-PARTY.md=vendored-root: b\nvendored-root: a/nested\n",
		"vendor/z.js", "a/LICENSE", "a/nested/y.js", "b/x.css", "own.js")
	must(t, os.Symlink(rc+"/a", rc+"/linked"))
	// Use a shallow listing here: what files each lint selects within a tree is its own policy.
	list := func(dir string) ([]string, []error) {
		paths, err := filepath.Glob(dir + "/*.*")
		must(t, err)
		return paths, nil
	}
	want := []Tree{
		{Dir: rc + "/vendor", Vendor: true, Paths: []string{rc + "/vendor/THIRD-PARTY.md", rc + "/vendor/z.js"}},
		{Dir: rc + "/a"}, // even an empty selection establishes a root for the floor's nothing-to-check note
		{Dir: rc + "/b", Paths: []string{rc + "/b/x.css"}},
	}
	if got := slices.Collect(Files(rc).Walk(true, list)); !reflect.DeepEqual(got, want) {
		t.Fatalf("trees = %+v, want %+v", got, want)
	}
}

func TestFilesWithoutVendorKeepsWalkErrors(t *testing.T) {
	t.Parallel()
	rc := tree(t, "lib/LICENCE.md", "own.js")
	list := func(dir string) ([]string, []error) {
		return []string{dir + "/LICENCE.md"}, []error{os.ErrPermission, os.ErrNotExist}
	}
	want := []Tree{{Dir: rc + "/lib", Paths: []string{rc + "/lib/LICENCE.md"}, Errors: []error{os.ErrPermission, os.ErrNotExist}}}
	if got := slices.Collect(Files(rc).Walk(false, list)); !reflect.DeepEqual(got, want) {
		t.Fatalf("trees = %+v, want %+v", got, want)
	}
}
