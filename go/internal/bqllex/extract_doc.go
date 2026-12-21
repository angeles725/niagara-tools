package bqllex

import (
	"archive/zip"
	"bytes"
	"html"
	"io"
	"regexp"
	"strings"
)

var (
	xmlAttr   = regexp.MustCompile(`="([^"]*bql:[^"]*)"`)
	inlineMd  = regexp.MustCompile("`([^`\n]+)`")
	fenceOpen = regexp.MustCompile("^\\s*```\\s*([A-Za-z]*)")
	holder    = regexp.MustCompile(`…|\.\.\.|<[A-Za-z][^<>]*>`)
)

// illustrative is whether a query of a guide is a sketch and no query: it holds an ellipsis or a <placeholder>, or
// a quote it never closes (the span stops at the Java string's own closing quote).
func illustrative(q string) bool {
	if holder.MatchString(q) {
		return true
	}
	var quote rune
	for _, c := range q {
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		}
	}
	return quote != 0
}

// sketches moves a guide's illustrative queries from the queries to the skipped count.
func sketches(f Found) Found {
	var g Found
	g.Dynamic = f.Dynamic
	for _, q := range f.Queries {
		if illustrative(q.Text) {
			g.Dynamic++
		} else {
			g.Queries = append(g.Queries, q)
		}
	}
	return g
}

// fromXML reads the attribute values of a .bog or .px that hold a bql: ORD. A .bog is XML or a zip of it; the XML
// entities of a value (&apos; &quot; &lt; &#10;) are read before the query is lexed.
func fromXML(path string, data []byte) Found {
	if r, err := zip.NewReader(bytes.NewReader(data), int64(len(data))); err == nil {
		var f Found
		for _, e := range r.File {
			if rc, err := e.Open(); err == nil {
				body, _ := io.ReadAll(rc)
				rc.Close()
				g := fromXMLText(path, string(body))
				f.Queries, f.Dynamic = append(f.Queries, g.Queries...), f.Dynamic+g.Dynamic
			}
		}
		return f
	}
	return fromXMLText(path, string(data))
}

func fromXMLText(path, src string) Found {
	var f Found
	for _, m := range xmlAttr.FindAllStringSubmatchIndex(src, -1) {
		if q, ok := queryOf(html.UnescapeString(src[m[2]:m[3]]), false); ok {
			f.Queries = append(f.Queries, Query{File: path, Line: 1 + strings.Count(src[:m[2]], "\n"), Text: q,
				Shape: shapeError(q, use{ord: true, whole: true})})
		}
	}
	return f
}

// fromMarkdown reads a guide: the Java and JavaScript of a fenced block as source (its literals), a fenced bql
// block as one query, and an inline `code` span that is a bql: ORD or a select.
func fromMarkdown(path, src string) Found { return sketches(markdown(path, src)) }

func markdown(path, src string) Found {
	var f Found
	lines := strings.Split(src, "\n")
	for i := 0; i < len(lines); i++ {
		m := fenceOpen.FindStringSubmatch(lines[i])
		if m == nil {
			for _, s := range inlineMd.FindAllStringSubmatch(lines[i], -1) {
				if q, ok := queryOf(s[1], true); ok {
					f.Queries = append(f.Queries, Query{File: path, Line: i + 1, Text: q,
						Shape: shapeError(q, use{ord: ordQuery.MatchString(s[1])})})
				}
			}
			continue
		}
		end := i + 1
		for end < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[end]), "```") {
			end++
		}
		body := strings.Join(lines[i+1:end], "\n")
		var g Found
		switch strings.ToLower(m[1]) {
		case "java":
			g = fromJava(path, body, i+1)
		case "js", "javascript":
			g = fromJS(path, body, i+1)
		case "bql":
			if q, ok := queryOf(strings.TrimSpace(body), true); ok {
				g.Queries = []Query{{File: path, Line: i + 2, Text: q, Shape: shapeError(q, use{whole: true})}}
			}
		}
		f.Queries, f.Dynamic = append(f.Queries, g.Queries...), f.Dynamic+g.Dynamic
		i = end
	}
	return f
}
