package ngdeploy

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/strerror"
)

// backup archives what the deploy is about to replace, unless --no-backup (a warning says so). It runs just
// before the copy, after the build and every check, the station's included (checkStation), so a run refused
// before then leaves _backups as it was; with --no-deploy it runs after the build, before the run keeps what gradle installed. The default is
// lightweight: only this module's own rt, ux and wb jars that are deployed. --full-backup or FULL_BACKUP=1
// archives the whole modules directory. When the station already holds the built jars byte for byte nothing is
// replaced, and no archive is written (unchanged), so repeats do not purge the backup of an earlier state.
// The older ones are purged only by a deploy that went through
// (purge.go).
func (d *deploy) backup() int {
	if d.isOn(optNoBackup) {
		return proceed
	}
	if names := d.unchanged(); names != "" {
		d.say(msgBackupUnchanged, d.station, names)
		return proceed
	}
	return d.archive()
}

// checkStation refuses before the backup what the copy would refuse in the station, so that a refused run
// writes no archive. In <NIAGARA_HOME>/modules guardHome has looked already.
func (d *deploy) checkStation() int {
	if d.sameDir {
		return proceed
	}
	_, code := d.jarsToCopy()
	return code
}

// warnNoBackup prints the warning of --no-backup where the backup step stood before it moved to the copy:
// before anything is built, so a run that stops early still says it will take no backup.
func (d *deploy) warnNoBackup() int {
	if d.isOn(optNoBackup) {
		d.warn(warnBackupSkipped)
	}
	return proceed
}

// clock is the time a backup is named after; a test replaces it.
var clock = time.Now

// backupsDir is _backups in the module root (the directory of GRADLEW_PATH, where .gitignore lists it), as an
// absolute path whatever directory the deploy was run from and however GRADLEW_PATH is spelled; every line that
// names a backup prints it so.
func (d *deploy) backupsDir() string {
	root := d.moduleRoot()
	if abs, err := filepath.Abs(root); err == nil {
		root = abs
	}
	return root + "/" + backupDir
}

// backupName is <backupsDir>/<MODULE>-pre-<time>.tar.gz, or with -2, -3... before the suffix when a backup of
// the same second is already there: tar would write over it.
func (d *deploy) backupName() string {
	base := d.backupsDir() + "/" + d.module + "-pre-" + clock().Format(backupStamp)
	name := base + backupSuffix
	for n := 2; ; n++ {
		if _, err := os.Lstat(name); err != nil {
			return name
		}
		name = base + "-" + strconv.Itoa(n) + backupSuffix
	}
}

// archive writes the backup under backupsDir, under a temporary name until it is complete, so that a killed run
// leaves nothing that counts as a backup. A tar that fails is exit 20, and what it wrote is removed. The
// archive is named, and backupDir made, only once there is something to archive: a module with no jar in the
// station gets one line that says so.
//
// When the station is <NIAGARA_HOME>/modules the build has replaced its jars by then: the previous ones are the
// files aside (deployedJar), archived under their jar names, and a full backup leaves out what the build put there.
func (d *deploy) archive() int {
	from, members := dirname(d.station), []string{basename(d.station)}
	var options []string
	full, prefix := d.isOn(optFullBackup), ""
	if full {
		prefix = basename(d.station) + "/"
	}
	// tar would archive a linked modules folder as the link alone: its files are archived from behind it
	st, err := os.Lstat(strings.TrimRight(d.station, "/"))
	linked := full && err == nil && st.Mode()&fs.ModeSymlink != 0
	if linked {
		from, members, prefix = d.station, []string{"."}, "./"
	}
	if d.sameDir {
		options = d.sameDirOptions(prefix)
	}
	if linked { // S: a link's target keeps what it says
		options = append(options, "--transform=s,^\\.,"+sedReplacement(basename(d.station))+",S")
	}
	if full {
		options = append([]string{"--exclude=" + lockName}, options...)
	} else {
		from, members = d.station, nil
		for _, profile := range backupProfiles {
			jar := d.deployedJar(d.jarName(profile))
			is, err := regular(jar)
			if err != nil { // not "no such jar": without this the deploy would go on with no backup
				return d.fail(ExitBackup, msgBackupCheck, jar, strerror.Text(err))
			}
			if is {
				members = append(members, basename(jar))
			}
		}
		if len(members) == 0 {
			d.say(msgBackupNothing, d.module, d.station)
			return proceed
		}
	}
	name := d.backupName()
	if code := d.show("mkdir", "-p", d.backupsDir()); code != 0 {
		return d.fail(code, msgBackupFailed, name)
	}
	d.say(msgBackup, name)
	unfinished := name + unfinishedSuffix
	args := append(append([]string{"-czf", unfinished}, options...), "-C", from)
	if d.run(d.s.Out, io.Discard, "tar", append(args, members...)...) != 0 || rename(unfinished, name) != nil {
		d.removeUnfinished(unfinished)
		return d.fail(ExitBackup, msgBackupFailed, name)
	}
	d.say(msgBackupOK, name)
	d.sayRecords()
	d.written = name
	return proceed
}

// removeUnfinished removes what a failed tar left.
func (d *deploy) removeUnfinished(name string) {
	if err := os.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		d.warn(warnBackupLeft, name, strerror.Text(err))
	}
}
