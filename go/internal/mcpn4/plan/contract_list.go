package plan

import "github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"

// AllSlots lists the slots typeSpec declares, of every kind (properties, actions, topics): its own
// contract first, then each supertype's, a slot a subtype redeclares listed once (the subtype's).
// A type not held yet is loaded first; *UnansweredType when the station leaves one out.
func (c *Contracts) AllSlots(typeSpec string) ([]*pyjson.Object, error) {
	var out []*pyjson.Object
	seen := map[string]bool{}
	for i := 0; i < maxSupertypes && typeSpec != ""; i++ {
		if err := c.Load([]string{typeSpec}); err != nil {
			return nil, err
		}
		e, _ := lookup(c.types, typeSpec)
		slots, _ := field(e, "c").([]any)
		for _, s := range slots {
			if slot, ok := s.(*pyjson.Object); ok {
				if name, _ := field(slot, "n").(string); !seen[name] {
					seen[name] = true
					out = append(out, slot)
				}
			}
		}
		typeSpec, _ = field(e, "p").(string)
	}
	return out, nil
}
