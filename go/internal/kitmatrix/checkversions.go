package kitmatrix

import "strings"

func checkVersions(d versionData, kit string) problems {
	var p problems
	cited := func(who string, cites []cite) {
		if len(cites) == 0 {
			p.add("%s: no citation", who)
		}
		for _, c := range cites {
			if c.Contains == "" {
				p.add("%s: a citation of %s needs contains", who, c.File)
			}
			p.file(who, kit, c.File, c.Contains)
		}
	}
	for _, l := range d.Lines {
		cited(l.Line, l.Cites)
	}
	for _, f := range d.Differences {
		cited(f.Since+" "+f.Change, f.Cites)
	}
	for _, c := range d.CVEs {
		p.cve(c)
	}
	return p
}

func (p *problems) cve(c cve) {
	if !strings.HasPrefix(c.ID, "CVE-") {
		p.add("%q: not a CVE identifier", c.ID)
	}
	if c.Checked == "" {
		p.add("%s: no date checked", c.ID)
	}
	if len(c.Sources) == 0 {
		p.add("%s: no source URL", c.ID)
	}
	for _, s := range c.Sources {
		if !strings.HasPrefix(s, "https://") {
			p.add("%s: source %q is not an https URL", c.ID, s)
		}
	}
	if len(c.Ranges) == 0 {
		p.add("%s: no affected range", c.ID)
	}
	for _, r := range c.Ranges {
		if _, ok := parseVersion(r.Before); !ok || r.Line == "" {
			p.add("%s: a range needs line and before", c.ID)
		}
		if r.Fixed == "" && r.Note == "" {
			p.add("%s: a range with no fixed version needs a note", c.ID)
		}
	}
}
