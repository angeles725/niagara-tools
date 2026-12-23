package buildmodule

// The warning for a part that a build without --profiles leaves out (#1745; profiles.go).
const (
	// msgPartNotBuilt takes the part, the reason and the --profiles list that would build it.
	msgPartNotBuilt = "build.sh: WARN — part %s not built (%s); pass --profiles %s to build it"
	whyNoSources    = "no .java, .js or .html under src/"
	whyNotDetected  = "auto-detection tries rt, ux, wb and doc only"
)
