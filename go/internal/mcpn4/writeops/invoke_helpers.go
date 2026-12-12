package writeops

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// rootType is the type of the loaded component itself ("" when the station did not send it).
func rootType(nodes *pyjson.Object) string {
	if root := box.Node(nodes, ""); root != nil {
		t, _ := get(root, "t").(string)
		return t
	}
	return ""
}

func allowed(action string) bool {
	for _, a := range AllowedActions {
		if a == action {
			return true
		}
	}
	return false
}

func invokeOp(arg *pyjson.Object) *pyjson.Object {
	o := pyjson.NewObject()
	o.Set("ssc", "invokeAction")
	o.Set("arg", arg)
	return o
}
