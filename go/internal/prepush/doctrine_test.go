package prepush

import "testing"

// TestLiveCiteToolSelectsTheResolver: the resolver's packages, command and wrapper, whose change
// re-checks the whole set.
func TestLiveCiteToolSelectsTheResolver(t *testing.T) {
	for path, want := range map[string]bool{
		"go/internal/citeparse/parse.go":                       true,
		"go/internal/citeresolve/resolve.go":                   true,
		"go/internal/citeresolve/testdata/a/b.txt":             true,
		"go/cmd/kit-cite-resolve/main.go":                      true,
		"build-n4-module-kit/toolbelt/kit-cite-resolve.sh":     true,
		"build-n4-module-kit/toolbelt/kit-cite-resolve.sh.bak": false,
		"build-n4-module-kit/toolbelt/kit-state.sh":            false,
		"go/internal/citeparsex/parse.go":                      false,
		"go/internal/citeparse":                                false, // a directory prefix needs its slash
		"go/internal/prepush/livecite.go":                      false,
		"go/cmd/kit-cite-resolve-x/main.go":                    false,
		"x/go/cmd/kit-cite-resolve/main.go":                    false,
		"go/README.md":                                         false,
	} {
		if got := liveCiteTool.MatchString(path); got != want {
			t.Errorf("liveCiteTool matches %q = %v, want %v", path, got, want)
		}
	}
}
