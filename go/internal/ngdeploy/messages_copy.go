package ngdeploy

// The lines about a modules directory whose jars are replaced all or none: the copy into the station, and
// the jars of the module in <NIAGARA_HOME>/modules while the build and the checks run (home.go). A site says
// how a line names the directory.
const (
	msgCopyOK = "copy ok"
	// msgCopyFailed takes the jar that could not be staged or renamed (with the reason after ": " when cp did
	// not print one) and what the station holds now: one of the outcomes below.
	msgCopyFailed = "copy failed for %s; %s"
	// The outcomes take the holder of a site and what its jars are compared with.
	outcomeUnchanged = "nothing was replaced: %s holds the jars it held before %s"
	outcomeUndone    = "what was already replaced was put back: %s holds the jars it held before %s"
	// msgCopyInterrupted takes SIGINT, SIGTERM or SIGHUP and the same outcomes; the exit code is 128 + the signal.
	msgCopyInterrupted = "copy interrupted (%s); %s"
	// hintHeldOpen follows, indented, a jar that could not be replaced or moved with EBUSY or ETXTBSY, or with
	// EACCES or EPERM in a directory this user may write (the Windows sharing violation on a WSL mount).
	hintHeldOpen = "a running station or Workbench of that installation holds its module jars open: stop it first (on Windows the station is a service or station.exe: stop the service or end the process, and close Workbench), then run again"
	// hintNoPermission follows, indented, EACCES or EPERM in a directory (its argument) this user may not write.
	hintNoPermission = "%s does not let this user create, rename or remove files (no write permission): fix its permissions or ownership, then run again; a running station is not the cause"
	// msgProbeRefused takes the jar, the station directory and why it could not be moved before the build.
	msgProbeRefused = "copy refused: %s in %s cannot be moved (%s); nothing was built or copied"
	// msgProbeStuck takes the jar, its probe name, why it could not be moved back, then the two again.
	msgProbeStuck = "copy refused: %s was moved to %s to test it and could not be moved back (%s): rename %s back to %s before the station restarts; nothing was built or copied"
	// msgProbeNotOurs takes the probe name, what it is (kindOf) and the jar.
	msgProbeNotOurs = "copy refused: %s is %s, not a jar a run left while it tested %s: move it out of the station and deploy again; nothing was built or copied"
	// msgProbeStale takes the probe file and the jar beside it; msgProbeStaleFix the jar, the probe file, the
	// probe file, the jar.
	msgProbeStale    = "copy refused: %s, left by a run that was killed while it tested the jar, is there beside %s; nothing was built or copied"
	msgProbeStaleFix = "compare %s and %s: when they hold the same bytes delete %s; otherwise keep the one the station should load as %s and delete the other; then deploy again"
	// noticeProbeRestored takes the probe file a killed run left with no jar beside it, and the jar.
	noticeProbeRestored = "NOTICE: %s, left by a run that was killed while it tested the jar, was moved back to %s"
	// whyNotAJar takes the holder of a site and what it holds under the name of a jar (the kinds below).
	whyNotAJar     = "%s holds %s under that name, not a jar file"
	kindDirectory  = "a directory"
	kindOther      = "something that is not a regular file"
	kindLinkTo     = "a symbolic link to "
	kindDangling   = "a symbolic link to nothing"
	kindUnreadable = "something that cannot be examined"
	// outcomeMixed takes the holder, what its jars are compared with and the state of each jar (below),
	// joined by ", "; mixedPutBack follows it when a state names a file aside, and takes the suffix of those
	// files and by when they must be back.
	outcomeMixed  = "%s does NOT hold the jars it held before %s: %s"
	mixedPutBack  = "; put each named %s file back under its jar name %s"
	stateNew      = "%s is the NEW jar and the previous one is in %s (%s)" // the jar, the file aside, why it was not moved back
	stateMissing  = "%s is MISSING and the previous one is in %s (%s)"
	stateExtra    = "%s, which %s did not have, could not be removed (%s): remove it %s" // the jar, the holder, why, by when
	statePrevious = "%s is the previous jar"
	// warnAsideLeft takes the file aside that a finished copy could not remove, and why.
	warnAsideLeft = "WARN the jars are copied, but the previous jar %s could not be removed (%s): delete it, the next deploy refuses while it is in the station"
	// msgAsideFound takes the station directory; one state line per jar and the ways out follow it,
	// indented. The states take the jar, its file aside and the suffix; the ways out the suffix twice.
	msgAsideFound     = "copy refused: a deploy that did not finish left previous jars aside in %s; nothing was copied or changed"
	stateAsideWithJar = "%s present, %s present: the jar may be the new one of that deploy; the %s file is the previous jar"
	stateAsideNoJar   = "%s missing, %s present: the %s file is the previous jar"
	msgAsideWaysOut   = "to put the previous jars back, rename each %s file over its jar; to keep what is there, delete the %s files; then deploy again"
	indent            = "  "
)

// site is a modules directory whose jars are replaced all or none, as the lines about it name it.
type site struct {
	holder string // what holds the jars
	since  string // what its jars are compared with
	before string // by when a jar left in the wrong state must be put right
}

// stationSite is STATION_MODULES_DIR during the copy.
var stationSite = site{holder: "the station", since: "the deploy", before: "before the station restarts"}
