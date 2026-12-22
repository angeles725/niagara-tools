package ngdeploy

import (
	"os/exec"
	"strings"
)

// checkPrograms refuses a run that would execute a program PATH does not have, before the run locks or writes
// anything. Without it a missing unzip read as an unreadable vendorVersion (exit 52) and a missing tar as a
// failed backup, both after the build. Only what this run executes is asked for: unzip reads the built jars
// unless --no-deploy, which ends the run first, and tar writes the backup when there is one to write.
func (d *deploy) checkPrograms() int {
	var missing []string
	need := func(name string) {
		if _, err := exec.LookPath(name); err != nil {
			missing = append(missing, name)
		}
	}
	if d.needsArchive() {
		need("tar")
	}
	if !d.isOn(optNoDeploy) {
		need("unzip")
	}
	if len(missing) > 0 {
		return d.fail(ExitEnv, msgMissingProgram, strings.Join(missing, ", "))
	}
	return proceed
}

// needsArchive reports whether backup has something to archive: the station's modules directory with
// --full-backup, else a jar of this module in it. A jar that cannot be examined is left to backup.
func (d *deploy) needsArchive() bool {
	if d.isOn(optNoBackup) {
		return false
	}
	if d.isOn(optFullBackup) {
		return true
	}
	for _, profile := range backupProfiles {
		if is, err := regular(d.station + "/" + d.jarName(profile)); err == nil && is {
			return true
		}
	}
	return false
}
