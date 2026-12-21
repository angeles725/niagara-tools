// Package thirdpartyjar is lint-third-party-jar: it reads a built module jar for what it embeds from other
// projects (types/third-party-libraries.md). A third-party package root is a package outside the module's own
// code (the <type> classes of its module.xml and any --own-package) and outside Niagara's. For each jar the lint
// FAILs a class above Java 8 (major version > 52, META-INF/versions/ not read), WARNs a root with no licence
// evidence (a pom.xml with <licenses> under META-INF/maven/<group>/, or a LICENSE or NOTICE file) and WARNs a
// common library (org/apache/commons, com/fasterxml/jackson, ...) embedded under its own name, which another
// module's copy or the boot parent shadows (first dependency wins, corpus B1117, B1125). It also WARNs a
// licence entry that still holds the scaffold's placeholder (report-module --ready FAILs it). It is a lint.RootRule:
// the root is a jar, a part root with build/libs, or a directory of jars. toolbelt/lint-third-party-jar.sh is the
// wrapper and its header is the user-facing contract.
package thirdpartyjar

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/jarversion"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rowpath"
	"github.com/angeles725/niagara-tools/go/internal/modulejars"
)

// Spec registers the rule. A root with no jar is the ERROR row (exit 3); n4lint --all leaves a RootRule out.
func Spec() lint.Spec {
	return lint.Spec{Root: rule{}, Mode: lint.Valued, Options: []string{ownOption}, ValuedStrict: true, Usage: usage,
		EmptyError: lint.EmptyRow{Msg: emptyRoot}, FileRoot: namedJar}
}

func namedJar(p string) bool { return strings.HasSuffix(strings.ToLower(p), modulejars.Suffix) }

type rule struct{ own []string }

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

// Configure keeps the --own-package values as slash packages.
func (r rule) Configure(a lint.Args) (lint.Configured, error) {
	for _, v := range a.Values[ownOption] {
		r.own = append(r.own, strings.Trim(strings.ReplaceAll(v, ".", "/"), "/"))
	}
	return r, nil
}

// jars are the jars of a root, in name order: the file itself; for a directory its build/libs, else the jars in it,
// else the build/libs of each part directory below it (a module root); a -sources or -javadoc jar holds no module code.
func jars(root string) ([]string, error) {
	if st, err := os.Stat(root); err == nil && st.Mode().IsRegular() {
		return []string{root}, nil
	}
	for _, dir := range []string{root + "/build/libs", root} {
		if out, err := jarsIn(dir); len(out) > 0 || err != nil && !os.IsNotExist(err) {
			return out, err
		}
	}
	var out []string
	entries, err := os.ReadDir(root)
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			part, perr := jarsIn(root + "/" + e.Name() + "/build/libs")
			out = append(out, part...)
			if perr != nil && !os.IsNotExist(perr) && err == nil {
				err = perr
			}
		}
	}
	return out, err
}

// jarsIn are the module jars directly in dir.
func jarsIn(dir string) ([]string, error) {
	names, err := modulejars.Regular(dir)
	var out []string
	for _, n := range names {
		if !strings.HasSuffix(n, "-sources.jar") && !strings.HasSuffix(n, "-javadoc.jar") {
			out = append(out, dir+"/"+n)
		}
	}
	return out, err
}

func (r rule) CheckRoot(root string) ([]lint.Finding, error) {
	list, err := jars(root)
	if err != nil {
		return nil, fmt.Errorf("cannot list %s: %s", rowpath.Display(root), jarversion.Reason(err))
	}
	if len(list) == 0 {
		return nil, lint.ErrEmptyRoot
	}
	var out []lint.Finding
	for _, j := range list {
		f, err := inspect(j, r.own)
		if err == nil {
			err = f.unread
		}
		if err != nil {
			return out, fmt.Errorf("cannot scan %s: %s", rowpath.Display(j), jarversion.Reason(err))
		}
		out = append(out, rows(rowpath.Display(j), f)...)
	}
	return out, nil
}

func plural(n int) string {
	if n == 1 {
		return "1 class"
	}
	return fmt.Sprintf("%d classes", n)
}

// rows are the findings of one jar: bytecode, licence, placeholder, then relocation.
func rows(jar string, f *facts) []lint.Finding {
	var out []lint.Finding
	roots := make([]string, 0, len(f.third))
	for r := range f.third {
		roots = append(roots, r)
	}
	sort.Strings(roots)
	for _, r := range roots {
		if g := f.third[r]; g.high > 0 {
			out = append(out, lint.Finding{Severity: lint.Fail, Path: jar + "!/" + g.first,
				Msg: fmt.Sprintf(versionMsg, g.major, plural(g.high), r)})
		}
	}
	if g := f.ownCode; g.high > 0 {
		out = append(out, lint.Finding{Severity: lint.Fail, Path: jar + "!/" + g.first,
			Msg: fmt.Sprintf(versionMsg, g.major, plural(g.high), "the module's own code")})
	}
	for _, r := range roots {
		if !f.covered(r) {
			out = append(out, lint.Finding{Path: jar, Msg: fmt.Sprintf(licenceMsg, r, plural(f.third[r].classes))})
		}
	}
	for _, e := range f.placeholders {
		out = append(out, lint.Finding{Path: jar + "!/" + e, Msg: fmt.Sprintf(placeholderMsg, Placeholder)})
	}
	for _, u := range unrelocated {
		n := 0
		for r, g := range f.third {
			if under(r, u) || under(u, r) {
				n += g.classes
			}
		}
		if n > 0 {
			out = append(out, lint.Finding{Path: jar, Msg: fmt.Sprintf(unrelocatedMsg, u, plural(n))})
		}
	}
	return out
}
