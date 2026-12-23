package stationpull

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/orientguard"
)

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
	real, err := filepath.EvalSymlinks(src) // a station directory that is a link is walked where it leads
	if err != nil {
		return bad(s, "--local: "+err.Error())
	}
	if !stationName.MatchString(o.station) || strings.Trim(o.station, ".") == "" {
		return bad(s, "the station directory name must match ^[A-Za-z0-9_.-]+$")
	}
	dest, err := filepath.Abs(o.dest)
	if err == nil {
		err = checkDest(dest)
	}
	if err == nil {
		resolved, ok := orientguard.Reachable(dest, "/") // dest is absolute: the cwd is not used
		if within(src, dest) || ok && within(real, resolved) {
			err = fmt.Errorf("%s is inside the station directory", dest)
		}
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
	copiedN, checked, problems, err := copyLocal(real, root, o.ex)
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
