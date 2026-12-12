// Package distmanifest reads the manifest and the entry list of a backup .dist (issue #1305) without extracting
// anything: the file is a zip, the manifest is its META-INF/dist.xml entry (BBackupService.java:732-734, written
// last), and the file is untrusted input — only entry names and that one entry are read, every name is checked
// before it is used, and the read of the manifest is capped.
package distmanifest

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	// ManifestPath is the entry that holds the manifest.
	ManifestPath = "META-INF/dist.xml"
	// MaxManifestBytes caps what is read of the manifest, declared or actual.
	MaxManifestBytes = 8 << 20
	// MaxEntries caps the entry list the report will count.
	MaxEntries = 1_000_000
)

// Archive is what Read takes from a .dist: every entry name and the bytes of the manifest entry.
type Archive struct {
	Names    []string
	Manifest []byte
}

// CheckName refuses an entry name that could leave a directory it is extracted into: a ".." segment, an absolute
// path, a drive letter, a NUL, or an empty name. Both "/" and "\" separate segments.
func CheckName(name string) error {
	switch {
	case name == "":
		return errors.New("empty entry name")
	case strings.ContainsRune(name, 0):
		return errors.New("entry name holds a NUL")
	case name[0] == '/' || name[0] == '\\':
		return errors.New("absolute entry name")
	case len(name) >= 2 && name[1] == ':' && (name[0]|0x20 >= 'a' && name[0]|0x20 <= 'z'):
		return errors.New("entry name starts with a drive letter")
	}
	for _, seg := range strings.FieldsFunc(name, func(r rune) bool { return r == '/' || r == '\\' }) {
		if seg == ".." {
			return errors.New("entry name has a .. segment")
		}
	}
	return nil
}

// Read opens path, checks every entry name and returns the names and the manifest. It writes nothing.
func Read(path string) (Archive, error) {
	st, err := os.Stat(path)
	if err != nil {
		return Archive{}, err
	}
	if !st.Mode().IsRegular() {
		return Archive{}, fmt.Errorf("%s is not a regular file", path)
	}
	zr, err := zip.OpenReader(path)
	if err != nil && zr == nil {
		return Archive{}, fmt.Errorf("not a readable zip file: %w", err)
	}
	defer zr.Close()
	if len(zr.File) > MaxEntries {
		return Archive{}, fmt.Errorf("%d entries, more than the %d this report counts", len(zr.File), MaxEntries)
	}
	var a Archive
	var manifest *zip.File
	for _, f := range zr.File {
		if err := CheckName(f.Name); err != nil {
			return Archive{}, fmt.Errorf("refused entry name %q: %v", f.Name, err)
		}
		a.Names = append(a.Names, f.Name)
		if f.Name == ManifestPath {
			if manifest != nil {
				return Archive{}, errors.New("two " + ManifestPath + " entries: refusing to guess which one the installer reads")
			}
			manifest = f
		}
	}
	if manifest == nil {
		return Archive{}, errors.New("no " + ManifestPath + " entry: this is not a backup .dist")
	}
	if a.Manifest, err = readCapped(manifest); err != nil {
		return Archive{}, err
	}
	return a, nil
}

// readCapped reads one entry in full, refusing one larger than MaxManifestBytes by its header or by its content.
func readCapped(f *zip.File) ([]byte, error) {
	tooBig := fmt.Errorf("%s is larger than %d bytes", ManifestPath, MaxManifestBytes)
	if f.UncompressedSize64 > MaxManifestBytes {
		return nil, tooBig
	}
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("cannot read %s: %w", ManifestPath, err)
	}
	defer rc.Close()
	b, err := io.ReadAll(io.LimitReader(rc, MaxManifestBytes+1))
	if err != nil {
		return nil, fmt.Errorf("cannot read %s: %w", ManifestPath, err)
	}
	if len(b) > MaxManifestBytes {
		return nil, tooBig
	}
	return b, nil
}
