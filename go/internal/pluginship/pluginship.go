// Package pluginship answers "which Niagara gradle plugin does this installation ship?": the plugin versions
// under <niagara_home>/etc/m2. Each install ships its own (a Niagara 4.15.6 one ships 7.6.22), so the version a
// build pins is read from the install, not from a table (#1487). Consumers: preflight (the plugin-pin FAIL
// advice and the plugin-ships row) and check-target-version.
package pluginship

import (
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/findwalk"
)

// versionDir is the name of a plugin version directory: three numeric components.
var versionDir = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

// Shipped are the plugin versions the installation ships under m2, sorted like `sort -V`: each directory named
// X.Y.Z whose parent's name holds "plugin", so the version of an ordinary library is not offered (retro
// build-kit-bench-session Δ7). Empty when m2 holds none, or does not exist.
func Shipped(m2 string) []string {
	seen := map[string]bool{}
	findwalk.Walk(m2, false, findwalk.NoLimit, func(e findwalk.Entry) bool {
		if e.Dir && versionDir.MatchString(e.Name) && strings.Contains(strings.ToLower(path.Base(path.Dir(e.Path))), "plugin") {
			seen[e.Name] = true
		}
		return true
	}, nil)
	var out []string
	for v := range seen {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return Less(out[i], out[j]) })
	return out
}

// Less is `sort -V` placing a strictly before b, for two X.Y.Z strings: numeric per component, equal values
// ordered bytewise (sort's last-resort compare).
func Less(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := range pa {
		x, y := strings.TrimLeft(pa[i], "0"), strings.TrimLeft(pb[i], "0")
		if len(x) != len(y) {
			return len(x) < len(y)
		}
		if x != y {
			return x < y
		}
	}
	return a < b
}

// Row is the one-line report: "plugin 7.6.22 shipped by <install>" (plural for several), "" when none is shipped.
func Row(install string, versions []string) string {
	switch len(versions) {
	case 0:
		return ""
	case 1:
		return "plugin " + versions[0] + " shipped by " + install
	}
	return "plugins " + strings.Join(versions, ", ") + " shipped by " + install
}
