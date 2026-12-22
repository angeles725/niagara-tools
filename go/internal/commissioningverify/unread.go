package commissioningverify

import (
	"errors"
	"io/fs"
	"os"
	"syscall"

	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/strerror"
)

// unread is the sources that exist and could not be read, each as "<path>: <cause>". Any makes the run incomplete.
type unread []string

// add records err for path. A path that is not there was not given, so it is no unread source.
func (u *unread) add(path string, err error) {
	if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR) {
		*u = append(*u, path+": "+strerror.Text(err))
	}
}

// open reports whether the file at path can be opened, recording it when it exists and cannot.
func (u *unread) open(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		u.add(path, err)
		return false
	}
	_ = f.Close()
	return true
}

// isFile is whether path is a regular file, recording it when that cannot be found out.
func (u *unread) isFile(path string) bool {
	st, err := os.Stat(path)
	u.add(path, err)
	return err == nil && st.Mode().IsRegular()
}

// tree records what of a src folder the source lints cannot read: its folders and the *.java files they select.
func (u *unread) tree(src string) {
	files, err := lint.Walk(src, lint.Selection{Names: []string{"*.java"}})
	var walk *lint.WalkError
	if errors.As(err, &walk) {
		u.add(walk.Path, walk.Err)
	}
	for _, f := range files {
		if !u.open(f) {
			return
		}
	}
}
