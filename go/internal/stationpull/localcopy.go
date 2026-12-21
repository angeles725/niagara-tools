package stationpull

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/fsutil"
)

// copyHook runs after each file of a local copy is copied (a test changes the source from it).
var copyHook func(rel string)

// linkProblem says why the symlink p cannot be copied by content ("" when it leads to a regular file) and
// whether it leads to a directory.
func linkProblem(p string) (why string, isDir bool) {
	info, err := os.Stat(p)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "a file that is not there", false
	case err != nil:
		return fmt.Sprintf("a file that cannot be read (%v)", err), false
	case info.IsDir():
		return "a directory", true
	case !info.Mode().IsRegular():
		return "something that is not a regular file", false
	}
	return "", false
}

// linkLeftOut reports whether the archive leaves the link out anyway: as a directory when it leads to one, else
// as a file.
func linkLeftOut(ex Excludes, rel string, isDir bool) bool {
	if !isDir {
		return ex.Excluded(rel)
	}
	return slices.ContainsFunc(strings.Split(rel, "/"), func(part string) bool { return matchAny(ex.Dirs, part) })
}

type snapshot struct {
	size int64
	mod  time.Time
}

func (a snapshot) same(b snapshot) bool { return a.size == b.size && a.mod.Equal(b.mod) }

func snap(info fs.FileInfo) snapshot { return snapshot{info.Size(), info.ModTime()} }

// copyLocal copies the regular files under src, and those a symlink under it leads to, to dst and returns how many it copied, how many of them
// were checked and the sorted names of those that changed. A symlink that cannot be copied by content and that
// the archive does not leave out fails the copy. A file is checked unless the archive leaves it out
// (a live station keeps writing those): its size and modification time are read before and after its copy
// and once more when the whole copy is done, and the bytes copied must equal the size.
func copyLocal(src, dst string, ex Excludes) (copiedN, checked int, problems []string, err error) {
	type file struct {
		rel  string
		then snapshot
	}
	var watch []file
	changed := map[string]bool{}
	err = filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		slash := filepath.ToSlash(rel)
		switch {
		case d.Type()&fs.ModeSymlink != 0:
			if why, isDir := linkProblem(p); why != "" {
				if linkLeftOut(ex, slash, isDir) {
					return nil
				}
				return fmt.Errorf("%s is a symlink to %s: it cannot be copied by content (remove it or exclude it)", slash, why)
			}
		case !d.Type().IsRegular():
			return nil
		}
		before, err := os.Stat(p)
		if err != nil {
			return err
		}
		n, err := fsutil.CopyFile(p, target, before.Mode().Perm())
		if hook := copyHook; hook != nil {
			hook(slash)
		}
		if err != nil && !ex.Excluded(slash) {
			return err
		}
		if err != nil {
			return nil
		}
		copiedN++
		if ex.Excluded(slash) {
			return nil
		}
		checked++
		after, serr := os.Stat(p)
		if serr != nil || !snap(before).same(snap(after)) || n != before.Size() {
			changed[slash] = true
		}
		watch = append(watch, file{slash, snap(before)})
		return nil
	})
	if err != nil {
		return 0, 0, nil, err
	}
	for _, f := range watch {
		if now, serr := os.Stat(filepath.Join(src, filepath.FromSlash(f.rel))); serr != nil || !f.then.same(snap(now)) {
			changed[f.rel] = true
		}
	}
	for rel := range changed {
		problems = append(problems, "changed during the copy: "+rel)
	}
	sort.Strings(problems)
	return copiedN, checked, problems, nil
}
