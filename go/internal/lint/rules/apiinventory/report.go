package apiinventory

import (
	"sort"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// pkgOf is the package of an import: the leading segments that start with a lower-case letter (a.b.C, a.b.*, and a static import's
// a.b.C.member all give a.b).
func pkgOf(name string) string {
	var keep []string
	for _, s := range strings.Split(name, ".") {
		if s == "" || s == "*" || s[0] < 'a' || s[0] > 'z' {
			break
		}
		keep = append(keep, s)
	}
	return strings.Join(keep, ".")
}

// report is every row in order: the packages ranked by distinct imports (then by name), the com.tridium uses, the deprecated uses, the
// reflection uses, the notes on what was not checked, and the SUMMARY.
func report(root string, r rule, scans []fileScan, dep depRows) []lint.Finding {
	text, hasReadme := readme(root)
	distinct, perPkg := map[string]bool{}, map[string]map[string]bool{}
	var tridium, reflected []lint.Finding
	notIn := 0
	for _, s := range scans {
		for _, im := range s.imports {
			distinct[im.name] = true
			if p := pkgOf(im.name); p != "" {
				if perPkg[p] == nil {
					perPkg[p] = map[string]bool{}
				}
				perPkg[p][im.name] = true
			}
		}
		for _, u := range s.tridium {
			state := "the module README records it"
			if !recorded(text, u.name) {
				state = "the module README does not record it"
				if !hasReadme {
					state += " (no README at the module root)"
				}
				notIn++
			}
			tridium = append(tridium, lint.Finding{Check: "api-tridium", Severity: lint.Advisory, Path: s.path, Line: u.line, Msg: u.name + " is private API; " + state})
		}
		for _, u := range s.reflect {
			reflected = append(reflected, lint.Finding{Check: "api-reflection", Severity: lint.Advisory, Path: s.path, Line: u.line, Msg: u.name})
		}
	}
	pkgs := make([]string, 0, len(perPkg))
	for p := range perPkg {
		pkgs = append(pkgs, p)
	}
	sort.Slice(pkgs, func(i, j int) bool {
		if a, b := len(perPkg[pkgs[i]]), len(perPkg[pkgs[j]]); a != b {
			return a > b
		}
		return pkgs[i] < pkgs[j]
	})
	var out []lint.Finding
	for _, p := range pkgs {
		n := len(perPkg[p])
		out = append(out, lint.Finding{Check: "api-package", Severity: lint.Info, Msg: p + "  " + strconv.Itoa(n) + " import" + plural(n)})
	}
	out = append(out, tridium...)
	out = append(out, relabel(dep.target)...)
	out = append(out, relabel(dep.next)...)
	out = append(out, reflected...)
	if r.version == "" {
		out = append(out, lint.Finding{Check: "api-deprecated", Severity: lint.Info, Msg: "not checked: no --version"})
	}
	if r.pages != nil {
		out = append(out, r.pages.findings(scans)...)
	} else if r.next != "" {
		out = append(out, lint.Finding{Check: "api-no-page-in-next", Severity: lint.Info,
			Msg: "not checked for Niagara " + r.next + ": the kit holds no class list per version"})
	}
	sum := "imports=" + strconv.Itoa(len(distinct)) + " packages=" + strconv.Itoa(len(pkgs)) + " tridium=" + strconv.Itoa(len(tridium))
	if len(tridium) > 0 {
		sum += " (not in README: " + strconv.Itoa(notIn) + ")"
	}
	switch {
	case r.version == "":
		sum += " deprecated=not checked"
	case r.next != "":
		sum += " deprecated=" + strconv.Itoa(len(dep.target)) + " next=" + strconv.Itoa(len(dep.next))
	default:
		sum += " deprecated=" + strconv.Itoa(len(dep.target))
	}
	sum += " reflection=" + strconv.Itoa(len(reflected))
	out = append(out, lint.Finding{Check: ID, Severity: lint.Summary, Msg: sum})
	if r.stateLine {
		out = append(out, lint.Finding{Check: "api-state", Severity: lint.Info, Msg: "api_inventory: " + sum})
	}
	return out
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// relabel turns lint-deprecated-api's rows into this report's: the same place and text, never a FAIL or WARN (the report reads, the exit stays 0).
func relabel(rows []lint.Finding) []lint.Finding {
	out := make([]lint.Finding, len(rows))
	for i, f := range rows {
		out[i] = lint.Finding{Check: "api-deprecated", Severity: lint.Advisory, Path: f.Path, Line: f.Line, Msg: f.Msg}
	}
	return out
}
