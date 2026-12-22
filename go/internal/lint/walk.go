package lint

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/strerror"
)

// Selection is which files under a root a rule reads, as the former bash lib toolbelt/lib/scan-files.sh selected them.
type Selection struct {
	Names []string // find -name patterns, any of which selects a regular file
	Prune []string // sub-directory names never entered (dot and *-worktrees sub-directories never are)
	// Except are find -name patterns that drop a file Names selected (`-not -name '*.min.js'`).
	Except []string
	// Paths are find -path patterns on a selected file's whole path, one of which must match when set
	// (`-path '*/rc/*'`), and PrunePaths those of a sub-directory never entered (`--prune-path '*/rc/ext'`).
	// As in find, `*` and `?` match a "/" too; no other pattern character is supported.
	Paths, PrunePaths []string
}

func (s Selection) selects(name string) bool {
	return matchAny(s.Names, name, false) && !matchAny(s.Except, name, false)
}

// keeps reports whether s reads file p, found under root: its name and path select it and no directory
// between root and p is pruned.
func (s Selection) keeps(root, p string) bool {
	return s.selects(baseName(p)) && (len(s.Paths) == 0 || matchAny(s.Paths, p, true)) && !prunedFor(s, root, p)
}

// prunes also skips sibling "*-worktrees" checkouts, which would report every finding once per checkout.
// dir is the sub-directory's name and full its path as the walk spells it.
func (s Selection) prunes(dir, full string) bool {
	if strings.HasPrefix(dir, ".") || strings.HasSuffix(dir, "-worktrees") {
		return true
	}
	for _, p := range s.Prune {
		if p == dir {
			return true
		}
	}
	return matchAny(s.PrunePaths, full, true)
}

// matchAny reports whether one of patterns matches name: path.Match for a -name pattern, findPath for a
// -path pattern (whole set).
func matchAny(patterns []string, name string, whole bool) bool {
	for _, p := range patterns {
		if whole && findPath(p, name) {
			return true
		}
		if ok, _ := path.Match(p, name); ok && !whole {
			return true
		}
	}
	return false
}

// findPath is find -path matching (fnmatch without FNM_PATHNAME) for patterns of literal bytes, `*` (any
// run, "/" included) and `?` (any one byte).
func findPath(pattern, s string) bool {
	if pattern == "" {
		return s == ""
	}
	switch pattern[0] {
	case '*':
		for i := 0; i <= len(s); i++ {
			if findPath(pattern[1:], s[i:]) {
				return true
			}
		}
		return false
	case '?':
		return s != "" && findPath(pattern[1:], s[1:])
	}
	return s != "" && s[0] == pattern[0] && findPath(pattern[1:], s[1:])
}

// WalkError is a directory the walk could not read; its text is the line GNU find printed for it
// under LC_ALL=C (which the former toolbelt/lib/awk-lint.sh exported), path quoted as strerror.FindQuote spells it.
type WalkError struct {
	Path string
	Err  error
}

func (e *WalkError) Error() string {
	return "find: " + strerror.FindQuote(e.Path) + ": " + strerror.Text(e.Err)
}

// ErrOutside is the WalkError reason of a link whose target is out of the root: reading it would read a sibling
// module, or the whole file system.
var ErrOutside = errors.New("symbolic link out of the walked root, not read; " +
	"copy what it holds here, or run on a root that holds its target")

// Walk lists the regular files under root that sel selects, sorted bytewise (LC_ALL=C sort), with
// paths spelled as find spells them (root + "/" + name, or root + name when root ends in "/").
// The root itself is never pruned and, being a symlink, is followed (find -H, issue #329) with paths
// still spelled from the root as given. A link below it is read as what its own path says, wherever inside
// the root it points, as the build reads it (#1817): sel prunes and selects the link's path, so a file may be
// listed under two paths, and a folder that is already being walked is not entered again. Links under
// node_modules are third party and are not followed. A root or a selected link that cannot be stat'ed, a link
// out of the root (ErrOutside) and a directory that cannot be read are a *WalkError, never an empty clean
// list: the first one is returned after the rest of the tree is walked, and the caller must treat it as an
// incomplete scan (fail closed).
func Walk(root string, sel Selection) ([]string, error) {
	var files []string
	var first error
	fail := func(p string, err error) {
		if first == nil {
			first = &WalkError{Path: p, Err: err}
		}
	}
	var links follower        // only its realRoot, to tell a target that is inside
	open := map[string]bool{} // the real paths of the folders between the root and the one being read
	var walk func(dir, real string)
	walk = func(dir, real string) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			fail(dir, err)
			return
		}
		open[real] = true
		defer delete(open, real)
		prefix := dir + "/"
		if strings.HasSuffix(dir, "/") {
			prefix = dir
		}
		for _, e := range entries {
			name, full, mode := e.Name(), prefix+e.Name(), e.Type()
			to := filepath.Join(real, name)
			selected := sel.selects(name) && (len(sel.Paths) == 0 || matchAny(sel.Paths, full, true))
			if mode&os.ModeSymlink != 0 {
				if strings.Contains("/"+strings.TrimPrefix(full, root)+"/", "/node_modules/") {
					continue
				}
				st, err := os.Stat(full)
				if err != nil {
					if selected {
						fail(full, err)
					}
					continue
				}
				mode = st.Mode().Type()
				if mode.IsDir() && sel.prunes(name, full) || !mode.IsDir() && !selected {
					continue
				}
				if to, err = realPath(full); err != nil {
					fail(full, err)
					continue
				}
				if !links.inside(to) {
					fail(full, ErrOutside)
					continue
				}
			}
			switch {
			case mode.IsDir():
				if !sel.prunes(name, full) && !open[to] {
					walk(full, to)
				}
			case mode.IsRegular() && selected:
				files = append(files, full)
			}
		}
	}
	if st, err := os.Stat(root); err != nil {
		return nil, &WalkError{Path: root, Err: err}
	} else if st.IsDir() {
		if links.realRoot, err = realPath(root); err != nil {
			return nil, &WalkError{Path: root, Err: err}
		}
		walk(root, links.realRoot)
	}
	sort.Strings(files)
	return files, first
}

// realPath is the absolute path of p with no symlink left in it.
func realPath(p string) (string, error) {
	real, err := filepath.EvalSymlinks(p)
	if err != nil {
		return "", err
	}
	return filepath.Abs(real)
}
