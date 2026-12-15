// Package indexed is what the lints that read the type index (typeindex, issue #1557) share: the --version and
// --index-dir options and the
// loading of the index with its distinct "not available" exit, the module:Type declarations of the module being linted,
// and the reading
// of a .bog, .px or palette as elements with the module each type prefix names.
package indexed

import (
	"errors"
	"os"

	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

// Options are the Mode Valued options of a lint that reads the index.
var Options = []string{"--version", "--index-dir"}

// Load opens the index for --version (a version or its major.minor), in --index-dir or in typeindex.Dir. No --version
// is a usage error
// (exit 3); no index is an *lint.ExitError with typeindex.ExitNoIndex and the message "<id>: type index not available,
// run type-index",
// so a caller never takes the absence for a pass; an index that cannot be read is exit 3 with the reason.
func Load(id, usage string, a lint.Args) (*typeindex.Index, error) {
	v := last(a.Values["--version"])
	if v == "" {
		return nil, errors.New(id + ": no --version <version>: the type index is per Niagara version\n" + usage + "\n")
	}
	dir := last(a.Values["--index-dir"])
	if dir == "" {
		dir = typeindex.Dir(os.Getenv)
	}
	x, err := typeindex.Open(dir, v)
	switch {
	case errors.Is(err, typeindex.ErrNotAvailable):
		msg := id + ": " + err.Error() + " (version " + v + ")\n"
		return nil, &lint.ExitError{Code: typeindex.ExitNoIndex, Msg: msg}
	case err != nil:
		return nil, errors.New(id + ": " + err.Error() + "\n")
	}
	return x, nil
}

func last(vals []string) string {
	if len(vals) == 0 {
		return ""
	}
	return vals[len(vals)-1]
}
