package box

import (
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// TextOf is the text of slot name of the loaded nodes, "" when the slot is not sent (a component at its default
// facets sends none).
func TextOf(nodes *pyjson.Object, name string) string {
	if n := Node(nodes, name); n != nil {
		v, _ := n.Get("v")
		s, _ := v.(string)
		return s
	}
	return ""
}

// FacetMs is the RelTime facet key holds in a Facets text such as "a=s:x|maxOverrideDuration=r:60000":
// found is false when the key is absent, ok when its value is a whole number of ms.
func FacetMs(facets, key string) (ms int64, found, ok bool) {
	for _, part := range strings.Split(facets, "|") {
		k, v, has := strings.Cut(part, "=")
		if !has || k != key {
			continue
		}
		n, err := strconv.ParseInt(strings.TrimPrefix(v, "r:"), 10, 64)
		return n, true, err == nil && strings.HasPrefix(v, "r:") && n >= 0
	}
	return 0, false, false
}
