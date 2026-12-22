package thirdparty

import "iter"

// Tree is one listing, including any directories the walk could not read. Paths
// start with Dir, even when the root itself is a symlink.
type Tree struct {
	Dir    string
	Vendor bool // paths in this tree are listed in VENDORED.md relative to vendor/, not rc/
	Paths  []string
	Errors []error
}

// FileSet is the source of vendored files for the floor and the ledger.
type FileSet struct {
	rc     string
	roots  []string
	unread []unread
}

// Files discovers the third-party roots once. The caller checks vendor/ separately:
// a dangling link is a fault for the floor but absent for the ledger.
func Files(rc string) FileSet {
	roots, faults := find(rc)
	return FileSet{rc: rc, roots: roots, unread: faults}
}

// Walk lists vendor/ first if present, then each root in Roots order, including
// empty trees, then each directory the root search could not read, as a Tree with its error. The ledger can stop at the first error; the floor needs them all.
// list chooses the files within a tree: only the floor enters hidden directories.
func (s FileSet) Walk(vendorPresent bool, list func(string) ([]string, []error)) iter.Seq[Tree] {
	return func(yield func(Tree) bool) {
		visit := func(root string) bool {
			dir := s.rc + "/" + root
			paths, errs := list(dir)
			return yield(Tree{Dir: dir, Vendor: root == "vendor", Paths: paths, Errors: errs})
		}
		if vendorPresent && !visit("vendor") {
			return
		}
		for _, root := range s.roots {
			if !visit(root) {
				return
			}
		}
		for _, u := range s.unread {
			// one under a root was already listed, and reported, with that root
			if !Below(s.roots, u.rel) && !yield(Tree{Dir: u.err.Path, Errors: []error{u.err}}) {
				return
			}
		}
	}
}
