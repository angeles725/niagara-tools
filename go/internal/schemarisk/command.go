package schemarisk

import (
	"fmt"
	"maps"
	"os"
	"path"
	"regexp"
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
	var slotsOf [2]map[string][]Slot // the slots of each source, by file
	var unknown []Change
	var sources [2]map[string]*javasrc.File
	for i, dir := range []string{before, after} {
		sources[i], slotsOf[i] = map[string]*javasrc.File{}, map[string][]Slot{}
		files, err := lint.Walk(dir, lint.Selection{Names: []string{"*.java"}})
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
			text := lines(string(b))
			sources[i][f] = javasrc.NewFile(f, text)
			slots, bad := Parse(text)
			slotsOf[i][f] = slots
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
			if why := sourceFault(sources[i], class); why != "" {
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
	worst, verdict := 0, "SAFE"
	row := func(label string, c Change) {
		r := lookup(c.Kind)
		fmt.Fprintf(s.Out, "%s  %s  %s: %s (%s)\n", r.Verdict, c.Kind, label, r.Evidence, r.Note)
		if sc := score(r.Verdict); sc > worst {
			worst, verdict = sc, r.Verdict
		}
	}
	was, is := byType(before, types[0], slotsOf[0]), byType(after, types[1], slotsOf[1])
	names := maps.Clone(types[0]) // every type of either side; a removed one is one row, not one per slot
	for _, side := range []map[string][]Slot{was, is} {
		for name := range side {
			names[name] = ""
		}
	}
	for _, name := range slices.Sorted(maps.Keys(names)) {
		if _, declared := types[0][name]; declared && types[1][name] == "" {
			row(name, Change{Kind: "remove_type"})
			continue
		}
		for _, c := range Diff(was[name], is[name]) {
			row(path.Base(name)+"."+c.Label, c)
		}
	}
	for _, c := range unknown {
		row(c.Label, c)
	}
	fmt.Fprintf(s.Out, "verdict=%s\n", verdict)
	return worst
}

// byType is the slots of each type of the snapshot in dir: those of the source that holds its class, or under the
// class path of a source that no type declares.
func byType(dir string, types map[string]string, slotsOf map[string][]Slot) map[string][]Slot {
	out := map[string][]Slot{}
	for _, f := range slices.Sorted(maps.Keys(slotsOf)) {
		key := strings.TrimSuffix(strings.TrimPrefix(f, dir+"/"), ".java")
		for _, name := range slices.Sorted(maps.Keys(types)) {
			outer, _, nested := strings.Cut(types[name], "$")
			if strings.HasSuffix(f, sourceOf(outer)) {
				if key = name; !nested { // the file is named by its outer class, else by its first nested type
					break
				}
			}
		}
		out[key] = append(out[key], slotsOf[f]...)
	}
	return out
}

// sourceOf is the end of the path of the source of class, a class that is not nested.
func sourceOf(class string) string { return "/" + strings.ReplaceAll(class, ".", "/") + ".java" }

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

// sourceFault is why files hold no readable source of class (a nested "A$B" is read in A.java), "" when they do.
func sourceFault(files map[string]*javasrc.File, class string) string {
	outer, _, _ := strings.Cut(class, "$")
	declaration := regexp.MustCompile(`\b(class|interface|enum)\s+` + regexp.QuoteMeta(outer[strings.LastIndexByte(outer, '.')+1:]) + `\b`)
	for _, f := range slices.Sorted(maps.Keys(files)) {
		if !strings.HasSuffix(f, sourceOf(outer)) {
			continue
		}
		if why := files[f].Damage(); why != "" {
			return "cannot scan " + f + ": " + why
		}
		if !declaration.MatchString(strings.Join(files[f].Stripped(), "\n")) {
			return f + " does not declare " + class
		}
		return ""
	}
	return "no source for " + class
}

// lines splits text into awk records: newline-terminated, a last unterminated line kept.
func lines(text string) []string {
	if text == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}
