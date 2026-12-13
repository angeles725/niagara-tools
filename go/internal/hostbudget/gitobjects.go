package hostbudget

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// The empty-loose-object row of --git (#1495): after a `git add` on a full or interrupted disk, loose objects can be
// empty files, and git then fails later (`error: object file … is empty`, `fatal: loose object … is corrupt`) at
// commit, push or in the pre-push hook, far from the cause.

// gitNamed is how many empty files the row names; the count is always exact.
const gitNamed = 5

const gitWayOut = "way out: delete the named empty objects, run git fsck, re-add the files from the work tree"

// ResolveGitObjects is the objects directory of the repository dir names: a work tree (its .git directory), a
// linked worktree (its .git file points at a git dir whose commondir holds the objects) or a git directory.
func ResolveGitObjects(dir string) (string, error) {
	gitDir := filepath.Join(dir, ".git")
	st, err := os.Stat(gitDir)
	switch {
	case err == nil && st.Mode().IsRegular():
		b, err := os.ReadFile(gitDir)
		target, ok := strings.CutPrefix(strings.TrimSpace(string(b)), "gitdir:")
		if err != nil || !ok {
			return "", fmt.Errorf("%s is not a git work tree: %s is unreadable or has no \"gitdir:\" line", dir, gitDir)
		}
		gitDir = strings.TrimSpace(target)
		if !filepath.IsAbs(gitDir) {
			gitDir = filepath.Join(dir, gitDir)
		}
		if common, err := os.ReadFile(filepath.Join(gitDir, "commondir")); err == nil {
			if c := strings.TrimSpace(string(common)); filepath.IsAbs(c) {
				gitDir = c
			} else {
				gitDir = filepath.Join(gitDir, c)
			}
		}
	case err == nil && st.IsDir():
	default:
		gitDir = dir // a git directory itself
	}
	objects := filepath.Join(gitDir, "objects")
	if st, err := os.Stat(objects); err != nil || !st.IsDir() {
		return "", fmt.Errorf("%s is not a git repository: no %s", dir, objects)
	}
	return objects, nil
}

// gitObjectsRow counts the zero-byte files under the objects directory: PASS at none, FAIL at one or more with the
// first gitNamed named and the way out; WARN when the directory cannot be fully read (the count is a floor).
func gitObjectsRow(objects string) Row {
	var empty []string
	var walkErr error
	err := filepath.WalkDir(objects, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			walkErr = err
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() {
			if info, err := d.Info(); err != nil {
				walkErr = err
			} else if info.Size() == 0 {
				empty = append(empty, path)
			}
		}
		return nil
	})
	if err != nil {
		walkErr = err
	}
	n := fmt.Sprint(len(empty))
	switch {
	case len(empty) > 0:
		shown := empty[:min(len(empty), gitNamed)]
		list := strings.Join(shown, ", ")
		if more := len(empty) - len(shown); more > 0 {
			list += fmt.Sprintf(" (+%d more)", more)
		}
		return Row{Fail, "git-objects", n, "0", "(empty: " + list + "; " + gitWayOut + ")"}
	case walkErr != nil && !errors.Is(walkErr, fs.ErrNotExist):
		return Row{Warn, "git-objects", n, "0", "(" + objects + " could not be fully read: " + walkErr.Error() + ")"}
	}
	return Row{Pass, "git-objects", n, "0", ""}
}
