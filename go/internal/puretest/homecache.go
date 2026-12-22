package puretest

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

// On a Windows drive (WSL's 9p) javac takes over a minute to open the jars of <home>/modules, so the adapters
// compile against a copy of them on the Linux filesystem: one directory per home and per set of jar names, sizes
// and modification times, under the kit's cache (issue #1748). Nothing is written under the home.

const (
	v9fsMagic   = 0x01021997
	jarCache    = "niagara-tools/pure-test" // under $XDG_CACHE_HOME, else $HOME/.cache
	halfCopy    = "tmp."                    // a copy not yet published
	unusedAfter = time.Hour                 // a copy, published or not, that another run may still use until then
)

// slowJar reports whether path sits on a filesystem where javac is too slow to read jars in place.
var slowJar = func(path string) bool {
	var st syscall.Statfs_t
	return syscall.Statfs(path, &st) == nil && int64(st.Type) == v9fsMagic
}

// modulesDir is the directory whose jars the adapters compile against: <home>/modules, or its local copy when a
// jar there is slow to read. A copy that cannot be made leaves <home>/modules, so the run's result is the same.
func (r *run) modulesDir(home string) string {
	source := home + "/modules"
	found, _ := filepath.Glob(source + "/*.jar")
	if !slices.ContainsFunc(found, slowJar) {
		return source
	}
	dir, err := r.localCopy(source, found)
	if err != nil {
		r.die(ExitOK, msgNoCopy, source, err)
		return source
	}
	return dir
}

// localCopy returns the directory of the cache that holds these jars as they are now, making it when there is none.
func (r *run) localCopy(source string, paths []string) (string, error) {
	cache := r.s.Env("XDG_CACHE_HOME")
	if cache == "" {
		cache = r.s.Env("HOME") + "/.cache"
	}
	abs, err := filepath.Abs(source)
	if err != nil {
		return "", err
	}
	perHome := filepath.Join(cache, jarCache, shortHash(abs))
	jars, err := statJars(paths)
	if err != nil {
		return "", err
	}
	var key strings.Builder
	for _, j := range jars {
		fmt.Fprintf(&key, "%s\x00%d\x00%d\n", j.name, j.size, j.mtime.UnixNano())
	}
	dir := filepath.Join(perHome, shortHash(key.String()))
	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		now := time.Now()
		return dir, os.Chtimes(dir, now, now) // prune reads it as the last use
	}
	if err := os.MkdirAll(perHome, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(perHome, halfCopy+"*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	defer removeOnSignal(tmp)()
	if err := r.fill(tmp, source, perHome, jars); err != nil {
		return "", err
	}
	// Published by a rename, so a directory under its key is complete; another run may have won.
	if err := os.Rename(tmp, dir); err != nil {
		if info, statErr := os.Stat(dir); statErr != nil || !info.IsDir() {
			return "", err
		}
	}
	prune(perHome, filepath.Base(dir))
	return dir, nil
}

// fill puts the jars in dir: a link to the unchanged one of an earlier copy, else a copy of the home's.
func (r *run) fill(dir, source, perHome string, jars []homeJar) error {
	earlier, _ := filepath.Glob(perHome + "/*")
	var missing []homeJar
	var bytes int64
next:
	for _, j := range jars {
		for _, old := range earlier {
			from := filepath.Join(old, j.name)
			if !strings.HasPrefix(filepath.Base(old), halfCopy) && j.is(from) && os.Link(from, filepath.Join(dir, j.name)) == nil {
				continue next
			}
		}
		missing = append(missing, j)
		bytes += j.size
	}
	if len(missing) > 0 {
		r.die(ExitOK, msgCopyJars, len(missing), (bytes+999_999)/1_000_000, source, perHome)
	}
	return each(len(missing), func(i int) error { return copyJar(source, dir, missing[i]) })
}

// prune removes this home's other copies, and the leftovers of killed runs, once nobody has used them for a while.
func prune(perHome, keep string) {
	entries, _ := os.ReadDir(perHome)
	for _, e := range entries {
		info, err := e.Info()
		if err == nil && e.Name() != keep && time.Since(info.ModTime()) >= unusedAfter {
			os.RemoveAll(filepath.Join(perHome, e.Name()))
		}
	}
}

func shortHash(s string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(s)))[:16]
}
