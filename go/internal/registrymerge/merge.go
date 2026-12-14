package registrymerge

import (
	"fmt"
	"reflect"
)

// Merge three-way merges registry.json texts by tool name; see the package comment.
func Merge(base, ours, theirs []byte) ([]byte, error) {
	var docs [3]*doc
	for i, in := range []struct {
		who  string
		text []byte
	}{{"base", base}, {"ours", ours}, {"theirs", theirs}} {
		d, err := parse(string(in.text))
		if err != nil {
			return nil, fmt.Errorf("%s is %v", in.who, err)
		}
		docs[i] = d
	}
	b, o, t := docs[0], docs[1], docs[2]
	for _, k := range []string{"server", "cli"} {
		if !reflect.DeepEqual(o.top[k], b.top[k]) || !reflect.DeepEqual(t.top[k], b.top[k]) {
			return nil, fmt.Errorf("server or cli changed (%s): merge by hand", k)
		}
	}
	merged := map[string][]block{}
	for _, list := range []string{"read_tools", "write_tools"} {
		bs, err := mergeList(b.lists[list], o.lists[list], t.lists[list])
		if err != nil {
			return nil, fmt.Errorf("%s: %v", list, err)
		}
		merged[list] = bs
	}
	return render(o, merged), nil
}

func index(bs []block) map[string]block {
	m := map[string]block{}
	for _, b := range bs {
		m[b.name] = b
	}
	return m
}

// mergeList is the per-tool rule: theirs when theirs changed it from the base, ours otherwise.
func mergeList(base, ours, theirs []block) ([]block, error) {
	bm, om, tm := index(base), index(ours), index(theirs)
	for n := range bm {
		if _, ok := tm[n]; !ok {
			return nil, fmt.Errorf("tool %s was removed by theirs: merge by hand", n)
		}
	}
	changed := func(n string) bool { return !reflect.DeepEqual(tm[n].val, bm[n].val) }
	var out []block
	for _, b := range ours {
		if _, inBase := bm[b.name]; inBase && changed(b.name) {
			b = tm[b.name]
		}
		out = append(out, b)
	}
	for n := range bm {
		if _, ok := om[n]; !ok && changed(n) {
			return nil, fmt.Errorf("tool %s was removed by ours and edited by theirs: merge by hand", n)
		}
	}
	prev := ""
	for _, b := range theirs {
		_, inBase := bm[b.name]
		if o, both := om[b.name]; !inBase && both {
			if !reflect.DeepEqual(o.val, b.val) {
				return nil, fmt.Errorf("tool %s was added differently on both sides: merge by hand", b.name)
			}
		} else if !inBase {
			out = insertAfter(out, b, prev, bm, tm)
		}
		prev = b.name
	}
	return out, nil
}

// insertAfter puts b after its predecessor prev (the end when prev is not in out), skipping over the
// entries ours added right there: append semantics, so ours' own additions stay first.
func insertAfter(out []block, b block, prev string, bm, tm map[string]block) []block {
	i := len(out)
	for j, o := range out {
		if o.name == prev && prev != "" {
			i = j + 1
			for i < len(out) && !has(bm, out[i].name) && !has(tm, out[i].name) {
				i++
			}
			break
		}
	}
	return append(out[:i], append([]block{b}, out[i:]...)...)
}

func has(m map[string]block, n string) bool { _, ok := m[n]; return ok }
