package slotcoverage

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/fsutil"
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

var (
	propName = regexp.MustCompile(`name[[:space:]]*=[[:space:]]*"([^"]*)"`)
	rangeTag = grepLongest(`@Range\("[^"]+"\)`)
)

// readSources reads every listed source; the first one it cannot read is an env error.
func readSources(files []string, s cli.Stdio) ([][]byte, bool) {
	var out [][]byte
	for _, f := range files {
		data, ok := readInput(f, s)
		if !ok {
			return nil, false
		}
		out = append(out, data)
	}
	return out, true
}

// slots reads the named @NiagaraProperty annotations of the sources (javasrc.Annotations): all holds every
// one, op the OPERATOR ones. The sources are one stream of code, as one awk read them: an annotation open at
// the end of one file carries into the next. Comments are blanked first, so a comment that mentions OPERATOR
// ("never OPERATOR-writable") flags nothing (issue #459).
func slots(sources [][]byte) (all, op []string) {
	var code []string
	for _, data := range sources {
		stripped, _ := javasrc.Strip(lines(data))
		code = append(code, stripped...)
	}
	for _, a := range javasrc.Annotations(code, javasrc.OpensProperty) {
		m := propName.FindStringSubmatch(a.Code)
		if !a.Closed || m == nil || m[1] == "" {
			continue
		}
		all = append(all, m[1])
		if strings.Contains(a.Code, "OPERATOR") || strings.Contains(a.Code, `"o"`) {
			op = append(op, m[1])
		}
	}
	return all, op
}

// rangeTags are the @Range("tag") values grep -oh finds in the sources.
func rangeTags(sources [][]byte) []string {
	var out []string
	for _, data := range sources {
		for _, m := range grepO(rangeTag, data) {
			out = append(out, strings.TrimSuffix(strings.TrimPrefix(m, `@Range("`), `")`))
		}
	}
	return out
}

// filterDot is grep '\.' (dotted) or grep -v '\.' over the lines of v.
func filterDot(v string, dotted bool) string {
	var out []string
	for _, k := range here(v) {
		if strings.Contains(k, ".") == dotted {
			out = append(out, k)
		}
	}
	return subst(out)
}

// perSlot is the per-slot mode: OPERATOR @NiagaraProperty slots under src against bare lexicon keys.
func perSlot(xmlPath, lexPath, src string, s cli.Stdio) int {
	for _, p := range []string{xmlPath, lexPath} {
		if !fsutil.IsFile(p) {
			fmt.Fprintf(s.Err, "slot-coverage: not found: %s\n", p)
			return 3
		}
	}
	if !fsutil.IsDir(src) {
		fmt.Fprintf(s.Err, "slot-coverage: not a directory: %s\n", src)
		return 3
	}
	files, err := lint.Walk(src, lint.Selection{Names: []string{"*.java"}})
	if err != nil {
		fmt.Fprintf(s.Err, "slot-coverage: cannot list every file under %s: %s\n", src, err)
		return 3
	}
	sources, ok := readSources(files, s)
	if !ok {
		return 3
	}
	lex, ok := readInput(lexPath, s)
	if !ok {
		return 3
	}
	xml, ok := readInput(xmlPath, s)
	if !ok {
		return 3
	}
	types, ok := typeNames(xmlPath, xml, s)
	if !ok {
		return 3
	}
	allSlots, opSlots := slots(sources)
	lexKeys := subst(sortU(trimKeys(lexiconKeys(lex))))
	lexSlots, lexDotted := filterDot(lexKeys, false), filterDot(lexKeys, true)
	known := sortU(nonEmpty(append(append(append([]string(nil), allSlots...), types...), rangeTags(sources)...)))
	opSorted := sortU(opSlots)
	var missing, stale []string
	if lexSlots != "" {
		missing, stale = minus(opSorted, here(lexSlots)), minus(here(lexSlots), known)
	} else {
		missing = opSorted
	}
	missing, stale = nonEmpty(missing), nonEmpty(stale)
	if len(opSorted) == 0 {
		fmt.Fprintln(s.Out, "pct=N/A (per-slot)")
	} else {
		fmt.Fprintf(s.Out, "pct=%s (per-slot)\n", tenths(len(opSorted)-len(missing), len(opSorted)))
	}
	for _, k := range missing {
		fmt.Fprintf(s.Out, "MISSING %s\n", k)
	}
	for _, k := range stale {
		fmt.Fprintf(s.Out, "STALE %s\n", k)
	}
	if lexDotted != "" {
		for _, dk := range here(lexDotted) {
			ds := dk[strings.LastIndex(dk, ".")+1:]
			if !slices.Contains(here(subst(allSlots)), ds) || slices.Contains(here(lexSlots), ds) {
				continue
			}
			fmt.Fprintf(s.Out, "DOTTED %s (never read: the framework reads the bare key %s)\n", dk, ds)
		}
	}
	if len(missing) > 0 {
		return 1
	}
	return 0
}
