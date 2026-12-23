package ngdeploy

import (
	"errors"
	"io/fs"
	"os"
	"strings"
)

// sayRecords prints, after "backup ok", what the two records of a deploy held before it replaces them: the
// commit of .last-deploy-sha in the working directory, and, with --target and a mode that has the -rt jar, the
// line of the target and module in <module root>/.deploy-targets. The backup holds the jars only; these are what
// a rollback of the jars puts back beside them (usage.txt § Backups). A record that is not there, or a
// .last-deploy-sha that is not a full commit name, is not said, and a run that deploys nothing replaces none.
func (d *deploy) sayRecords() {
	if d.isOn(optNoDeploy) {
		return
	}
	var added []string
	for _, profile := range profilesOf[d.raw[optMode]] {
		if _, err := os.Lstat(d.deployedJar(d.jarName(profile))); errors.Is(err, fs.ErrNotExist) {
			added = append(added, d.jarName(profile))
		}
	}
	if added != nil {
		d.say(msgBackupRecordAdded, d.station, strings.Join(added, " "))
	}
	if data, err := os.ReadFile(recordPath()); err == nil {
		if sha := strings.TrimSpace(string(data)); objectName.MatchString(sha) {
			d.say(msgBackupRecordSHA, sha, sha)
		}
	}
	target := d.raw[optTarget]
	if target == "" || !d.hasProfile("rt") {
		return
	}
	path := d.moduleRoot() + "/" + deployTargetsFile
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		if namesPair(line, target, d.module) {
			d.say(msgBackupRecordLine, path, strings.TrimSpace(line), target, target, d.module)
			return
		}
	}
}
