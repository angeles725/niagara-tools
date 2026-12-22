package verifymodule

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/xmlsrc"
)

func (r *run) typeCount() bool {
	pd, ok := r.srcOrSkip("typecount")
	if !ok {
		return true
	}
	inc := pd + "/module-include.xml"
	if !lint.IsFile(inc) {
		r.row("SKIP", "typecount", "no "+inc)
		return true
	}
	data, ok := r.readFile(inc)
	if !ok {
		return true
	}
	doc, err := xmlsrc.Parse(inc, data)
	if err != nil {
		r.envError(err.Error())
		return true
	}
	tn, sn := r.jar.typeCount(), itoa(len(doc.Find("type")))
	if itoa(tn) == sn {
		r.row("PASS", "typecount", fmt.Sprintf("jar declares %d types == module-include.xml", tn))
		return true
	}
	r.row("FAIL", "typecount", fmt.Sprintf("jar declares %d types, %s declares %s (stale build or missing slotomatic)", tn, inc, sn))
	return false
}

var rawFacetRe = rx(`BFacets\.make\(BFacets\.(MIN|MAX), *-?[0-9]`)

// facets, ord-literal, transient-operator and compact3-import read each file as bytes: the bash grep
// never printed a line with an encoding error or any line of a file holding a NUL byte, a silent PASS
// (declared difference, truth-bytes-hits).
func (r *run) facets() bool {
	pd, ok := r.srcDirOrSkip("facets")
	if !ok {
		return true
	}
	for _, f := range r.javaFiles(pd + "/src") {
		t, ok := r.text(f)
		if !ok {
			return true
		}
		if h := t.hits(rawFacetRe); len(h) > 0 {
			r.row("FAIL", "facets", "raw-number MIN/MAX facet (wrap in BDouble.make): "+f+":"+h[0])
			return false
		}
	}
	r.row("PASS", "facets", "no raw-number MIN/MAX facet under "+pd+"/src")
	return true
}

var (
	ordLiteralRe = rx(`"(station:|local:|slot:/)`)
	commentRe    = regexp.MustCompile(`(/\*|//)`)
)

func (r *run) ordLiteral() bool {
	pd, ok := r.srcDirOrSkip("ord-literal")
	if !ok {
		return true
	}
	warned := false
	for _, f := range r.javaFiles(pd + "/src") {
		t, ok := r.text(f)
		if !ok {
			return true
		}
		if strings.Contains(f, "/srcTest/") || (strings.Contains(basename(f, ".java"), "OrdConstants") && t.count(commentRe) > 0) {
			continue
		}
		for _, hit := range t.hits(ordLiteralRe) {
			if !strings.Contains(hit, "defaultValue") {
				r.row("WARN", "ord-literal", f+":"+hit)
				warned = true
			}
		}
	}
	if !warned {
		r.row("PASS", "ord-literal", "no hardcoded ORD literals under "+pd+"/src")
	}
	return true
}

// lineWarn is the shared body of the grep -n WARN checks: one row per hit, read as bytes (grep -a, see
// grepText.hits), else the PASS row. With
// bare, re is matched on the javasrc bare view (comments and literal contents blanked) and the row quotes
// the raw line.
func (r *run) lineWarn(check string, re *regexp.Regexp, bare bool, pass string) bool {
	pd, ok := r.srcDirOrSkip(check)
	if !ok {
		return true
	}
	warned := false
	for _, f := range r.javaFiles(pd + "/src") {
		v, ok := r.java(f)
		if !ok {
			return true
		}
		for i, ln := range v.raw.lines {
			match := ln
			if bare {
				match = v.bare[i]
			}
			if re.MatchString(match) {
				r.row("WARN", check, f+":"+itoa(i+1)+":"+display(ln))
				warned = true
			}
		}
	}
	if !warned {
		r.row("PASS", check, fmt.Sprintf(pass, pd))
	}
	return true
}

var (
	transientOpRe = rx(`TRANSIENT[^;]*OPERATOR|OPERATOR[^;]*TRANSIENT`)
	compact3Re    = rx(`import (java\.awt|javax\.swing|java\.sql)\.`)
)

// transientOperator matches the bare view: a TRANSIENT and OPERATOR in a comment or a string are no
// flags (the bash grepped the raw text; declared difference, truth-java-view).
func (r *run) transientOperator() bool {
	return r.lineWarn("transient-operator", transientOpRe, true, "no TRANSIENT+OPERATOR slot combination under %s/src")
}

func (r *run) compact3Imports() bool {
	if b := basename(r.jar.path, ".jar"); !strings.HasSuffix(b, "-rt") && !strings.HasSuffix(b, "-ux") {
		r.row("SKIP", "compact3-import", "not an -rt or -ux jar")
		return true
	}
	return r.lineWarn("compact3-import", compact3Re, false, "no Compact3 non-safe imports under %s/src")
}
