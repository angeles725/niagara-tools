package templatedrift

// The templates the tool knows, as named in build-n4-module-kit/templates.
const (
	templateLogin  = "dashboard-login"
	templateExport = "service-job"
)

// fix is one kit fix to a template class: where its code is (locate), what the code looked like before the fix
// (old), after it as a copy in the module (current) and once the module calls the shared cores of kitCommon (shared).
// The patterns are token runs (match.go) taken from the history of the template, so they name no module.
type fix struct {
	template string
	id       string
	missing  string // what the module lacks while the shape is old, in neutral words
	locate   pattern
	old      []pattern
	current  []pattern
	shared   []pattern
}

// shape is what check finds in a located file.
type shape string

const (
	shapeOld     shape = "old"
	shapeCurrent shape = "current"
	shapeShared  shape = "shared"
	shapeUnknown shape = "unknown" // the class is there but matches no known shape: edited by hand, not judged
)

// judge says which shape the tokens of a located file have. An old pattern wins: a file that still holds the old
// code is behind, whatever else it holds.
func (f fix) judge(tokens []string) shape {
	switch {
	case anyIn(f.old, tokens):
		return shapeOld
	case anyIn(f.shared, tokens):
		return shapeShared
	case anyIn(f.current, tokens):
		return shapeCurrent
	}
	return shapeUnknown
}

// fixes is every known fix, in the order a report prints them.
func fixes() []fix { return append(append([]fix{}, loginFixes...), exportFixes...) }
