package verifylive

import (
	"fmt"
	"strings"
)

// logRow: no severe record of the module's log categories in the window. A log that cannot be read (no
// LogHistoryService, a forbidden or failed read) is a SKIP: the issue asks for it where it is available.
func (p *plan) logRow(r reply) result {
	cats := p.logCategories()
	if r.err != "" {
		return result{skip, "log", "not readable: " + r.err}
	}
	if svc, _ := r.result["service"].(map[string]any); svc["present"] == false {
		return result{skip, "log", "the station keeps no log history (no LogHistoryService)"}
	}
	var names []string
	severe := 0
	loggers, _ := r.result["loggers"].([]any)
	for _, l := range loggers {
		e, _ := l.(map[string]any)
		name, _ := e["logger"].(string)
		sev, _ := e["severities"].(map[string]any)
		if n, _ := sev["severe"].(float64); matches(name, cats) && n > 0 {
			severe += int(n)
			names = append(names, name)
		}
	}
	cut := ""
	if t, _ := r.result["truncated"].(bool); t {
		cut = " (the read was cut: the counts cover the newest records only)"
	}
	who := strings.Join(cats, ", ")
	if severe > 0 {
		return result{fail, "log", fmt.Sprintf("%d severe record(s) for %s in the last %s (logger %s)%s", severe, who,
			p.window, strings.Join(names, ", "), cut)}
	}
	return result{pass, "log", fmt.Sprintf("no severe record for %s in the last %s%s", who, p.window, cut)}
}
