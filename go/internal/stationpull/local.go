package stationpull

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// copyHook runs after each file of a local copy is copied (a test changes the source from it).
var copyHook func(rel string)

// pullLocal is `--local DIR` (issue #1183): the station directory of a station the platform daemon does
// not manage is copied straight from the disk, then zipped without the same exclusions as the daemon
// route. There is no CRC listing to check; instead a file that changes while it is copied (size or
// modification time, so a config.bog mid-write) fails the run: save the station first (n4_save_station).
func pullLocal(o options, s cli.Stdio) int {
	switch {
	case o.daemon:
		return bad(s, "--local takes no --station, --env or --home")
	case o.dest == "":
		return bad(s, "--dest is required")
	}
	if err := o.ex.Validate(); err != nil {
		return bad(s, "bad exclude pattern: "+err.Error())
	}
	src, err := filepath.Abs(o.local)
	if err == nil {
		err = checkStationDir(src)
	}
	if err != nil {
		return bad(s, "--local: "+err.Error())
	}
	o.station = filepath.Base(src)
	if !stationName.MatchString(o.station) || strings.Trim(o.station, ".") == "" {
		return bad(s, "the station directory name must match ^[A-Za-z0-9_.-]+$")
	}
	dest, err := filepath.Abs(o.dest)
	if err == nil {
		err = checkDest(dest)
	}
	if err == nil && within(src, dest) {
		err = fmt.Errorf("%s is inside the station directory", dest)
	}
	if err != nil {
		return bad(s, "--dest: "+err.Error())
	}
	root := filepath.Join(dest, "station")
	if o.dry {
		fmt.Fprintln(s.Out, "station-pull: dry run, nothing done")
		fmt.Fprintf(s.Out, "local copy %s %s\n", src, root)
		fmt.Fprintf(s.Out, "zip %s %s\n", root, filepath.Join(dest, o.station+"-<UTC stamp>.zip"))
		return 0
	}
	fail := func(format string, a ...any) int {
		fmt.Fprintf(s.Err, "station-pull: "+format+"\n", a...)
		return 1
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return fail("%v", err)
	}
	copiedN, checked, problems, err := copyLocal(src, root, o.ex)
	if err != nil {
		return fail("cannot copy %s: %v", src, err)
	}
	if len(problems) > 0 {
		return fail("%d files changed during the copy (save the station and run again):\n  %s",
			len(problems), strings.Join(problems, "\n  "))
	}
	line, err := archiveLine(root, dest, o.station, o.ex, copiedN, checked, 0)
	if err != nil {
		return fail("%v", err)
	}
	fmt.Fprintln(s.Out, line)
	return 0
}

// checkStationDir accepts a directory that holds a config.bog.
func checkStationDir(dir string) error {
	info, err := os.Stat(dir)
	switch {
	case err != nil:
		return err
	case !info.IsDir():
		return fmt.Errorf("%s is not a directory", dir)
	}
	if bog, err := os.Stat(filepath.Join(dir, "config.bog")); err != nil || !bog.Mode().IsRegular() {
		return fmt.Errorf("%s has no config.bog: not a station directory", dir)
	}
	return nil
}

// within reports whether path is dir or lies under it.
func within(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

type snapshot struct {
	size int64
	mod  time.Time
}

func (a snapshot) same(b snapshot) bool { return a.size == b.size && a.mod.Equal(b.mod) }

func snap(info fs.FileInfo) snapshot { return snapshot{info.Size(), info.ModTime()} }

// copyLocal copies the regular files under src to dst and returns how many it copied, how many of them
// were checked and the sorted names of those that changed. A file is checked unless the archive leaves it out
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
		if !d.Type().IsRegular() {
			return nil
		}
		slash := filepath.ToSlash(rel)
		before, err := os.Stat(p)
		if err != nil {
			return err
		}
		n, err := copyFile(p, target, before.Mode().Perm())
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

func copyFile(src, dst string, perm fs.FileMode) (int64, error) {
	in, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm|0o600)
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return n, err
}
