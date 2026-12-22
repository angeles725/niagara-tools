package writeops

import (
	"strconv"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/ord"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// copySource is one source component as n4_copy_component and n4_replicate_points capture it:
// the loaded tree, its type contracts, the configured body every copy adds, the nodes left out,
// the links found inside it (never copied) and the secret slots (never copied).
type copySource struct {
	name     string
	root     *pyjson.Object
	ct       *plan.Contracts
	body     *pyjson.Object
	stripped []strippedNode
	links    int
	secrets  []string
}

// loadCopySource loads child source of parentOrd one level deeper than CopyDepth (anything there
// means a copy would be partial, refused) and strips it to its configured body. parentNodes is
// parentOrd loaded one level deep, where source must exist.
func loadCopySource(c plan.Client, parentOrd, source string, parentNodes *pyjson.Object) (*copySource, error) {
	if box.Node(parentNodes, source) == nil {
		return nil, plan.ToolError("component " + pyjson.StrRepr(source) + " not found under " + parentOrd)
	}
	childOrd, err := ord.ChildOrd(parentOrd, source)
	if err != nil {
		return nil, err
	}
	_, nodes, err := plan.Handle(c, childOrd, CopyDepth+1)
	if err != nil {
		return nil, err
	}
	root := box.Node(nodes, "")
	if treeDepth(root) > CopyDepth {
		return nil, plan.ToolError(pyjson.StrRepr(source) + " is deeper than the copy depth (" +
			strconv.Itoa(CopyDepth) + " levels): a copy would miss part of it; copy a smaller component")
	}
	ct, err := copyContracts(c, root)
	if err != nil {
		return nil, err
	}
	hideBoundConfigs(root)
	body, stripped, s, err := configured(ct, root)
	if err != nil {
		return nil, err
	}
	return &copySource{source, root, ct, body, stripped, len(s.links), s.secrets}, nil
}

// hideBoundConfigs hides each templateConfig slot in the tree of root that a ConfigBinding copies to a
// secret slot: a copy leaves it out like the secret itself.
func hideBoundConfigs(root *pyjson.Object) {
	byHandle, configs := map[string]*pyjson.Object{}, []*pyjson.Object{}
	var walk func(n *pyjson.Object)
	walk = func(n *pyjson.Object) {
		if h, ok := get(n, "h").(string); ok {
			byHandle["h:"+h] = n
		}
		if get(n, "t") == templateConfigType {
			configs = append(configs, n)
		}
		for _, k := range objects(get(n, "s")) {
			walk(k)
		}
	}
	walk(root)
	for _, cfg := range configs {
		for _, b := range objects(get(cfg, "s")) {
			text := func(n string) string { s, _ := get(kidNamed(b, n), "v").(string); return s }
			held := kidNamed(cfg, text("sourceSlot"))
			if get(b, "t") != configBindingType || held == nil || get(held, "v") == "" {
				continue
			}
			to, typ := text("targetSlot"), any(nil)
			if target := byHandle[text("targetOrd")]; target != nil {
				typ = get(kidNamed(target, to), "t")
			}
			if box.SecretSlot(to, typ) {
				box.Hide(held)
			}
		}
	}
}

// leftOutNotes are the notes of the links and secrets a copy does not carry.
func (s *copySource) leftOutNotes() []any {
	out := secretNote(s.secrets, "NOT copied, each copy keeps the default (set them by hand)")
	if s.links == 0 {
		return out
	}
	return append(out, strconv.Itoa(s.links)+" link(s) inside "+pyjson.StrRepr(s.name)+
		" are not copied: create them on each copy with n4_create_link")
}
