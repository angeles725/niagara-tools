// Package registrymerge is the git merge driver of go/internal/mcpn4/registry/registry.json: a
// three-way merge by tool name that keeps every tool entry as the text block the file holds.
//
// A line merge cannot do this: two batches that each append a tool conflict on the same lines, and
// the order of the read list is the order of tools/list. Per tool the driver takes theirs when theirs
// changed it from the base and ours otherwise; tools new in theirs go after ours' own additions.
// It refuses (the caller exits non-zero and leaves the conflict) when a side changed `server` or
// `cli`, when a tool was removed or added differently, or when a document is not valid JSON.
package registrymerge

import (
	"encoding/json"
	"fmt"
	"strings"
)

// block is one tool entry: its name, its text lines (without the trailing comma) and its decoded value.
type block struct {
	name  string
	lines []string
	val   any
}

// seg is a run of fixed text lines, or (list != "") the tool list that follows it.
type seg struct {
	text []string
	list string
}

// doc is a registry.json split into fixed text and the tool lists, in file order.
type doc struct {
	segs  []seg
	lists map[string][]block
	top   map[string]any
}

var listOpeners = map[string]string{` "read_tools": [`: "read_tools", ` "write_tools": [`: "write_tools"}

// parse splits text. Tool entries start at a line "  {" and end at "  }" or "  },"; a list ends at a
// line starting with " ]". The whole text must also be valid JSON.
func parse(text string) (*doc, error) {
	d := &doc{lists: map[string][]block{}}
	if err := json.Unmarshal([]byte(text), &d.top); err != nil {
		return nil, fmt.Errorf("not valid JSON: %v", err)
	}
	var cur, entry []string
	inList := ""
	for _, ln := range strings.Split(text, "\n") {
		switch {
		case inList == "" && listOpeners[ln] != "":
			d.segs = append(d.segs, seg{text: append(cur, ln)})
			inList, cur = listOpeners[ln], nil
			d.segs = append(d.segs, seg{list: inList})
			d.lists[inList] = nil
		case inList != "" && entry == nil && ln == "  {":
			entry = []string{ln}
		case entry != nil:
			entry = append(entry, ln)
			if ln == "  }" || ln == "  }," {
				entry[len(entry)-1] = "  }"
				b, err := newBlock(entry)
				if err != nil {
					return nil, err
				}
				d.lists[inList] = append(d.lists[inList], b)
				entry = nil
			}
		case inList != "" && strings.HasPrefix(ln, " ]"):
			inList, cur = "", []string{ln}
		case inList == "":
			cur = append(cur, ln)
		default:
			return nil, fmt.Errorf("unexpected line inside %s: %q", inList, ln)
		}
	}
	if inList != "" || entry != nil {
		return nil, fmt.Errorf("a tool list is not closed")
	}
	d.segs = append(d.segs, seg{text: cur})
	return d, nil
}

func newBlock(lines []string) (block, error) {
	var v struct {
		Name string `json:"name"`
	}
	text := strings.Join(lines, "\n")
	if err := json.Unmarshal([]byte(text), &v); err != nil || v.Name == "" {
		return block{}, fmt.Errorf("a tool entry has no name: %.40q", text)
	}
	var val any
	_ = json.Unmarshal([]byte(text), &val) // the first unmarshal proved it valid
	return block{name: v.Name, lines: lines, val: val}, nil
}

// render writes the document back: fixed text as is, every entry but the last of a list with a comma.
func render(d *doc, lists map[string][]block) []byte {
	var out []string
	for _, s := range d.segs {
		if s.list == "" {
			out = append(out, s.text...)
			continue
		}
		bs := lists[s.list]
		for i, b := range bs {
			ls := append([]string(nil), b.lines...)
			if i < len(bs)-1 {
				ls[len(ls)-1] += ","
			}
			out = append(out, ls...)
		}
	}
	return []byte(strings.Join(out, "\n"))
}
