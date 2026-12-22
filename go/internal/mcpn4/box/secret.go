package box

import "github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"

const (
	// HiddenKey marks a loaded node whose value a load replaced: no tool holds it.
	HiddenKey = "x-secret"
	// Masked is what stands in place of a secret value.
	Masked = "***"
)

// hide is the node at path with the value and display a load carries for a secret slot replaced.
func hide(node *pyjson.Object, path string) *pyjson.Object {
	v, ok := node.Get("v")
	t, _ := node.Get("t")
	if !ok {
		// a struct holds no value, but its display can show the secret inside it
		if _, component := node.Get("h"); !component && (SecretSlot(path, t) || SecretSlot(path, nil)) {
			hideDisplay(node)
		}
		return node
	}
	if v == "" || !SecretSlot(path, t) {
		return node
	}
	Hide(node)
	return node
}

// Hide replaces the value and the display of a loaded node and marks it, as a load does for a secret slot.
func Hide(node *pyjson.Object) {
	node.Set("v", Masked)
	hideDisplay(node)
	node.Set(HiddenKey, true)
}

// hideRepeated hides the display of the struct node when its loaded child is hidden: it repeats its children.
func hideRepeated(node, child *pyjson.Object) {
	_, component := node.Get("h")
	_, hidden := child.Get(HiddenKey)
	if d, _ := child.Get("d"); !component && (hidden || d == Masked) {
		hideDisplay(node)
	}
}

func hideDisplay(node *pyjson.Object) {
	if _, has := node.Get("d"); has {
		node.Set("d", Masked)
	}
}

// judgedUnder is Judged for the slot at path held by the node parent.
func judgedUnder(path string, parent *pyjson.Object) string {
	t, _ := parent.Get("t")
	_, component := parent.Get("h")
	return Judged(path, t, component)
}

// Carry is body, holding the value of the loaded node from, with from's mark: the text of a masked
// value does not tell it apart.
func Carry(body, from *pyjson.Object) *pyjson.Object {
	if mark, ok := from.Get(HiddenKey); ok {
		body.Set(HiddenKey, mark)
	}
	return body
}

// Recorded is a copy of a BOX body, an op or a journaled value with each secret value masked, and the
// paths of the slots that hold one, or the mask that stands for one.
func Recorded(v any) (any, []string) {
	var found []string
	var walk func(path string, parent *pyjson.Object, v any) any
	walk = func(path string, parent *pyjson.Object, v any) any {
		switch x := v.(type) {
		case []any:
			out := make([]any, len(x))
			for i, item := range x {
				out[i] = walk(path, parent, item)
			}
			return out
		case *pyjson.Object:
			judged := path
			if n, _ := x.Get("n"); n != nil {
				if name, _ := n.(string); path == "" {
					path = name
				} else {
					path += "/" + name
				}
				judged = path
				if parent != nil {
					judged = judgedUnder(path, parent)
				}
			}
			t, _ := x.Get("t")
			_, marked := x.Get(HiddenKey)
			out := pyjson.NewObject()
			for _, k := range x.Keys() {
				item, _ := x.Get(k)
				if s, ok := item.(string); k == "v" && ok && s != "" && (marked || SecretSlot(judged, t)) {
					found = append(found, path)
					out.Set(k, Masked)
					continue
				}
				var holder *pyjson.Object // only "s" holds the children of x
				if k == "s" {
					holder = x
				}
				out.Set(k, walk(path, holder, item))
			}
			return out
		}
		return v
	}
	return walk("", nil, v), found
}
