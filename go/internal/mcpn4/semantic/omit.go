package semantic

// OmitDeviceEquip leaves out the entities whose equip marker of namespace ns is only implied (a
// device, which the dictionary's rules make an equip without anyone tagging it) and the relations
// that name one of them, so no row refers to a row that is not there. It returns the entities kept
// and how many entities and relations it left out.
func OmitDeviceEquip(entities []Entity, ns string) (kept []Entity, equips, relations int) {
	left := map[string]bool{} // ORDs and h:<handle> of the entities left out
	for _, e := range entities {
		if onlyImpliedEquip(e, ns) {
			left[e.Ord] = true
			if e.Handle != "" {
				left["h:"+e.Handle] = true
			}
		}
	}
	for _, e := range entities {
		if left[e.Ord] {
			equips++
			continue
		}
		var rels []Relation
		for _, r := range e.Relations {
			if left[r.Endpoint] || left[tailORD(r.Endpoint)] {
				relations++
				continue
			}
			rels = append(rels, r)
		}
		e.Relations = rels
		kept = append(kept, e)
	}
	return kept, equips, relations
}

// onlyImpliedEquip is whether e has the equip marker of ns, and only as an implied tag.
func onlyImpliedEquip(e Entity, ns string) bool {
	for _, t := range e.Tags {
		if t.ID == ns+":equip" {
			return e.Implied[t.ID]
		}
	}
	return false
}

// tailORD is an endpoint without a leading local:| or station:| scheme.
func tailORD(end string) string {
	for _, p := range []string{"local:|", "station:|"} {
		if len(end) > len(p) && end[:len(p)] == p {
			end = end[len(p):]
		}
	}
	return end
}
