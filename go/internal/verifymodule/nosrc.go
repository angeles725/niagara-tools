package verifymodule

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// noSrcRow is the one SKIP row of the checks a jar skipped because --src was not given (#1490): the bash
// tool printed a "no --src" row per check and ended "ALL PASS", which read as a full pass. The row names
// them in the order they ran; a jar with none noted (--src given) prints nothing.
func (r *run) noSrcRow() {
	if len(r.noSrc) == 0 {
		return
	}
	r.row("SKIP", "src-checks", fmt.Sprintf("--src not given: %d checks not run (%s)", len(r.noSrc), strings.Join(r.noSrc, ", ")))
	r.noSrc = nil
}

// layoutHint names the layout --src expects the first time a profile dir is missing: <src>/<jar basename>/src,
// so a --src that points one level too high (a gradle root) or too low is not a silent run of SKIP rows.
// It goes to stderr, once per run, and changes no verdict.
func (r *run) layoutHint(pd string) {
	if r.hinted {
		return
	}
	if _, stale, declared := r.emptyDecl(); declared && stale == "" && lint.IsDir(pd) {
		return // a declared empty part has no src/ (#1744)
	}
	r.hinted = true
	fmt.Fprintf(r.s.Err, "verify-module: --src %s has no %s/src: expected <src>/<jar basename>/src, "+
		"where <src> is the dir that holds the profile dirs, not a gradle root\n", r.src, pd)
}

// srcOrSkip is the opening of every --src check: the jar's profile dir <src>/<jar basename>, or the
// check noted for the one "src-checks" SKIP row of the jar (ok false; see noSrcRow).
func (r *run) srcOrSkip(check string) (pd string, ok bool) {
	if r.src == "" {
		r.noSrc = append(r.noSrc, check)
		return "", false
	}
	return r.src + "/" + basename(r.jar.path, ".jar"), true
}

// srcDirOrSkip is srcOrSkip, then the "no <pd>/src" SKIP row when that is not a directory.
func (r *run) srcDirOrSkip(check string) (string, bool) {
	pd, ok := r.srcOrSkip(check)
	if ok && !lint.IsDir(pd+"/src") {
		r.layoutHint(pd)
		r.row("SKIP", check, "no "+pd+"/src")
		return "", false
	}
	return pd, ok
}
