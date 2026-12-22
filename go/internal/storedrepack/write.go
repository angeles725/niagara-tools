package storedrepack

import (
	"archive/zip"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// entryError is an input entry whose bytes cannot be read back as its headers declare them.
type entryError struct {
	name string
	err  error
}

// write streams files into a temporary file beside out, checks the result and links it to out; it returns the
// number of entries written. On an error, or when deflated counts entries the check found not STORED, nothing
// is left at out and the temporary file is removed.
func write(out string, files []*zip.File) (n, deflated int, err error) {
	tmp, err := os.CreateTemp(filepath.Dir(out), "."+filepath.Base(out)+".tmp-*")
	if err != nil {
		return 0, 0, err
	}
	defer func() {
		if err != nil {
			tmp.Close()
		}
		os.Remove(tmp.Name())
	}()
	zw := zip.NewWriter(tmp)
	for _, f := range files {
		if err := copyStored(zw, f); err != nil {
			return 0, 0, err
		}
	}
	if err := zw.Close(); err != nil {
		return 0, 0, err
	}
	if err := tmp.Sync(); err != nil {
		return 0, 0, err
	}
	if err := tmp.Close(); err != nil {
		return 0, 0, err
	}
	if n, deflated, err = check(tmp.Name()); err != nil || deflated > 0 {
		return 0, deflated, err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return 0, 0, err
	}
	// A link never replaces an existing out (fs.ErrExist); a filesystem without hard links gets a rename.
	if err := os.Link(tmp.Name(), out); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return 0, 0, err
		}
		if err := os.Rename(tmp.Name(), out); err != nil {
			return 0, 0, err
		}
	}
	return n, 0, nil
}

// copyStored writes f as a STORED entry: the CRC and size come from f's headers and go into the local header
// (no data descriptor), and the bytes stream through f.Open, which fails at EOF when they do not match those
// headers. No buffer is sized from a header.
func copyStored(zw *zip.Writer, f *zip.File) error {
	rc, err := f.Open()
	if err != nil {
		return &entryError{f.Name, err}
	}
	defer rc.Close()
	w, err := zw.CreateRaw(&zip.FileHeader{
		Name:    f.Name,
		Comment: f.Comment,
		Method:  zip.Store,
		Flags:   f.Flags & 0x800, // keep only the UTF-8 name flag; no data descriptor
		//lint:ignore SA1019 CreateRaw writes these fields, not Modified: the entry keeps its exact time
		ModifiedTime: f.ModifiedTime, ModifiedDate: f.ModifiedDate,
		CreatorVersion:     f.CreatorVersion,
		ExternalAttrs:      f.ExternalAttrs,
		CRC32:              f.CRC32,
		CompressedSize64:   f.UncompressedSize64,
		UncompressedSize64: f.UncompressedSize64,
	})
	if err != nil {
		return err
	}
	src := &readSide{r: rc}
	if _, err := io.Copy(w, src); err != nil {
		if src.err != nil {
			return &entryError{f.Name, src.err} // a bad CRC, size or deflate stream: the input is at fault
		}
		return err
	}
	return nil
}

// readSide remembers the error its reader returned, so a failed copy tells a bad input from a failed write.
type readSide struct {
	r   io.Reader
	err error
}

// check reopens the written zip and counts its entries and those not STORED (the bash counted the "Defl:"
// lines of unzip -v).
func check(p string) (n, deflated int, err error) {
	zr, err := zip.OpenReader(p)
	if err != nil {
		return 0, 0, err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Method != zip.Store {
			deflated++
		}
	}
	return len(zr.File), deflated, nil
}
