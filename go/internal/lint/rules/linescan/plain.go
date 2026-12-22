package linescan

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// statics are the static members the rules name, by the class that declares them.
var statics = map[string][]string{
	"BOrd":     {"make"},
	"BqlQuery": {"make"},
	"Clock":    {"schedule", "schedulePeriodically"},
	"Executors": {"newCachedThreadPool", "newFixedThreadPool", "newScheduledThreadPool", "newSingleThreadExecutor",
		"newSingleThreadScheduledExecutor"},
	"String": {"format"},
}

var (
	staticImport = regexp.MustCompile(`^\s*import\s+static\s+([\w$.\s]+(\.\s*\*)?)\s*;`)
	classEnd     = regexp.MustCompile(`(^|[^\w$])(BOrd|BqlQuery|Clock|Executors|String)\s*\.?$`)
	calledName   = regexp.MustCompile(`[\w$]+\s*\(`)
)

// Plain is f's stripped lines with a call of a class above written in one way, so a rule reads one shape of it: a
// class and its member split at the "." are on the line of the class, and a bare call that an `import static` names
// is qualified (unless the file declares a method of that name, which hides the import). Such an import line is
// blanked. Line numbers are unchanged.
func Plain(f *javasrc.File) []string {
	lines := f.Stripped()
	join(lines)
	owner := imported(lines)
	if len(owner) == 0 {
		return lines
	}
	for _, d := range javasrc.Decls(javasrc.Tokens(lines)) {
		delete(owner, d.Name)
	}
	for i, masked := range javasrc.MaskLiterals(lines) {
		found := calledName.FindAllStringIndex(masked, -1)
		for k := len(found) - 1; k >= 0; k-- {
			at := found[k][0]
			class := owner[strings.TrimRight(masked[at:found[k][1]-1], " \t")]
			if class != "" && !strings.HasSuffix(strings.TrimRight(masked[:at], " \t"), ".") {
				lines[i] = lines[i][:at] + class + "." + lines[i][at:]
			}
		}
	}
	return lines
}

// join appends to a line that ends in a class above the next line that carries on with its member.
func join(lines []string) {
	last := -1
	for i, ln := range lines {
		next := strings.TrimSpace(ln)
		if next == "" {
			continue
		}
		if last >= 0 {
			head := strings.TrimRight(lines[last], " \t\r")
			// the two string tests come first: classEnd backtracks over the whole line
			if (strings.HasSuffix(head, ".") || strings.HasPrefix(next, ".")) && classEnd.MatchString(head) {
				lines[last], lines[i] = head+next, ""
				continue
			}
		}
		last = i
	}
}

// imported maps each member a static import of lines brings in to its class, and blanks those import lines. An
// import of the member by name wins over a wildcard.
func imported(lines []string) map[string]string {
	named, wild := map[string]string{}, map[string]string{}
	for i, ln := range lines {
		m := staticImport.FindStringSubmatch(ln)
		if m == nil {
			continue
		}
		path := strings.Split(strings.Join(strings.Fields(m[1]), ""), ".")
		if len(path) < 2 {
			continue
		}
		class, member := path[len(path)-2], path[len(path)-1]
		for _, name := range statics[class] {
			switch member {
			case name:
				named[name], lines[i] = class, ""
			case "*":
				wild[name], lines[i] = class, ""
			}
		}
	}
	for name, class := range named {
		wild[name] = class
	}
	return wild
}
