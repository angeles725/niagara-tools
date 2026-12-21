package ngdeploy

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// literalPath is dir with the glob characters escaped, for a pattern built on it: unescaped, a [ ] * or ? in the
// module path would name the files of another directory.
var literalPath = strings.NewReplacer(`\`, `\\`, `[`, `\[`, `*`, `\*`, `?`, `\?`).Replace

// purgeBackups keeps the newest backups of this module, as many as KEEP_N says, and removes the older
// ones, newest first by modification time and then by name (`ls -t`). The backup just written is the
// newest whatever its time says, so it is never removed. Another module's backups are not touched. Every older backup is tried; failed names the first one that could not be listed, examined or
// removed (one that is already gone is not a failure), and err says why. The caller stops the deploy.
func (d *deploy) purgeBackups(written string) (failed string, err error) {
	name := "/" + d.module + "-pre-*" + backupSuffix
	names, err := filepath.Glob(literalPath(d.backupsDir()) + name)
	if err != nil {
		return d.backupsDir() + name, err
	}
	note := func(name string, e error) {
		if err == nil && e != nil && !errors.Is(e, fs.ErrNotExist) {
			failed, err = name, e
		}
	}
	type backup struct {
		name string
		at   int64
	}
	var backups []backup
	for _, name := range names {
		st, e := os.Stat(name)
		if note(name, e); e == nil {
			backups = append(backups, backup{name, st.ModTime().UnixNano()})
		}
	}
	sort.Slice(backups, func(i, j int) bool {
		if backups[i].name == written || backups[j].name == written {
			return backups[i].name == written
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
	return failed, err
}
