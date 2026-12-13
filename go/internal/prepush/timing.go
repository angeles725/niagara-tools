package prepush

import "time"

// The seconds of each stage of the gate (#1496). A push takes about two minutes on the host that reported it, and a
// first push in a worktree also builds go/bin/pre-push and the tools it calls; a landing script that gives
// `git push` a shorter timeout kills the hook mid-run and cannot tell whether the ref was pushed. Each stage prints
// `pre-push: <stage> <seconds>s` to stderr when it ends, and the run ends with `pre-push: total <seconds>s`.

// clock is the time source of the stage lines; a test replaces it.
var clock = time.Now

// The stages, as the lines name them, in gate order.
const (
	stageClientGuard = "client-guard"
	stageCitation    = "citation-gate"
	stageCILints     = "ci-lints"
	stageChangelog   = "changelog-gate"
	stageRetro       = "retro-gate"
)

// timed runs one stage and prints its seconds, whatever its status.
func (h hook) timed(stage string, run func() int) int {
	start := clock()
	rc := run()
	printf(h.s.Err, msgStageSeconds, stage, clock().Sub(start).Seconds())
	return rc
}
