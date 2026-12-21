package citeresolve

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// files caches file contents and directory listings for the run.
type files struct {
	text map[string][]string
	errs map[string]error
	dirs map[string][]string
	idx  map[string]map[string][]string
}

func newFiles() *files {
	return &files{text: map[string][]string{}, errs: map[string]error{}, dirs: map[string][]string{}}
}

// lines returns the lines of the file at path (cached).
func (f *files) lines(path string) ([]string, error) {
	if l, ok := f.text[path]; ok {
		return l, f.errs[path]
	}
	b, err := os.ReadFile(path)
	var l []string
	if err == nil {
		l = strings.Split(strings.TrimSuffix(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n"), "\n")
	}
	f.text[path], f.errs[path] = l, err
	return l, err
}

// kind stats path: "" when absent, "dir" or "file"; err only when it cannot be told (not ENOENT).
func kind(path string) (string, error) {
	st, err := os.Stat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist) || errors.Is(err, os.ErrInvalid):
		return "", nil
	case errors.Is(err, syscall.ENOTDIR):
		return "", nil
	case err != nil:
		return "", err
	case st.IsDir():
		return "dir", nil
	}
	return "file", nil
}

// names lists dir (cached); a missing dir is empty.
func (f *files) names(dir string) ([]string, error) {
	if n, ok := f.dirs[dir]; ok {
		return n, nil
	}
	ents, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR) {
		return nil, err
	}
	var n []string
	for _, e := range ents {
		n = append(n, e.Name())
	}
	f.dirs[dir] = n
	return n, nil
}

// index maps each base name below dir to its paths, in walk order, entering no directory named in skip, no other
// tree root and nothing Git ignores there (cached; a missing dir is empty).
func (f *files) index(dir string, skip, roots map[string]bool) (map[string][]string, error) {
	if f.idx == nil {
		f.idx = map[string]map[string][]string{}
	}
	if m, ok := f.idx[dir]; ok {
		return m, nil
	}
	m := map[string][]string{}
	if k, err := kind(dir); err != nil || k != "dir" {
		f.idx[dir] = m
		return m, err
	}
	ignored := gitIgnored(dir)
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && path != dir && (skip[d.Name()] || roots[path] || ignored[path]) {
			return filepath.SkipDir
		}
		if !d.IsDir() && !ignored[path] {
			m[d.Name()] = append(m[d.Name()], path)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("cannot list every file under %s: %w", dir, err)
	}
	f.idx[dir] = m
	return m, nil
}

// gitIgnored holds the files and whole directories below dir that Git ignores: local copies no commit holds. It is
// empty outside a checkout. The GIT_* variables a hook sets name another directory's repository, so they are dropped.
func gitIgnored(dir string) map[string]bool {
	m := map[string]bool{}
	cmd := exec.Command("git", "-C", dir, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory")
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, "GIT_") {
			cmd.Env = append(cmd.Env, v)
		}
	}
	out, err := cmd.Output()
	if err != nil {
		return m
	}
	for _, p := range strings.Split(string(out), "\x00") {
		if p != "" {
			m[filepath.Join(dir, p)] = true
		}
	}
	return m
}
