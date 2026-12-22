package lint

import (
	"errors"
	"os"
)

// checkRoots refuses a root that is neither a directory nor a regular file fileRoot (Spec.FileRoot) accepts.
func checkRoots(name string, roots []string, fileRoot func(string) bool) error {
	for _, root := range roots {
		st, err := os.Stat(root)
		if err != nil || !(st.IsDir() || st.Mode().IsRegular() && fileRoot != nil && fileRoot(root)) {
			return errors.New(name + ": not a directory: " + root + "\n")
		}
	}
	return nil
}
