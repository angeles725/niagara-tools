package templatedrift

import (
	"fmt"
	"io"
)

// tally is what the summary line counts over every root checked.
type tally struct {
	roots, drift int
	old          map[string]int // by template: roots whose copy of it is behind
}

// printRoot writes one root's lines (the path, then each template found: its shape, whether it calls the shared
// cores, and one row per fix a behind copy lacks) and adds the root to the tally.
func printRoot(out io.Writer, t *tally, root string, states []templateState, quiet bool) {
	t.roots++
	behind := false
	if !quiet {
		fmt.Fprintln(out, root)
		if len(states) == 0 {
			fmt.Fprintln(out, "  no template code")
		}
	}
	for _, st := range states {
		if st.old() {
			behind = true
			t.old[st.name]++
		}
		if quiet {
			continue
		}
		shapeName, shared := shapeCurrent, "no"
		if st.old() {
			shapeName = shapeOld
		}
		if st.kitCommon() {
			shared = "yes"
		}
		fmt.Fprintf(out, "  %s  %s  kit-common=%s\n", st.name, shapeName, shared)
		for _, f := range st.findings {
			switch f.shape {
			case shapeOld:
				fmt.Fprintf(out, "    missing  %s  %s: %s\n", f.fix.id, f.file, f.fix.missing)
			case shapeUnknown:
				fmt.Fprintf(out, "    unknown  %s  %s: matches no known shape of the template (edited by hand)\n",
					f.fix.id, f.file)
			}
		}
	}
	if behind {
		t.drift++
	}
}

// printSummary writes the one line every run ends with.
func printSummary(out io.Writer, t tally) {
	fmt.Fprintf(out, "template-drift: roots=%d drift=%d %s-old=%d %s-old=%d\n", t.roots, t.drift,
		templateLogin, t.old[templateLogin], templateExport, t.old[templateExport])
}
