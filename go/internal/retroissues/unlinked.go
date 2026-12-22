package retroissues

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Offline modes: nothing here calls gh or reads the client denylist, so CI can run them.

var statusHeader = regexp.MustCompile(`^<!--\s*review-status:\s*([A-Za-z-]*)`)

// reviewStatus is the first word of the review-status header (lines 1-5 of a retro), "" when there is none.
func reviewStatus(text string) string {
	for i, l := range strings.Split(text, "\n") {
		if i >= 5 {
			break
		}
		if m := statusHeader.FindStringSubmatch(strings.TrimSpace(l)); m != nil {
			return m[1]
		}
	}
	return ""
}

// retrosToCheck lists the retros `all` checks, under <kitRoot>/retros and the sibling mcp-n4-kit/retros: the pending
// ones, whole, and the folded ones, which collect reduces to their open-marked rows (OPEN, DEFERRED, PARTLY APPLIED).
func retrosToCheck(kitRoot string) ([]string, error) {
	var out []string
	for i, d := range kitRetroDirs(kitRoot) {
		entries, err := os.ReadDir(d.dir)            // not Glob: it reads a folder it cannot list as empty
		if i > 0 && errors.Is(err, fs.ErrNotExist) { // a kit without the sibling mcp-n4-kit
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			f := filepath.Join(d.dir, e.Name())
			if !strings.HasSuffix(f, ".md") || e.Name() == "INDEX.md" {
				continue
			}
			b, err := os.ReadFile(f)
			if err != nil {
				return nil, err
			}
			if st := reviewStatus(string(b)); st == "pending" || st == "folded" {
				out = append(out, f)
			}
		}
	}
	return out, nil
}

// checkUnlinked is the CI gate of CONTRIBUTING.md § 6.3: every kit delta row of the retros it checks must end in #N or
// be APPLIED/DISMISSED (the rows the filer would otherwise file). `all`, or no retro at all, checks the pending retros
// of the kit and the open-marked rows of its folded retros (the history rows of a folded retro are never checked); a
// retro named on the command line is checked whatever its review-status, with the same folded rule. It never calls gh and never
// loads the denylist. Exit 1 when a row is unlinked.
func (a *app) checkUnlinked() int {
	files := a.o.files
	if len(files) == 0 {
		files = []string{"all"}
	}
	var checked []string
	for _, f := range files {
		if f != "all" {
			checked = append(checked, f)
			continue
		}
		if a.o.kitRoot == "" {
			a.errf("`all` needs the kit root ($%s, or --kit-root)", KitRootEnv)
			return ExitEnv
		}
		retros, err := retrosToCheck(a.o.kitRoot)
		if err != nil {
			a.errf("%v", err)
			return ExitEnv
		}
		checked = append(checked, retros...)
	}
	a.o.files = checked
	ds, sk, err := collect(a.o)
	if err != nil {
		a.errf("%v", err)
		return ExitEnv
	}
	for _, d := range ds {
		a.outf("unlinked: %s: %s\n", d.label(), d.title)
	}
	if sk.placeholder > 0 {
		a.outf("note: %d unfilled stub rows are not counted\n", sk.placeholder)
	}
	a.outf("retro-issues: %d unlinked kit delta rows in %d retros\n", len(ds), len(checked))
	if len(ds) == 0 {
		return ExitOK
	}
	a.outf("each needs an issue: run retro-issues.sh --apply --write-back <retro> on the machine that has gh set up, or mark the row APPLIED/DISMISSED\n")
	return ExitFail
}

// laterCmd is the command that files what --auto did not. A retro outside the kit is never named (its stem stays local).
func (a *app) laterCmd() string {
	names := make([]string, len(a.o.files))
	for i, f := range a.o.files {
		if !inKit(a.o.kitRoot, f) {
			names = []string{"<retro.md>"}
			break
		}
		names[i] = f
	}
	return "retro-issues.sh --apply --write-back " + strings.Join(names, " ")
}

// autoPreflight is the first half of the --auto decision and needs neither the denylist nor gh: with nothing to file it
// says so (silently under --if-filled), and with the RETRO_ISSUES_NO_AUTO opt-out it prints ONE line naming the command to
// run later. stop reports that Command must return code now.
func (a *app) autoPreflight() (code int, stop bool) {
	ds, _, err := collect(a.o)
	if err != nil {
		a.errf("%v", err)
		return ExitEnv, true
	}
	if len(ds) == 0 {
		if !a.o.ifFilled {
			a.outf("retro-issues: nothing to file: no delta row without an issue\n")
		}
		return ExitOK, true
	}
	if a.s.Env("RETRO_ISSUES_NO_AUTO") != "" {
		a.outf("retro-issues: not filed: RETRO_ISSUES_NO_AUTO is set; later run: %s\n", a.laterCmd())
		return ExitOK, true
	}
	return ExitOK, false
}

// autoReady is the second half, once the denylist is loaded: with something to file but no denylist or gh login it prints
// ONE line naming what is missing and the command to run later, and files nothing.
func (a *app) autoReady(denylistFound bool) (code int, stop bool) {
	var missing string
	switch {
	case !denylistFound:
		missing = "no client denylist ($NIAGARA_CLIENT_DENYLIST, default ~/.config/niagara-private/client-denylist.txt)"
	default:
		if _, err := a.run([]string{"auth", "status"}, ""); err != nil {
			missing = "gh is not available or not authenticated (gh auth login)"
		}
	}
	if missing == "" {
		return ExitOK, false
	}
	a.outf("retro-issues: not filed: %s; later run: %s\n", missing, a.laterCmd())
	return ExitOK, true
}
