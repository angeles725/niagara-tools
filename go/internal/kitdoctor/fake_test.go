package kitdoctor

import (
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// fake is a Runner that answers by the base name of the script (or "gh") and records every call.
type fake struct {
	mu    sync.Mutex
	res   map[string]Result
	calls []call
}

type call struct {
	argv    []string
	capture bool
}

func (f *fake) run(argv []string, _ time.Duration, capture bool) Result {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, call{append([]string(nil), argv...), capture})
	key := filepath.Base(argv[0])
	if key == "bash" {
		key = filepath.Base(argv[1])
	}
	if r, ok := f.res[key]; ok {
		return r
	}
	return Result{Exit: 0}
}

func (f *fake) callOf(key string) (call, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.calls {
		if filepath.Base(c.argv[0]) == key || (len(c.argv) > 1 && filepath.Base(c.argv[1]) == key) {
			return c, true
		}
	}
	return call{}, false
}

// allGood is the answers of a machine where every check passes.
func allGood() map[string]Result {
	return map[string]Result{
		"preflight.sh": {Exit: 1,
			Out: "FAIL  win-path  x\nPASS  jdk8  JDK 8 found: /usr/lib/jvm/jdk8\nFAIL  plugin-pin  y\n"},
		"host-budget.sh":       {Out: "PASS pids:init.scope 1/2 (0% used)\nPASS disk:/ 1GB/2GB (50% used)\n"},
		"install-hooks.sh":     {},
		"check-skill-drift.sh": {Out: "PASS  skill-drift  build-n4-module[claude]  installed copy matches\n"},
		"gh":                   {},
	}
}

func hostWith(f *fake) Host {
	return Host{Kit: "/kit", Home: "/nonexistent-home", Timeout: time.Second, Run: f.run}
}

func has(s string, subs ...string) bool {
	for _, x := range subs {
		if !strings.Contains(s, x) {
			return false
		}
	}
	return true
}
