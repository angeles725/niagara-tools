package mirrorhome

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"syscall"

	"github.com/angeles725/niagara-tools/go/internal/modulejars"
	"github.com/angeles725/niagara-tools/go/internal/reportmodule"
)

// plan reads what the mirror will link, before anything is wiped: the source's top-level entries but
// modules/, and the jars under modules/ that exist and are not excluded. Dot files are not linked (the
// bash tool's globs skipped them).
//
// It refuses what the bash tool reported as "mirror ready": a relative source, whose links (the source
// as given + the name) dangle from inside the mirror, and a source that cannot be listed.
func (m *mirror) plan() int {
	if !strings.HasPrefix(m.src, "/") {
		return m.stop(ExitUsage, msgRelative, m.src)
	}
	top, err := visible(m.src)
	if err != nil {
		return m.fault(err)
	}
	for _, name := range top {
		if name != modules {
			m.entries = append(m.entries, name)
		}
	}
	jars, err := modulejars.Names(m.src + "/" + modules)
	if err != nil && !errors.Is(err, syscall.ENOENT) && !errors.Is(err, syscall.ENOTDIR) {
		return m.fault(err)
	}
	for _, name := range jars {
		if slices.Contains(m.exclude, name) {
			continue
		}
		if _, err := os.Stat(m.src + "/" + modules + "/" + name); err == nil { // a dangling link is no jar
			m.jars = append(m.jars, name)
		}
	}
	return proceed
}

// visible is the names in dir that do not start with a dot, sorted.
func visible(dir string) ([]string, error) {
	held, err := os.ReadDir(dir)
	var names []string
	for _, e := range held {
		if !strings.HasPrefix(e.Name(), ".") {
			names = append(names, e.Name())
		}
	}
	return names, err
}

// wipe removes the mirror dir the guards allowed (never a symlink: guard B refuses one). Spelled with a
// final slash, the directory is emptied rather than removed (what `rm -rf <dir>/` did). A mirror that holds
// replaced jars (reportmodule.ReplacedDir, what build.sh keeps: the only copies) keeps them, and its marker, so
// a run that stops before build still leaves a mirror a rerun accepts.
func (m *mirror) wipe() int {
	if !m.exists {
		return proceed
	}
	_, err := os.Lstat(m.at + "/" + reportmodule.ReplacedDir)
	keeps := err == nil
	if !keeps && !strings.HasSuffix(m.dir, "/") {
		if err := os.RemoveAll(m.at); err != nil {
			return m.fault(err)
		}
		return proceed
	}
	held, err := os.ReadDir(m.at)
	if err != nil {
		return m.fault(err)
	}
	for _, e := range held {
		if keeps && (e.Name() == reportmodule.ReplacedDir || e.Name() == Marker) {
			continue
		}
		if err := os.RemoveAll(m.at + "/" + e.Name()); err != nil {
			return m.fault(err)
		}
	}
	return proceed
}

// build makes the mirror: the real modules/, the marker, the links (each to the source as given + the
// name), then the ready line.
func (m *mirror) build() int {
	if err := os.MkdirAll(m.at+"/"+modules, 0o777); err != nil {
		return m.fault(err)
	}
	marker := fmt.Sprintf(markerFormat, m.srcAbs, m.now().Format(markerTime))
	if err := os.WriteFile(m.at+"/"+Marker, []byte(marker), 0o666); err != nil {
		return m.fault(err)
	}
	for _, name := range m.entries {
		if err := os.Symlink(m.src+"/"+name, m.at+"/"+name); err != nil {
			return m.fault(err)
		}
	}
	for _, name := range m.jars {
		if err := os.Symlink(m.src+"/"+modules+"/"+name, m.at+"/"+modules+"/"+name); err != nil {
			return m.fault(err)
		}
	}
	excluded := strings.Join(m.exclude, " ")
	if excluded == "" {
		excluded = noneExcluded
	}
	fmt.Fprintf(m.s.Out, msgReady, m.dir, len(m.jars), excluded)
	return ExitOK
}
