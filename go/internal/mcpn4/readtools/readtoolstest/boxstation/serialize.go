package boxstation

// serialize is a node as a BOX body to depth, omitting slots at their type default that have no
// flags.
func serialize(n *Node, depth int, isRoot bool) map[string]any {
	out := map[string]any{"nm": "p"}
	if n.Type != "" { // a station leaves the type out of a frozen slot at its declared type
		out["t"] = n.Type
	}
	if !isRoot {
		out["n"] = n.Name
	}
	if n.Handle != "" {
		out["h"] = n.Handle
	}
	if n.Value != nil {
		out["v"] = n.Value
	}
	if n.Display != "" {
		out["d"] = n.Display
	}
	if n.Flags != "" {
		out["f"] = n.Flags
	}
	if n.CategoryMask != "" {
		out["c"] = n.CategoryMask
	}
	if depth > 0 {
		var kids []any
		for _, c := range n.Children {
			if d, ok := defaults[c.Type]; c.AtDefault || ok && c.Value == d && c.Flags == "" {
				continue
			}
			kidDepth := depth - 1
			if c.Type == "baja:Relation" { // a struct the station sends whole with its component
				kidDepth = 1
			}
			kids = append(kids, serialize(c, kidDepth, false))
		}
		if len(kids) > 0 {
			out["s"] = kids
		}
	}
	return out
}
