package livewrite

import (
	"os"
	"sort"
	"strings"
)

// plan is what the spec says, derived once: the scratch folder, the links' targets, the slots read at both ends.
type plan struct {
	spec                                any
	module, apiBase, scrParent, scrName string
	scrPath                             string
	targets, watch                      []string
	ignoreKeys                          []string
}

// ord is the station ORD the server takes for a slot path.
func ord(slot string) string { return "station:|slot:" + slot }

// unique is the sorted, distinct strings of xs.
func unique(xs []string) []string {
	sort.Strings(xs)
	var out []string
	for i, x := range xs {
		if i == 0 || x != xs[i-1] {
			out = append(out, x)
		}
	}
	return out
}

func strs(vs []any) (out []string) {
	for _, v := range vs {
		out = append(out, show(v))
	}
	return out
}

// derive reads the values every later step uses from a spec that passed specErrors.
func derive(spec any) *plan {
	p := &plan{spec: spec}
	p.module = show(orDefault(get(spec, "module"), "unnamed"))
	p.apiBase = show(orDefault(get(spec, "api_base"), ""))
	sc := get(spec, "scratch")
	p.scrParent, p.scrName = show(get(sc, "parent")), show(get(sc, "name"))
	if p.scrParent == "/" {
		p.scrPath = "/" + p.scrName
	} else {
		p.scrPath = strings.TrimSuffix(p.scrParent, "/") + "/" + p.scrName
	}
	var to []string
	for _, l := range list(get(spec, "links")) {
		to = append(to, show(get(l, "to")))
	}
	p.targets = unique(append([]string(nil), to...))
	p.watch = unique(append(append([]string{p.scrParent}, strs(list(get(spec, "watch")))...), to...))
	p.ignoreKeys = append([]string{"elapsed_ms"}, strs(list(get(spec, "ignore_keys")))...)
	return p
}

// loadSpec reads and checks the spec file: a message and ExitUsage for anything that is not a runnable spec.
func (l *lwc) loadSpec() (*plan, int) {
	path := l.opt.spec
	if path == "" {
		l.usageErr()
		return nil, l.die(ExitUsage, "--spec FILE is required")
	}
	if st, err := os.Stat(path); err != nil || !st.Mode().IsRegular() || !readable(path) {
		return nil, l.die(ExitUsage, "spec file not readable: %s", path)
	}
	data, _ := os.ReadFile(path)
	spec, err := decode(data)
	if _, isObj := spec.(map[string]any); err != nil || !isObj {
		return nil, l.die(ExitUsage, "spec is not a JSON object: %s", path)
	}
	if errs := specErrors(spec); len(errs) > 0 {
		l.err("spec refused (%s):", path)
		l.s.Err.Write([]byte("  " + strings.Join(errs, "\n") + "\n"))
		return nil, ExitUsage
	}
	return derive(spec), 0
}

func readable(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	f.Close()
	return true
}

func (l *lwc) usageErr() { l.s.Err.Write([]byte(usageText)) }
