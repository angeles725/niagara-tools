package reportmodule

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/modjar"
)

// The folder a READY jar is delivered to (#1485): the modules/ of the one installation it was compiled for, and
// nowhere else (no per-build folder; build/libs is gradle's scratch output).

// stationModulesEnv is the variable ng-deploy.sh reads for the station's modules directory.
const stationModulesEnv = "STATION_MODULES_DIR"

// installFolder is the folder to install into and, when no source names it, the note saying why not: the
// installation a mirror compile home was made from (the marker's source=, plus /modules), else
// STATION_MODULES_DIR, else a real compile home's own modules/. Nothing is guessed beyond that.
func installFolder(home string, environ []string) (folder, note string) {
	if home != "" && modjar.IsMirror(home) {
		if src := modjar.MirrorSource(home); src != "" {
			return strings.TrimRight(src, "/") + "/modules", ""
		}
	}
	for _, kv := range environ {
		if v, ok := strings.CutPrefix(kv, stationModulesEnv+"="); ok && v != "" {
			return strings.TrimRight(v, "/"), ""
		}
	}
	switch {
	case home == "":
		return "", "no --niagara-home and no " + stationModulesEnv + ": name the modules/ of the target installation"
	case modjar.IsMirror(home):
		return "", home + " is a mirror whose marker names no source= and no " + stationModulesEnv + " is set"
	}
	return strings.TrimRight(home, "/") + "/modules", ""
}

// installLine is the last line of a ready jar's text report.
func (j *readyJar) installLine() string {
	if j.InstallInto != "" {
		return "install into: " + j.InstallInto
	}
	return "install into: unknown (" + j.InstallNote + ")"
}
