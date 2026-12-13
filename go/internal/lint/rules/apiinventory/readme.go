package apiinventory

import (
	"os"
	"strings"
)

// readmeNames are the README files looked for at the module root, in this order.
var readmeNames = []string{"README.md", "README.MD", "README.txt", "README", "readme.md"}

// readme is the text of the module's README ("" and false when there is none).
func readme(root string) (string, bool) {
	for _, n := range readmeNames {
		if b, err := os.ReadFile(root + "/" + n); err == nil {
			return string(b), true
		}
	}
	return "", false
}

// recorded reports whether the README names the com.tridium name or its package: the name, then each shorter dotted prefix down to
// com.tridium.<x> (three segments; "com.tridium" alone would record every use). A wildcard import is its package.
func recorded(text, name string) bool {
	name = strings.TrimSuffix(strings.TrimSuffix(name, ".*"), ".")
	for segs := strings.Split(name, "."); len(segs) >= 3; segs = segs[:len(segs)-1] {
		if strings.Contains(text, strings.Join(segs, ".")) {
			return true
		}
	}
	return false
}
