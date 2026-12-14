package prepush

import "testing"

func TestBehaviourChangeWithNoChangelogEntryRefuses(t *testing.T) {
	r := newRepo(t)
	// the retro trailer alone is not enough: the changelog gate runs before the retro exits
	sha := r.change("feat: change x"+trivial, "go/x.go", "package x\n")
	res := r.push(r.update(sha))
	res.want(t, 1, "changelog-gate: kit behaviour changed with no CHANGELOG entry:", "  go/x.go",
		"pre-push: refused refs/heads/x -> refs/heads/x (exit 1)")
}

func TestChangelogFragmentPassesAndTheGateReportsOnStdout(t *testing.T) {
	r := newRepo(t)
	sha := r.change("feat: change x"+trivial, "go/x.go", "package x\n",
		"changelog.d/2026-10-25-change-x.md", "### Changed — x\n\n- x changed\n")
	res := r.push(r.update(sha))
	res.want(t, 0)
	if want := "changelog-gate: PASS — fragment changelog.d/2026-10-25-change-x.md\n"; res.out != want {
		t.Errorf("stdout %q, want %q", res.out, want)
	}
}

func TestMalformedChangelogTrailerRefusesEvenADocsOnlyRange(t *testing.T) {
	r := newRepo(t)
	sha := r.change("docs: notes\n\nChangelog: nothing to say", "notes.txt", "notes\n")
	r.push(r.update(sha)).want(t, 1, "malformed changelog fragment or trailer in range")
}

// The changelog gate reads the whole branch (its merge base with origin/main to the pushed commit), not the
// remote→local delta: a force-push delta can hold a behaviour change whose fragment sits in an earlier,
// already pushed commit of the same branch. [ev: issue #1532]

const fragmentText = "### Changed — x\n\n- x changed\n"

func TestForcePushThatRewritesACommitCarryingAFragmentPasses(t *testing.T) {
	r := newRepo(t)
	old := r.change("feat: change x"+trivial, "go/x.go", "package x // v1\n", "changelog.d/2026-10-25-change-x.md", fragmentText)
	r.run("reset", "-q", "--hard", r.base)
	rewritten := r.change("feat: change x"+trivial, "go/x.go", "package x // v2\n", "changelog.d/2026-10-25-change-x.md", fragmentText)
	res := r.push("refs/heads/x " + rewritten + " refs/heads/x " + old)
	res.want(t, 0)
	if want := "changelog-gate: PASS — fragment changelog.d/2026-10-25-change-x.md\n"; res.out != want {
		t.Errorf("stdout %q, want %q", res.out, want)
	}
}

func TestFixupOfAScriptFoldedIntoACommitWithAFragmentPasses(t *testing.T) {
	r := newRepo(t)
	first := r.change("feat: change x"+trivial, "go/x.go", "package x\n", "changelog.d/2026-10-25-change-x.md", fragmentText)
	fix := r.change("fixup! feat: change x"+trivial, "scripts/y.sh", "#!/bin/sh\n")
	r.push("refs/heads/x "+fix+" refs/heads/x "+first).want(t, 0)
}

func TestBranchWithABehaviourCommitLackingAnyEntryRefusesEvenWhenTheDeltaIsDocsOnly(t *testing.T) {
	r := newRepo(t)
	r.change("feat: change x"+trivial, "go/x.go", "package x\n")
	pushed := r.run("rev-parse", "HEAD")
	docs := r.change("docs: notes"+trivial, "notes.txt", "notes\n")
	res := r.push("refs/heads/x " + docs + " refs/heads/x " + pushed)
	res.want(t, 1, "changelog-gate: kit behaviour changed with no CHANGELOG entry:", "  go/x.go")
}

func TestChangelogGateFallsBackToThePushedRangeWithoutOriginMain(t *testing.T) {
	r := newRepo(t)
	r.run("update-ref", "-d", "refs/remotes/origin/main")
	sha := r.change("feat: change x"+trivial, "go/x.go", "package x\n")
	r.push(r.update(sha)).want(t, 1, "changelog-gate: kit behaviour changed with no CHANGELOG entry:")
}
