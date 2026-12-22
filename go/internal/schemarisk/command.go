package schemarisk

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/strerror"
	"github.com/angeles725/niagara-tools/go/internal/xmlsrc"
)

// Exit codes of schema-risk: the verdict scale, with usage and env ABOVE it so a bad invocation never reads
// as OUTAGE in a deploy script (D4a; unchanged from the bash tool).
const (
	ExitSafe   = 0
	ExitLossy  = 1
	ExitOutage = 2
	ExitUsage  = 3
	ExitEnv    = 4
)

// Main implements `schema-risk <before-dir> <after-dir>` (further arguments are ignored, as in bash).
func Main(args []string, s cli.Stdio) int {
	if len(args) < 2 {
		fmt.Fprint(s.Err, "usage: schema-risk.sh <before-dir> <after-dir>\n")
		return ExitUsage
	}
	before, after := args[0], args[1]
	var types [2]map[string]string // type name -> class, as each side's module-include.xml declares them
	for i, dir := range []string{before, after} {
		include := dir + "/module-include.xml"
		b, err := os.ReadFile(include)
		if err != nil {
			fmt.Fprintf(s.Err, "error: cannot read %s\n", include)
			return ExitEnv
		}
		doc, err := xmlsrc.Parse(include, b)
		if err != nil {
			fmt.Fprintf(s.Err, "error: %v\n", err)
			return ExitEnv
		}
		types[i] = declaredTypes(doc)
	}
	var unknown []Change
	var sides [2]*classSet
	var sources [2]map[string]*javasrc.File
	for i, dir := range []string{before, after} {
		sources[i], sides[i] = map[string]*javasrc.File{}, &classSet{classes: map[string]*javaClass{}}
		files, err := lint.Walk(dir, lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()})
		if err != nil {
			fmt.Fprintf(s.Err, "error: cannot list every file under %s: %v\n", dir, err)
			return ExitEnv
		}
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				// a partial read is never classified: the bash awk stopped here and judged the slots read before it
				fmt.Fprintf(s.Err, "error: cannot read %s: %s\n", f, strerror.Text(err))
				return ExitEnv
			}
			sources[i][f] = javasrc.NewFile(f, lines(string(b)))
			classes, bad := readClasses(dir, sources[i][f])
			for _, c := range classes {
				sides[i].add(c)
			}
			for _, ln := range bad {
				unknown = append(unknown, Change{"UNKNOWN", fmt.Sprintf("<unparsed>@%s:%d", f, ln)})
			}
		}
	}
	// a type that only the after side declares is new: no saved value depends on its source
	for _, name := range slices.Sorted(maps.Keys(types[0])) {
		for i, side := range []string{"before", "after"} {
			class, declared := types[i][name]
			if !declared {
				continue
			}
			if why := sourceFault(sources[i], sides[i], class); why != "" {
				fmt.Fprintf(s.Err, "error: cannot compare type %s: %s side %s: %s\n", name, side, args[i], why)
				return ExitEnv
			}
		}
	}
	for i := range sources {
		for _, f := range slices.Sorted(maps.Keys(sources[i])) {
			if why := sources[i][f].Damage(); why != "" {
				fmt.Fprintf(s.Err, "error: cannot scan %s: %s\n", f, why)
				return ExitEnv
			}
		}
	}
	for i := range sides {
		if err := sides[i].twice; err != nil {
			fmt.Fprintf(s.Err, "error: %v\n", err)
			return ExitEnv
		}
	}
	// the names to compare and the slots of each on both sides: every type of either side, or every class when
	// the before side declares no class for any type
	byClass := len(types[0]) == 0
	names := map[string]bool{}
	var slots [2]map[string][]Slot
	for i, side := range sides {
		slots[i] = map[string][]Slot{}
		if byClass {
			for fqn, c := range side.classes {
				names[fqn], slots[i][fqn] = true, c.slots
			}
			continue
		}
		for name, class := range types[i] {
			names[name], slots[i][name] = true, side.inherited(dotted(class))
		}
	}
	worst, verdict := 0, "SAFE"
	row := func(label string, c Change) {
		r := lookup(c.Kind)
		fmt.Fprintf(s.Out, "%s  %s  %s: %s (%s)\n", r.Verdict, c.Kind, label, r.Evidence, r.Note)
		if sc := score(r.Verdict); sc > worst {
			worst, verdict = sc, r.Verdict
		}
	}
	for _, name := range slices.Sorted(maps.Keys(names)) {
		if _, declared := types[0][name]; declared && types[1][name] == "" {
			row(name, Change{Kind: "remove_type"}) // one row, not one per slot
			continue
		}
		label := name
		if byClass {
			label = name[strings.LastIndexByte(name, '.')+1:]
		}
		for _, c := range Diff(slots[0][name], slots[1][name]) {
			row(label+"."+c.Label, c)
		}
	}
	for _, c := range unknown {
		row(c.Label, c)
	}
	fmt.Fprintf(s.Out, "verdict=%s\n", verdict)
	return worst
}

// dotted is the qualified name of a class that module-include.xml writes (a nested one is "A$B").
func dotted(class string) string { return strings.ReplaceAll(class, "$", ".") }

// declaredTypes maps each <type name="..." class="..."> to its class; one without a class names no source.
func declaredTypes(doc *xmlsrc.Doc) map[string]string {
	types := map[string]string{}
	for _, i := range doc.Find("type") {
		name, _ := doc.Elements()[i].Attr("name")
		if class, _ := doc.Elements()[i].Attr("class"); name != "" && class != "" {
			types[name] = class
		}
	}
	return types
}

// sourceFault is why side holds no readable source of class, "" when it does. The source is the file that
// declares it, else the one named after it (its outer class, when nested).
func sourceFault(files map[string]*javasrc.File, side *classSet, class string) string {
	found := side.classes[dotted(class)]
	if found != nil && found.undeclared {
		found = nil
	}
	outer, _, _ := strings.Cut(class, "$")
	for _, f := range slices.Sorted(maps.Keys(files)) {
		named := strings.HasSuffix(f, "/"+strings.ReplaceAll(outer, ".", "/")+".java")
		if !named && (found == nil || found.file != f) {
			continue
		}
		if why := files[f].Damage(); why != "" {
			return "cannot scan " + f + ": " + why
		}
		if found == nil {
			return f + " does not declare " + class
		}
	}
	if found == nil {
		return "no source for " + class
	}
	return ""
}

// lines splits text into awk records: newline-terminated, a last unterminated line kept.
func lines(text string) []string {
	if text == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}
