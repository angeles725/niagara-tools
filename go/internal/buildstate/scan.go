package buildstate

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Problem is a ledger.d entry that yields no fragment: a contract violation, or (IO) an unreadable file.
type Problem struct {
	Name, Reason string
	IO           bool
}

// Scan parses every entry of dir in bytewise name order (dotfiles skipped). It fails closed: an
// unlistable dir is an error, an unreadable fragment an IO problem, any non-*.md entry a problem.
func Scan(dir string) ([]Fragment, []Problem, error) {
	entries, err := os.ReadDir(dir) // sorted by filename
	if err != nil {
		return nil, nil, err
	}
	var frags []Fragment
	var problems []Problem
	for _, de := range entries {
		name := de.Name()
		if name[0] == '.' {
			continue
		}
		path := filepath.Join(dir, name)
		st, err := os.Stat(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err == nil && (!st.Mode().IsRegular() || !strings.HasSuffix(name, ".md")) {
			problems = append(problems, Problem{Name: name, Reason: errStray})
			continue
		}
		var f Fragment
		var reason string
		if err == nil {
			f, reason, err = parseFile(name, path)
		}
		switch {
		case err != nil:
			problems = append(problems, Problem{Name: name, Reason: "cannot read: " + err.Error(), IO: true})
		case reason != "":
			problems = append(problems, Problem{Name: name, Reason: reason})
		default:
			frags = append(frags, f)
		}
	}
	return frags, problems, nil
}

func parseFile(name, path string) (Fragment, string, error) {
	fh, err := os.Open(path)
	if err != nil {
		return Fragment{}, "", err
	}
	defer fh.Close()
	return ParseFragment(name, fh)
}
