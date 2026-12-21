package typeindex

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"
)

// A .bajadoc file is XML: <bajadoc><class qualifiedName=...> with <extends><type class=.../></extends> and one
// <property>, <action> or <topic> element per frozen slot, with its flags letters. Only names, classes and flags are
// read; descriptions and tags are not.

// slotType is where a slot's value class sits under the class element: a property's <type>, the <type> of an action's
// first <parameter>, the <type> of a topic's <eventType>.
var slotType = map[string]string{
	"property": "property/type", "action": "action/parameter/type", "topic": "topic/eventType/type",
}

func attr(t xml.StartElement, name string) string {
	for _, a := range t.Attr {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

// parseBajadoc adds the class of one .bajadoc to x; a file with no <class> adds nothing.
func parseBajadoc(data []byte, x *Index) error {
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Strict = false
	var (
		path       []string
		name, kind string
		typed      bool
		cur        string
		c          Class
	)
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			path = append(path, t.Name.Local)
			rel := strings.Join(path[min(2, len(path)):], "/")
			switch {
			case len(path) == 2 && path[1] == "class":
				cur, c = attr(t, "qualifiedName"), Class{Slots: map[string]Slot{}}
			case rel == "extends/type" && c.Super == "":
				c.Super = attr(t, "class")
			case len(path) == 3 && slotType[path[2]] != "":
				name, kind, typed = attr(t, "name"), path[2], false
				if name != "" {
					c.Slots[name] = Slot{Kind: kind, Flags: bajadocFlags(t)}
				}
			case kind != "" && !typed && name != "" && (rel == slotType[kind] || rel == parameterized(kind)):
				s := c.Slots[name]
				s.Type = attr(t, "class")
				c.Slots[name] = s
				typed = true
			}
		case xml.EndElement:
			if len(path) == 2 && path[1] == "class" && cur != "" {
				if len(c.Slots) == 0 {
					c.Slots = nil
				}
				x.Classes[cur] = c
				cur = ""
			}
			if len(path) == 3 {
				kind, name = "", ""
			}
			path = path[:len(path)-1]
		}
	}
}

// parameterized is the path of a slot's value type when it is generic: the <type> element becomes <parameterizedType>.
func parameterized(kind string) string {
	return strings.TrimSuffix(slotType[kind], "type") + "parameterizedType"
}
