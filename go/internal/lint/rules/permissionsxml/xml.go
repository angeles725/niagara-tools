package permissionsxml

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// charsetReader decodes the non-UTF-8 encodings Niagara writes: ISO-8859-1 maps each byte to the rune of the same
// value, and US-ASCII is its subset. Any other declared encoding is an error (exit 3), never a raw pass-through.
func charsetReader(label string, r io.Reader) (io.Reader, error) {
	switch strings.ToLower(label) {
	case "iso-8859-1", "iso8859-1", "iso_8859-1", "latin1", "latin-1", "l1", "us-ascii", "ascii":
		b, err := io.ReadAll(r)
		if err != nil {
			return nil, err
		}
		var u strings.Builder
		u.Grow(len(b))
		for _, c := range b {
			u.WriteRune(rune(c))
		}
		return strings.NewReader(u.String()), nil
	}
	return nil, fmt.Errorf("unsupported encoding %q (UTF-8, ISO-8859-1 or US-ASCII)", label)
}

// request is an open <req-permission> or <opt-permission>: its line and the children seen so far.
type request struct {
	tag, name string
	line      int
	hasName   bool
	hasKey    bool
}

// checkXML parses one module-permissions.xml; a document that does not parse is an error (exit 3).
func checkXML(f *javasrc.File) ([]lint.Finding, error) {
	d := xml.NewDecoder(bytes.NewReader([]byte(strings.Join(f.Raw, "\n"))))
	// Niagara writes UTF-8, ISO-8859-1 or US-ASCII. encoding/xml reads UTF-8 itself; the other two are decoded
	// byte for byte (US-ASCII is a subset of ISO-8859-1), so a non-ASCII name prints as its character.
	d.CharsetReader = charsetReader
	doc := &document{path: f.Path}
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			// Mutation: PX-noroot -- an empty or comment-only file read as clean grants nothing and FAILs nothing
			if !doc.rooted {
				doc.add(lint.Fail, 1, "no root element: baja reads only a <permissions> root (NModule), so the file grants nothing")
			}
			return doc.out, nil
		}
		if err != nil {
			return doc.out, err
		}
		line, _ := d.InputPos()
		switch t := tok.(type) {
		case xml.StartElement:
			doc.open(t, line)
		case xml.CharData:
			if doc.child != "" {
				doc.text.Write(t)
			}
		case xml.EndElement:
			doc.close(t)
		}
	}
}

// document is what checkXML has read so far of one file.
type document struct {
	path   string
	out    []lint.Finding
	depth  int
	rooted bool // a root element was read
	req    *request
	child  string // the local name of the open child element of req
	text   strings.Builder
}

func (doc *document) add(sev lint.Severity, line int, msg string) {
	doc.out = append(doc.out, lint.Finding{Severity: sev, Path: doc.path, Line: line, Msg: msg})
}

// open checks a start tag: the root, a permission group's type, or the start of a request and its children.
func (doc *document) open(t xml.StartElement, line int) {
	doc.depth++
	doc.rooted = true
	name := t.Name.Local
	switch {
	case doc.depth == 1 && name != "permissions":
		doc.add(lint.Fail, line, fmt.Sprintf("root element <%s> is not <permissions>: baja reads only <permissions> (NModule), so every request is ignored", name))
	case name == "niagara-permission-groups":
		typ, ok := attr(t, "type")
		if !ok {
			doc.add(lint.Fail, line, "<niagara-permission-groups> has no type (station, workbench or all)")
		} else if !groupTypes[typ] {
			doc.add(lint.Fail, line, fmt.Sprintf("<niagara-permission-groups type=%q> is not station, workbench or all", typ))
		}
	case name == "req-permission" || name == "opt-permission":
		doc.req = &request{tag: name, line: line}
	case doc.req != nil && doc.depth > 0:
		doc.child = name
		doc.text.Reset()
	}
}

// close ends a request, with its WARN, or records its <name> or <purposeKey>.
func (doc *document) close(t xml.EndElement) {
	doc.depth--
	name := t.Name.Local
	switch {
	case doc.req != nil && name == doc.req.tag:
		if msg := doc.req.missing(); msg != "" {
			doc.add(lint.Warn, doc.req.line, msg)
		}
		doc.req = nil
	case doc.req != nil && name == doc.child:
		v := strings.TrimSpace(doc.text.String())
		if doc.child == "name" && v != "" {
			doc.req.hasName, doc.req.name = true, v
		}
		if doc.child == "purposeKey" && v != "" {
			doc.req.hasKey = true
		}
		doc.child = ""
	}
}

// missing words the WARN of a request without <name> or <purposeKey>, or "" when it has both.
func (r *request) missing() string {
	var what string
	switch {
	case !r.hasName && !r.hasKey:
		what = "<name> or <purposeKey>"
	case !r.hasName:
		what = "<name>"
	case !r.hasKey:
		what = "<purposeKey>"
	default:
		return ""
	}
	label := "<" + r.tag + ">"
	if r.name != "" {
		label += " " + r.name
	}
	return label + " has no " + what + " (both <name> and <purposeKey> are required)"
}

func attr(e xml.StartElement, name string) (string, bool) {
	for _, a := range e.Attr {
		if a.Name.Local == name {
			return a.Value, true
		}
	}
	return "", false
}
