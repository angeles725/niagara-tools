package ngdeploy

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/strerror"
)

// literalPath is dir with the glob characters escaped, for a pattern built on it: unescaped, a [ ] * or ? in the
// module path would name the files of another directory.
var literalPath = strings.NewReplacer(`\`, `\\`, `[`, `\[`, `*`, `\*`, `?`, `\?`).Replace

// purge is the last phase: only a deploy that went through removes old backups, and only one that wrote a
// backup. It keeps the newest of this module, as many as KEEP_N says, newest first by modification time and
// then by name (`ls -t`). The backup just written is the newest whatever its time says, so it is never
// removed. Another module's backups are not touched. Every older backup is tried; one that cannot be listed,
// examined or removed is a warning (one that is already gone is not), and the run still ends as it would.
func (d *deploy) purge() int {
	if d.written == "" {
		return proceed
	}
	note := func(name string, err error) {
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			d.warn(warnPurgeFailed, name, strerror.Text(err))
		}
	}
	pattern := "/" + d.module + "-pre-*" + backupSuffix
	names, err := filepath.Glob(literalPath(d.backupsDir()) + pattern)
	note(d.backupsDir()+pattern, err)
	type backup struct {
		name string
		at   int64
	}
	var backups []backup
	for _, name := range names {
		st, err := os.Stat(name)
		if note(name, err); err == nil {
			backups = append(backups, backup{name, st.ModTime().UnixNano()})
		}
	}
	sort.Slice(backups, func(i, j int) bool {
		if backups[i].name == d.written || backups[j].name == d.written {
			return backups[i].name == d.written
		}
		if backups[i].at != backups[j].at {
			return backups[i].at > backups[j].at
		}
		return backups[i].name < backups[j].name
	})
	for i, b := range backups {
		if i >= d.keep() {
			note(b.name, os.Remove(b.name))
		}
	}
	return proceed
}
