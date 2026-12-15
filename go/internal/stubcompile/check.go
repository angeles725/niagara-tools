package stubcompile

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// result is the verdict on one failing unit: ID identifies it in the baseline, Where is for the reader, Msgs are
// the distinct errors javac gave.
type result struct {
	ID, Where string
	Msgs      []string
	Known     bool // the baseline has an entry for the unit, but not for these messages
}

func check(root, stubs, baselinePath string, update bool, r *Runner, s cli.Stdio) int {
	base, err := ReadBaseline(baselinePath)
	if err != nil {
		fmt.Fprintf(s.Err, "stub-compile: %v\n", err)
		return ExitFailed
	}
	fmt.Fprintf(s.Out, "stub-compile: stubs %s\n", stubs)
	files, nFiles, nGroups, err := checkFiles(root, r)
	if err != nil {
		fmt.Fprintf(s.Err, "stub-compile: %v\n", err)
		return ExitFailed
	}
	snips, nSnips, nPseudo, err := checkSnippets(root, r)
	if err != nil {
		fmt.Fprintf(s.Err, "stub-compile: %v\n", err)
		return ExitFailed
	}
	all := append(append([]result(nil), files...), snips...)
	if update {
		return updateBaseline(baselinePath, all, s)
	}
	var fresh []result
	baselined := map[string]int{}
	for _, u := range all {
		msgs, known := base.Fresh(u.ID, u.Msgs)
		switch {
		case len(msgs) == 0:
			baselined[kindOf(u.ID)]++
		default:
			fresh = append(fresh, result{ID: u.ID, Where: u.Where, Msgs: msgs, Known: known})
		}
	}
	fmt.Fprintf(s.Out, "stub-compile: files: %d compile in %d groups (%d failed: %d baselined, %d new)\n",
		nFiles-len(files), nGroups, len(files), baselined["file"], len(files)-baselined["file"])
	fmt.Fprintf(s.Out, "stub-compile: snippets: %d compile (%d failed: %d baselined, %d new), %d pseudo skipped\n",
		nSnips-len(snips), len(snips), baselined["snippet"], len(snips)-baselined["snippet"], nPseudo)
	for _, u := range fresh {
		note := ""
		if u.Known {
			note = "new error in a baselined unit: "
		}
		fmt.Fprintf(s.Out, "FAIL %s (%s): %s%s\n", u.ID, u.Where, note, strings.Join(u.Msgs, msgSep))
	}
	present := map[string]bool{}
	for _, u := range all {
		present[u.ID] = true
	}
	var stale []string
	for id := range base {
		if !present[id] {
			stale = append(stale, id)
		}
	}
	sort.Strings(stale)
	for _, id := range stale {
		fmt.Fprintf(s.Out, "STALE %s: no longer fails or no longer exists; remove it from the baseline\n", id)
	}
	if len(fresh) > 0 {
		fmt.Fprintf(s.Out, "stub-compile: FAIL: %d new failures beyond the baseline\n", len(fresh))
		return ExitFailed
	}
	fmt.Fprintln(s.Out, "stub-compile: PASS")
	return ExitOK
}

func kindOf(id string) string { return strings.SplitN(id, ":", 2)[0] }

// updateBaseline rewrites the baseline to the failures of this run, with the messages each gave now.
func updateBaseline(path string, all []result, s cli.Stdio) int {
	next := Baseline{}
	for _, u := range all {
		next[u.ID] = strings.Join(u.Msgs, msgSep)
	}
	if err := next.Write(path); err != nil {
		fmt.Fprintf(s.Err, "stub-compile: %v\n", err)
		return ExitFailed
	}
	fmt.Fprintf(s.Out, "stub-compile: baseline %s now holds %d failures\n", path, len(next))
	return ExitOK
}

// checkFiles compiles the Java of every template and fixture, one group per template or fixture directory, and
// returns the failing files, the number of files and of groups.
func checkFiles(root string, r *Runner) (failed []result, n, groups int, err error) {
	byGroup := map[string][]string{}
	for _, top := range []string{"templates", "fixtures"} {
		base := filepath.Join(root, kitDir, top)
		_ = filepath.WalkDir(base, func(p string, d os.DirEntry, werr error) error {
			if werr != nil || d.IsDir() || !strings.HasSuffix(p, ".java") {
				return nil
			}
			rel, _ := filepath.Rel(base, p)
			g := top + "/" + strings.SplitN(filepath.ToSlash(rel), "/", 2)[0]
			byGroup[g] = append(byGroup[g], p)
			return nil
		})
	}
	names := make([]string, 0, len(byGroup))
	for g := range byGroup {
		names = append(names, g)
	}
	sort.Strings(names)
	shared := sharedSources(root)
	bad := make([]map[string]Failure, len(names))
	err = parallel(len(names), func(k int) (err error) {
		sort.Strings(byGroup[names[k]])
		bad[k], _, err = r.CompileWith(byGroup[names[k]], sharedFor(names[k], shared))
		return err
	})
	if err != nil {
		return nil, 0, 0, err
	}
	for k, g := range names {
		n += len(byGroup[g])
		groups++
		for _, f := range byGroup[g] {
			if fl, ok := bad[k][f]; ok {
				rel, _ := filepath.Rel(root, f)
				rel = filepath.ToSlash(rel)
				failed = append(failed, result{ID: "file:" + rel, Where: fmt.Sprintf("%s:%d", rel, fl.Line), Msgs: fl.Msgs})
			}
		}
	}
	return failed, n, groups, nil
}
