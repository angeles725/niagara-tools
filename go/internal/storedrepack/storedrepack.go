// Package storedrepack repackages a signed N4 module jar with every entry STORED, so Workbench's re-signing
// never meets a deflate size mismatch (toolbelt/stored-repack.sh has the why). The entries stream from the
// input zip to a temporary file beside the output, which is linked into place only once it is complete and
// checked: no extraction to disk, no zip/unzip tools, and never a partial output jar.
package storedrepack

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/strerror"
)

// usage is lines 2-15 of toolbelt/stored-repack.sh without their "# " (the bash printed them with sed).
const usage = `stored-repack.sh — repackage a signed N4 module jar with every entry STORED (no compression).

WHY: Workbench's JarFileSigner re-deflates each entry while re-signing; when the JDK that built
the jar (WSL OpenJDK 8) and the Workbench JDK (Windows Zulu 8) deflate to different sizes it aborts
with "ZipException: invalid entry compressed size (expected N but got M)". A clean rebuild does NOT
fix it (same deflater, same size) and a local ` + "`jarsigner`" + ` cannot detect it (same deflater again).
STORED entries make the mismatch impossible by construction and keep the content bytes identical,
so the existing signature stays valid. Field-confirmed (operator re-signed STORED jars, 2026-09-01).

Entry order matters for a valid signed jar: META-INF/MANIFEST.MF first, then every
META-INF/<ALIAS>.SF with its .RSA/.DSA/.EC block (NIAGARA4, CODESIGN, SERVER1, ...), then everything else. Cost: a bigger jar (deflate ratio lost).

Usage: stored-repack.sh <in.jar> <out.jar>      (refuses to overwrite an existing out.jar)
Check: verify-module.sh --stored <out.jar>      (0 "Defl:" entries)
`

const manifest = "META-INF/MANIFEST.MF"

// Main runs `stored-repack <in.jar> <out.jar>`. Exits 0 with one summary line; 1 for an input that is not a
// readable jar, an existing output, or an output that cannot be written; 2 for usage.
func Main(args []string, s cli.Stdio) int {
	fail := func(format string, a ...any) int {
		fmt.Fprintf(s.Err, "stored-repack: "+format+"\n", a...)
		return 1
	}
	if len(args) != 2 {
		fmt.Fprint(s.Err, usage)
		return 2
	}
	in, out := args[0], args[1]
	// unreadable is an input the bash's unzip refused: the Go reason, then the bash's own line.
	unreadable := func(reason error) int {
		fmt.Fprintf(s.Err, "stored-repack: %s: %v\n", in, reason)
		return fail("cannot unzip %s", in)
	}
	if st, err := os.Stat(in); err != nil || !st.Mode().IsRegular() {
		return fail("input jar not found: %s", in)
	}
	// Lstat, not bash's [ -e ]: a dangling symlink is an existing output too (zip wrote through it).
	if _, err := os.Lstat(out); err == nil {
		return fail("refusing to overwrite existing %s", out)
	}
	abs, err := filepath.Abs(out)
	if err != nil {
		return fail("cannot resolve %s: %s", out, strerror.Text(err))
	}
	zr, err := zip.OpenReader(in)
	if err != nil {
		return unreadable(err)
	}
	defer zr.Close()
	files, sigs, err := order(zr.File)
	if err != nil {
		return unreadable(err)
	}
	if len(files) == 0 || files[0].Name != manifest {
		return fail("no %s in %s (not a jar)", manifest, in)
	}
	n, deflated, err := write(out, files)
	var bad *entryError
	switch {
	case deflated > 0:
		return fail("%d deflated entries remain in %s", deflated, abs)
	case errors.As(err, &bad):
		return unreadable(bad)
	case errors.Is(err, fs.ErrExist):
		return fail("refusing to overwrite existing %s", out)
	case err != nil:
		return fail("cannot write %s: %s", out, strerror.Text(err))
	}
	kept := "none"
	if len(sigs) > 0 {
		kept = strings.Join(sigs, " ")
	}
	fmt.Fprintf(s.Out, "stored-repack: %s  (%d entries, all STORED, signature entries kept: %s)\n", abs, n, kept)
	return 0
}

// order is the file entries of a jar in repack order: the manifest, each META-INF/<ALIAS>.SF (byte order, as
// the bash glob sorted under LC_ALL=C) followed by its .RSA, .DSA and .EC blocks, then every other file entry in
// input order. Directory entries are dropped (zip -D). sigs names the signature entries in that order. An
// entry name the bash's unzip refused (absolute, a ".." component, or a duplicate) is an error.
func order(all []*zip.File) (files []*zip.File, sigs []string, err error) {
	byName := map[string]*zip.File{}
	for _, f := range all {
		if err := safeName(f.Name); err != nil {
			return nil, nil, err
		}
		if byName[f.Name] != nil {
			return nil, nil, fmt.Errorf("duplicate entry %s", f.Name)
		}
		byName[f.Name] = f
	}
	var sfs []string
	for name := range byName {
		if dir, base := path.Split(name); dir == "META-INF/" && strings.HasSuffix(base, ".SF") && !strings.HasPrefix(base, ".") {
			sfs = append(sfs, name)
		}
	}
	sort.Strings(sfs)
	first := map[string]bool{}
	if f := byName[manifest]; f != nil {
		files, first[manifest] = append(files, f), true
	}
	for _, sf := range sfs {
		stem := strings.TrimSuffix(sf, "SF")
		for _, name := range []string{sf, stem + "RSA", stem + "DSA", stem + "EC"} {
			if f := byName[name]; f != nil {
				files, first[name], sigs = append(files, f), true, append(sigs, name)
			}
		}
	}
	for _, f := range all {
		if !first[f.Name] && !strings.HasSuffix(f.Name, "/") {
			files = append(files, f)
		}
	}
	return files, sigs, nil
}

// safeName refuses an entry name that would land outside an extraction dir; the bash's unzip failed on it.
func safeName(name string) error {
	if name == "" || strings.HasPrefix(name, "/") || slices.Contains(strings.Split(name, "/"), "..") {
		return fmt.Errorf("unsafe entry name %q", name)
	}
	return nil
}

func (e *entryError) Error() string { return fmt.Sprintf("entry %s: %v", e.name, e.err) }

func (s *readSide) Read(p []byte) (int, error) {
	n, err := s.r.Read(p)
	if err != nil && err != io.EOF {
		s.err = err
	}
	return n, err
}
