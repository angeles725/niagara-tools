package modulecontext

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"slices"
)

// DirSource reads Allowlist files below root through os.Root (no escape), refuses a final symbolic link and reads
// at most maxSource bytes. Any other path is not readable.
type DirSource string

func (d DirSource) ReadFile(rel string) ([]byte, error) {
	if !slices.Contains(Allowlist, rel) {
		return nil, fs.ErrPermission
	}
	root, err := os.OpenRoot(string(d))
	if err != nil {
		return nil, err
	}
	defer root.Close()
	if st, err := root.Lstat(rel); err != nil {
		return nil, err
	} else if st.Mode()&os.ModeSymlink != 0 {
		return nil, ErrUnsafeLink
	} else if !st.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	f, err := root.Open(rel)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxSource+1))
	if err == nil && len(b) > maxSource {
		return nil, ErrTooLarge
	}
	return b, err
}
