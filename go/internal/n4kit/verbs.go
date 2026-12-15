package n4kit

import (
	"os"
	"path/filepath"
)

// ExitUnavailable is n4kit's own exit code for a verb that has no command yet (sysexits EX_UNAVAILABLE).
const ExitUnavailable = 69

// verb is one entry of the dispatcher: the tool it runs and what it is for.
type verb struct {
	name    string
	summary string
	// candidates are the tool paths to try, relative to the repository root (the parent of the kit root); the
	// first that exists runs. Empty: the verb has no command yet and says issue.
	candidates []string
	issue      string
}

const toolbelt = "build-n4-module-kit/toolbelt/"

// verbs are the tool verbs, in help order.
var verbs = []verb{
	{"new", "scaffold a module skeleton", []string{toolbelt + "scaffold-module.sh"}, ""},
	{"build", "build a module (preflight, gradle, verify gate, report)", []string{toolbelt + "build.sh"}, ""},
	{"deploy", "build, back up and copy a module to a station", []string{"scripts/ng-deploy.sh"}, ""},
	{"lint", "the aggregated conformance report of a module", []string{toolbelt + "report-module.sh"}, ""},
	{"state", "the kit's generated state (build-state, retro-index, lint-index)", []string{toolbelt + "kit-state.sh"}, ""},
	{"doctor", "check the developer environment", []string{"scripts/doctor.sh", toolbelt + "doctor.sh"}, "#1552"},
	{"verify", "read-only live check of a deployed module on a station", []string{toolbelt + "verify-live.sh"}, ""},
}

func findVerb(name string) (verb, bool) {
	for _, v := range verbs {
		if v.name == name {
			return v, true
		}
	}
	return verb{}, false
}

// toolName is the file name of the tool behind verb in the exit-code table.
func toolName(name string) string {
	v, ok := findVerb(name)
	if !ok || len(v.candidates) == 0 {
		return "n4kit"
	}
	return filepath.Base(v.candidates[0])
}

// resolve returns the tool path of v under repo, and whether one exists.
func (v verb) resolve(repo string) (string, bool) {
	for _, c := range v.candidates {
		p := filepath.Join(repo, c)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, true
		}
	}
	return filepath.Join(repo, firstOr(v.candidates)), false
}

func firstOr(c []string) string {
	if len(c) == 0 {
		return ""
	}
	return c[0]
}
