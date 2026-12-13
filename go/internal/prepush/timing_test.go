package prepush

import (
	"regexp"
	"strings"
	"testing"
	"time"
)

// stepClock makes the hook's clock advance by step on every reading, so a stage that reads it twice lasts step.
func stepClock(t *testing.T, step time.Duration) {
	t.Helper()
	saved, now := clock, time.Unix(1_700_000_000, 0)
	clock = func() time.Time { now = now.Add(step); return now }
	t.Cleanup(func() { clock = saved })
}

// #1496: a push prints `pre-push: <stage> <seconds>s` after each stage of the gate, in the gate's order, and a
// total last, so a landing script can size the timeout it gives `git push`.
func TestAPushPrintsTheSecondsOfEachStageAndATotal(t *testing.T) {
	stepClock(t, 1500*time.Millisecond)
	r := newRepo(t)
	sha := r.change("docs: notes"+noChangelog, "notes.txt", "notes\n")
	res := r.push(r.update(sha))
	res.want(t, 0)
	var got []string
	for _, ln := range strings.Split(res.guardErr, "\n") {
		if m := regexp.MustCompile(`^pre-push: (\S+) (\d+\.\d)s$`).FindStringSubmatch(ln); m != nil {
			got = append(got, m[1]+" "+m[2])
		}
	}
	want := []string{"client-guard 1.5", "citation-gate 1.5", "ci-lints 1.5", "changelog-gate 1.5", "retro-gate 1.5"}
	if len(got) != len(want)+1 || strings.Join(got[:len(want)], ",") != strings.Join(want, ",") || !strings.HasPrefix(got[len(want)], "total ") {
		t.Errorf("timing lines %q, want %q then a total:\n%s", got, want, res.guardErr)
	}
}

// A refused push still says where the time went: the stages that ran and the total; a stage that did not run
// prints nothing.
func TestARefusedPushStillPrintsTheStagesThatRan(t *testing.T) {
	stepClock(t, time.Second)
	r := newRepo(t)
	sha := ungatedKitWork(r)
	res := r.push(r.update(sha))
	res.want(t, 1, ungated)
	for _, part := range []string{"pre-push: retro-gate 1.0s\n", "pre-push: refused ", "pre-push: total "} {
		if !strings.Contains(res.guardErr, part) {
			t.Errorf("stderr misses %q:\n%s", part, res.guardErr)
		}
	}
	if strings.LastIndex(res.guardErr, "pre-push: total") < strings.Index(res.guardErr, "pre-push: refused") {
		t.Errorf("the total comes before the refusal line:\n%s", res.guardErr)
	}
}
