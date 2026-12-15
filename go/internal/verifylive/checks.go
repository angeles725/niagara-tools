package verifylive

import (
	"fmt"
	"strings"
)

const (
	pass = "PASS"
	fail = "FAIL"
	skip = "SKIP"
	note = "NOTE" // said, not counted
)

// result is one row of the report.
type result struct{ status, name, detail string }

func (r result) String() string {
	if r.detail == "" {
		return "  " + r.status + " " + r.name
	}
	return fmt.Sprintf("  %s %s: %s", r.status, r.name, r.detail)
}

// evaluate turns the replies into the rows of the report, in the order of the checks (connect is row one).
func (p *plan) evaluate(rep map[string]reply) []result {
	rows := []result{{pass, "connect", ""}}
	rows = append(rows, p.moduleRows(rep["runtime"])...)
	rows = append(rows, p.typeRow(rep))
	rows = append(rows, p.componentRows(rep)...)
	return append(rows, p.logRow(rep["log"]))
}

// loaded is the module parts the station lists: name to version, and whether the list was cut.
func loaded(r reply) (map[string]string, bool, string) {
	if r.err != "" {
		return nil, false, "the station's module list could not be read: " + r.err
	}
	lm, _ := r.result["loaded_modules"].(map[string]any)
	if st, _ := lm["status"].(string); st != "ok" {
		return nil, false, fmt.Sprintf("the station's module list could not be read (status %s)", orWord(st, "missing"))
	}
	have := map[string]string{}
	mods, _ := lm["modules"].([]any)
	for _, m := range mods {
		if e, ok := m.(map[string]any); ok {
			name, _ := e["name"].(string)
			ver, _ := e["version"].(string)
			have[name] = ver
		}
	}
	cut, _ := lm["truncated"].(bool)
	return have, cut, ""
}

func orWord(s, w string) string {
	if s == "" {
		return w
	}
	return s
}

// moduleRows: every part the station loads is listed, with the deployed version. Without a module.xml the module name
// (and --version) is all there is to look for.
func (p *plan) moduleRows(r reply) []result {
	have, cut, bad := loaded(r)
	if bad != "" {
		return []result{{fail, "module", bad}}
	}
	var rows []result
	for _, pt := range p.parts {
		if !pt.stationLoads() {
			rows = append(rows, result{note, "module", pt.name + " is a workbench part: a station never loads it, not checked"})
			continue
		}
		rows = append(rows, partRow(pt.name, pt.version, have, cut))
	}
	if len(p.parts) > 0 {
		return rows
	}
	var found []string
	for name := range have {
		if name == p.module || strings.HasPrefix(name, p.module+"-") {
			found = append(found, name)
		}
	}
	if len(found) == 0 {
		return []result{partRow(p.module, p.version, have, cut)}
	}
	for _, name := range sortedStrings(found) {
		rows = append(rows, partRow(name, p.version, have, cut))
	}
	return rows
}

func partRow(name, want string, have map[string]string, cut bool) result {
	got, ok := have[name]
	switch {
	case !ok && cut:
		return result{fail, "module", name + " is not in the module list, which was cut (more modules than were read)"}
	case !ok:
		return result{fail, "module", name + " is not loaded"}
	case want != "" && got != want:
		return result{fail, "module", fmt.Sprintf("%s is loaded at %s, deployed %s (the station loads module jars at boot: "+
			"restart it)", name, got, want)}
	}
	return result{pass, "module", fmt.Sprintf("%s %s is loaded", name, got)}
}

// typeRow: every type the module.xml declares has a page in the station's type registry.
func (p *plan) typeRow(rep map[string]reply) result {
	specs := p.typeSpecs()
	if len(specs) == 0 {
		return result{skip, "types", "no module.xml or jar given, so the declared types are not known"}
	}
	var missing []string
	for _, s := range specs {
		r := rep["type:"+s]
		st, _ := r.result["status"].(string)
		switch {
		case r.err != "":
			missing = append(missing, s+" ("+r.err+")")
		case st == "not_found":
			missing = append(missing, s)
		case st != "ok":
			missing = append(missing, s+" (status "+orWord(st, "missing")+")")
		}
	}
	if len(missing) == 0 {
		return result{pass, "types", fmt.Sprintf("%d of %d resolve", len(specs), len(specs))}
	}
	return result{fail, "types", fmt.Sprintf("%d of %d resolve; missing: %s", len(specs)-len(missing), len(specs),
		strings.Join(missing, ", "))}
}
