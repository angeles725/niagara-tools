package writeops

// The slot flags of a removed subtree (issue #1818). The add ops that re-create it carry none but
// the top slot's, and a rollback sets none: it only lists what did not come back.

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// slotFlags is {path, f} of every flagged slot below the top of a loaded subtree, those the body
// does not carry included (a link and its slots): the token covers them.
func slotFlags(nodes *pyjson.Object) (out []any) {
	for _, path := range nodes.Keys() {
		if f, _ := get(box.Node(nodes, path), "f").(string); path != "" && f != "" {
			out = append(out, obj("path", path, "f", f))
		}
	}
	return out
}

// flagParts is the validated {path, f} entries of a recorded "slot_flags"; none when absent.
func flagParts(recorded any) ([]any, error) {
	entries, ok := recorded.([]any)
	ok = ok || recorded == nil
	for _, x := range entries {
		path, isPath := get(asObj(x), "path").(string)
		_, isFlags := get(asObj(x), "f").(string)
		if ok = ok && isPath && isFlags; ok && path != "" {
			for _, part := range strings.Split(path, "/") {
				if _, err := plan.ExistingName("path", part); err != nil {
					return nil, err
				}
			}
		}
	}
	if !ok {
		return nil, plan.ToolError("batch records malformed slot flags: refusing")
	}
	return entries, nil
}

// flagsLost reads what the first add re-created: {path, flags} of each recorded flag it does not
// hold.
func flagsLost(c plan.Client, p *plan.Planned, d *rollbackData, replies []any) (lost []any, err error) {
	if len(d.flags) == 0 {
		return nil, nil
	}
	base, err := topCreated(p, d, replies)
	if err != nil {
		return nil, err
	}
	parent, leaf := rpartition(base[0])
	above, err := c.LoadTree(parent, 1, box.LoadOptions{}) // holds the flags of the component's own slot
	if err != nil {
		return nil, err
	}
	below, err := c.LoadTree(base[0], SnapshotDepth+1, box.LoadOptions{})
	if err != nil {
		return nil, err
	}
	for _, e := range d.flags {
		path, want := pyjson.Str(get(asObj(e), "path")), pyjson.Str(get(asObj(e), "f"))
		nodes, at, where := below, path, base[0]+"/"+path
		if path == "" {
			nodes, at, where = above, leaf, base[0]
		}
		if have, _ := get(box.Node(nodes, at), "f").(string); !sameFlags(have, want) {
			lost = append(lost, obj("path", where, "flags", want))
		}
	}
	return lost, nil
}
