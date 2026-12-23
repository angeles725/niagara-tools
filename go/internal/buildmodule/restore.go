package buildmodule

import (
	"errors"
	"os"
	"path/filepath"
)

// restoreTemp names what a restore makes beside a modules/ entry before renaming it there; it does not end in
// ".jar", so nothing reads it as a module.
const restoreTemp = ".restore-*.tmp"

// putBack makes the modules/ entry dst what it was before the build: the same symlink when it was one, else the
// bytes of the snapshot. A mirror's links name the jars of a real install, so dst is never written in place: it
// is replaced by rename, and left alone when it did not change. A link whose target changed is an error, since
// only writing into that install would undo it.
func putBack(snap snapshot, dst string) error {
	if snap.link == "" {
		return putCopy(snap.backup, dst)
	}
	if now, err := os.Readlink(dst); err != nil || now != snap.link {
		if err := replaceEntry(dst, func(tmp string) error {
			if err := os.Remove(tmp); err != nil {
				return fileError("write", dst, err)
			}
			if err := os.Symlink(snap.link, tmp); err != nil {
				return fileError("write", dst, err)
			}
			return nil
		}); err != nil {
			return err
		}
	}
	if !sameContent(snap.backup, dst) {
		return errors.New("cannot restore " + dst + " -> " + snap.link + ": the file it links to was changed during the build")
	}
	return nil
}

// putCopy makes dst hold the bytes of src, replacing whatever entry is there; an entry that already reads as
// them is left alone.
func putCopy(src, dst string) error {
	if sameContent(src, dst) {
		return nil
	}
	return replaceEntry(dst, func(tmp string) error { return copyFile(src, tmp) })
}

// replaceEntry renames over dst what create makes of an empty temporary file beside it, so dst is either whole
// or untouched, and nothing it links to is opened.
func replaceEntry(dst string, create func(tmp string) error) error {
	f, err := os.CreateTemp(filepath.Dir(dst), restoreTemp)
	if err != nil {
		return fileError("write", dst, err)
	}
	tmp := f.Name()
	defer os.Remove(tmp) // nothing is left to remove once it was renamed
	if err := f.Close(); err != nil {
		return fileError("write", dst, err)
	}
	if err := create(tmp); err != nil {
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		return fileError("write", dst, err)
	}
	return nil
}
