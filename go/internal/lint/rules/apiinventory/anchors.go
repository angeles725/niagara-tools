package apiinventory

import (
	"bytes"
	"encoding/xml"
	"io"
	"regexp"
	"strings"
)

var classHref = regexp.MustCompile(`^javax/baja/[A-Za-z0-9_./]+\.html$`)

// pageNames recognizes the generated allclasses-noframe list, not arbitrary HTML.
// RawToken tolerates the unpaired HTML link element in the head. It still requires a
// complete start tag and keeps comments separate from markup. Count a class only at </a>.
func pageNames(data []byte) ([]string, bool) {
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Entity = xml.HTMLEntity
	var names []string
	var hidden, href string
	var inItem bool
	for {
		token, err := d.RawToken()
		if err != nil {
			return names, err == io.EOF && hidden == "" && href == "" && !inItem
		}
		switch tag := token.(type) {
		case xml.StartElement:
			if hidden != "" {
				continue
			}
			switch tag.Name.Local {
			case "script", "style", "title", "textarea", "template":
				hidden = tag.Name.Local
			case "li":
				if inItem {
					return nil, false
				}
				inItem = true
			case "a":
				if !inItem {
					continue
				}
				for _, a := range tag.Attr {
					if a.Name.Local == "href" {
						if href != "" || !classHref.MatchString(a.Value) {
							return nil, false
						}
						href = a.Value
					}
				}
			}
		case xml.EndElement:
			if hidden != "" {
				if tag.Name.Local == hidden {
					hidden = ""
				}
				continue
			}
			switch tag.Name.Local {
			case "a":
				if href != "" {
					names = append(names, strings.ReplaceAll(strings.TrimSuffix(href, ".html"), "/", "."))
					href = ""
				}
			case "li":
				if href != "" {
					return nil, false
				}
				inItem = false
			}
		}
	}
}
