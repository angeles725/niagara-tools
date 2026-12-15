// Package fsutil holds the small file-system helpers the tools used to define one by one: the shell's
// [ -d ], [ -f ] and [ -e ] as booleans, an exclusive file copy and a plain file write that makes its directory.
// A helper with another answer (a symlink not followed, an error to report, the mode and times kept) stays with
// its package.
package fsutil

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// IsDir is test -d: a directory, symlinks followed. It is false too for a path that cannot be looked at.
func IsDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// IsFile is test -f: a regular file, symlinks followed. A directory is not one.
func IsFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.Mode().IsRegular()
}

// Exists is test -e: any file-system entry, a directory too, symlinks followed (a dangling link is not one).
func Exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// CopyFile writes the bytes of src to a new file dst and returns how many it wrote. dst is created with
// perm (plus owner read and write, less the umask) and never overwritten: one that exists is an error
// (fs.ErrExist). Neither the mode of src, nor its times, nor an fsync follow.
func CopyFile(src, dst string, perm fs.FileMode) (int64, error) {
	in, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm|0o600)
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return n, err
}

// WriteFile creates or truncates path with text (mode 0644 under the umask) and makes the directories above it
// (0755) first: a plain write, not atomic, for a tree the caller builds new. The first error is returned.
func WriteFile(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(text), 0o644)
}
