package signinginventory

import (
	"errors"
	"io/fs"
	"os"
	"syscall"
)

// cannot records an input that exists and could not be read: a WARN unreadable row, and the run is incomplete.
// It is false for no error and for a path that is not there, which is no input.
func (r *run) cannot(path string, err error) bool {
	if err == nil || errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return false
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	msg := path + ": " + err.Error()
	r.unread = append(r.unread, msg)
	r.add("WARN", "unreadable", "%s", msg)
	return true
}

// open reports whether the file at path can be opened, recording it when it exists and cannot.
func (r *run) open(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		r.cannot(path, err)
		return false
	}
	_ = f.Close()
	return true
}
