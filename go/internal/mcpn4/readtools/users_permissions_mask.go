package readtools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_users_audit permissions_on (#1273), the category masks. A component's applied category mask is its own mask, or
// the nearest ancestor's when it has none (ComponentSlotMap.getAppliedCategoryMask). On a 4.15.6.20 station the mask is
// not a slot: the load node of a component carries it in its "c" field as the category numbers ("2"; the root has "1",
// a component with no mask has no "c"), the same text a BQL categoryMask column prints. A mask is a comma list of
// category numbers; a text that does not read as one is an unreadable mask, never a guess.

const fieldCategoryMask = "c"

// maskRead is what one component's own categoryMask slot says: cats when set, why when it could not be read.
type maskRead struct {
	cats []int
	why  string
}

// appliedMask is the mask in force at a path: from is the path whose mask it is. cats is nil with why set when
// none could be found or read.
type appliedMask struct {
	cats      []int
	from, why string
}

// maskWalker reads category masks along the path of a component, each component once.
type maskWalker struct {
	t       *Tools
	own     map[string]maskRead
	applied map[string]appliedMask
}

func newMaskWalker(t *Tools) *maskWalker {
	return &maskWalker{t: t, own: map[string]maskRead{}, applied: map[string]appliedMask{}}
}

// maskOfNode reads the category mask a component's load node carries in its "c" field.
func maskOfNode(node *pyjson.Object) maskRead {
	if node == nil {
		return maskRead{}
	}
	v, ok := node.Get(fieldCategoryMask)
	if !ok {
		return maskRead{}
	}
	text, isText := v.(string)
	if !isText {
		return maskRead{why: "its value is not text"}
	}
	cats, err := parseMask(text)
	if err != nil {
		return maskRead{why: err.Error()}
	}
	return maskRead{cats: cats}
}

// parseMask reads a category mask text such as "{2}", "3,5" or "{}": the category numbers in it, none for an
// empty, "null" or "{}" text.
func parseMask(text string) ([]int, error) {
	t := strings.TrimSpace(text)
	if t == "" || t == "null" {
		return nil, nil
	}
	t = strings.TrimSuffix(strings.TrimPrefix(t, "{"), "}")
	var cats []int
	for _, tok := range strings.FieldsFunc(t, func(r rune) bool { return r == ',' || r == ';' || r == ' ' }) {
		n, err := strconv.Atoi(tok)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("the mask text %s is not a list of category numbers", pyjson.StrRepr(text))
		}
		cats = append(cats, n)
	}
	return cats, nil
}

// ownMask is the categoryMask of the component at path, loaded once (one level: its slots).
func (w *maskWalker) ownMask(path string) (maskRead, error) {
	if m, ok := w.own[path]; ok {
		return m, nil
	}
	nodes, err := w.t.Ctx.Session.Client.(Client).LoadTree(bql.StationSlot+path, 1, box.LoadOptions{})
	m := maskRead{}
	switch {
	case err != nil && failsCall(err):
		return maskRead{}, err
	case err != nil:
		m.why = "could not be read: " + err.Error()
	default:
		m = maskOfNode(box.Node(nodes, ""))
	}
	w.own[path] = m
	return m, nil
}

// appliedAt is the mask in force at path: its own, else the nearest ancestor's up to the root.
func (w *maskWalker) appliedAt(path string) (appliedMask, error) {
	if a, ok := w.applied[path]; ok {
		return a, nil
	}
	own, err := w.ownMask(path)
	if err != nil {
		return appliedMask{}, err
	}
	var a appliedMask
	switch {
	case own.why != "":
		a = appliedMask{from: path, why: fmt.Sprintf("the category mask of %s %s", path, own.why)}
	case len(own.cats) > 0:
		a = appliedMask{cats: own.cats, from: path}
	case path == "/":
		a = appliedMask{why: "no category mask is set from the component up to the root, so none applies (the station sent none)"}
	default:
		parent := path[:strings.LastIndex(path, "/")]
		if parent == "" {
			parent = "/"
		}
		if a, err = w.appliedAt(parent); err != nil {
			return appliedMask{}, err
		}
	}
	w.applied[path] = a
	return a, nil
}
