package ngdeploy

import (
	"regexp"
	"strings"
)

// The opt-in post-deploy step (issue #1573): --verify-live NAME=URL runs toolbelt/verify-live.sh, which asks the
// station, read-only, whether it runs the module that was just copied, and writes the receipt into the module's
// BUILD-STATE.md. Without the flag nothing here runs and nothing about a deploy changes.
const (
	verifyLivePath = "/../build-n4-module-kit/toolbelt/verify-live.sh"

	msgVerifyLiveValue  = "--verify-live wants NAME=URL (NAME: letters, digits and underscores), got: %s"
	msgVerifyLiveRun    = "verify-live: running for %s on %s"
	msgVerifyLiveOK     = "verify-live ok"
	msgVerifyLiveFailed = "verify-live exited %d after a deploy that went through: the jars are in the station. " +
		"A station that has not restarted still runs the old Java classes: restart it, then run again: %s"
)

var (
	liveStation = regexp.MustCompile(`^[A-Za-z0-9_]+$`)
	shellSafe   = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]+$`)
)

// checkVerifyLive refuses a --verify-live value that is not NAME=URL, before anything runs.
func (d *deploy) checkVerifyLive() int {
	value := d.raw[optVerifyLive]
	if value == "" {
		return proceed
	}
	name, url, ok := strings.Cut(value, "=")
	if !ok || !liveStation.MatchString(name) || url == "" || strings.ContainsAny(url, " \t") {
		return d.fail(ExitEnv, msgVerifyLiveValue, value)
	}
	return proceed
}

// verifyLiveArgs are the arguments of the tool: the module, the station, the jars the mode built (their module.xml is
// the expected version and types), the record the receipt goes into (--build-state, else the module root's own
// BUILD-STATE.md, never the kit's), then VERIFY_LIVE_SPEC and the words of VERIFY_LIVE_ARGS.
func (d *deploy) verifyLiveArgs() []string {
	args := []string{"--module", d.module, "--station", d.raw[optVerifyLive]}
	for _, jar := range d.builtJars() {
		args = append(args, "--jar", jar)
	}
	if d.buildState != "" {
		args = append(args, buildStateFlag, d.buildState)
	} else {
		args = append(args, "--module-root", d.moduleRoot())
	}
	if spec := d.raw[optVerifyLiveSpec]; spec != "" {
		args = append(args, "--spec", spec)
	}
	return append(args, strings.Fields(d.raw[optVerifyLiveArgs])...)
}

// verifyLive is the last phase: for a deploy that copied the jars it runs the tool, whose own lines go to this run's
// streams. A tool that does not pass is exit 56 after the closing lines (the deploy itself went through).
func (d *deploy) verifyLive() int {
	if d.raw[optVerifyLive] == "" || !d.copied {
		return proceed
	}
	tool, args := d.raw[optVerifyLiveBin], d.verifyLiveArgs()
	d.say(msgVerifyLiveRun, d.module, d.raw[optVerifyLive])
	if status := d.run(d.s.Out, d.s.Err, tool, args...); status != 0 {
		return d.fail(ExitVerifyLive, msgVerifyLiveFailed, status, shellWords(append([]string{tool}, args...)))
	}
	d.say(msgVerifyLiveOK)
	return proceed
}

// shellWords joins words into a line a shell reads back as the same words.
func shellWords(words []string) string {
	for i, w := range words {
		if !shellSafe.MatchString(w) {
			words[i] = "'" + strings.ReplaceAll(w, "'", `'\''`) + "'"
		}
	}
	return strings.Join(words, " ")
}
