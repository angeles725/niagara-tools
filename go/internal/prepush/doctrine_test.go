package prepush

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/livedoctrine"
)

// The live doctrine set is livedoctrine's (the pattern and its test); the resolver pattern below is this package's.
// IsLiveDoctrine stays here for the one caller that has not moved (cardwidth) and must agree with it.
func TestIsLiveDoctrineIsTheLeafPackagesDefinition(t *testing.T) {
	for _, path := range []string{"README.md", "go/README.md", "build-n4-module-kit/types/driver.md", "CHANGELOG.md", "build-n4-module-kit/BUILD-STATE.md"} {
		if got, want := IsLiveDoctrine(path), livedoctrine.Is(path); got != want {
			t.Errorf("IsLiveDoctrine(%q) = %v, livedoctrine.Is = %v", path, got, want)
		}
	}
}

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
