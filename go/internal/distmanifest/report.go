package distmanifest

import (
	"fmt"
	"io"
	"strings"
	"unicode"
)

// Provenance is printed by --help and by every report: which names are read from code and which from a file.
const Provenance = `Element and attribute names are code-derived (Niagara 4.14.0.162: DistributionManifest.java:44-466,
  BundleManifest.java:60-260, BDependency.java:206-326, BBackupService.java:702-888) and
  not yet checked against a real backup .dist.
  Seen in real install-type .dist files (not backups): dist (name vendor version buildDate buildHost description
  absoluteElementPaths noStation osInstall reboot), dependencies/os|arch|nre|vm|model|part (name version rel vendor
  solvers installable), fileHandling/file|remove. There the version attribute is "version"; this reader takes
  "vendorVersion" first, then "version" (BDependency.java:324-326).
  Never seen in a real file: hostId, licenseMode, noRunningApp, reversibleEncoding*, dir, clean, platformUsers,
  and <dependency> module elements.`

// safe makes text from the file printable: control characters become "?" and long text is cut.
func safe(s string) string {
	r := []rune(s)
	if len(r) > 200 {
		r = append(r[:200], '…')
	}
	for i, c := range r {
		if unicode.IsControl(c) {
			r[i] = '?'
		}
	}
	return string(r)
}

func orNone(s string) string {
	if s == "" {
		return "(not in the manifest)"
	}
	return safe(s)
}

func depLine(d Dep) string {
	v := d.Version
	if v == "" {
		v = "-"
	}
	return fmt.Sprintf("%-7s %s  %s  %s", d.Kind, safe(d.Name), safe(v), safe(d.Rel))
}

// Write prints the manifest and the entry counts. It never prints an account name or a hash.
func Write(w io.Writer, m Manifest, c Counts) {
	p := func(f string, a ...any) { fmt.Fprintf(w, f+"\n", a...) }
	p("installable: %s (vendor %s, version %s)", orNone(m.Name), orNone(m.Vendor), orNone(m.Version))
	if m.Name != "backupdist" {
		p("note: the name is not backupdist, the name BBackupService writes (BBackupService.java:704); this may not be a backup")
	}
	p("host id: %s", orNone(m.HostID))
	p("licence mode: %s", orNone(m.LicenseMode))
	if os, ok := m.TargetOS(); ok {
		p("target OS: %s (%s)", strings.TrimSpace(safe(os.Name)+" "+safe(os.Version)), safe(os.Rel))
	} else {
		p("target OS: (no <os> dependency in the manifest)")
	}
	p("no running app: %v; reboot after install: %v", m.NoRunningApp, m.Reboot)
	p("dependencies (%d):", len(m.Deps))
	for _, d := range m.Deps {
		p("  %s", depLine(d))
	}
	p("platform accounts: %d (names and password hashes are never printed)", m.Accounts)
	p("directory rules (%d):", len(m.Rules))
	for _, r := range m.Rules {
		line := r.Kind + " " + safe(r.Name)
		if r.Replace != "" {
			line += " replace=" + safe(r.Replace)
		}
		if r.Clean {
			line += " clean (the installer empties it first)"
		}
		p("  %s", line)
	}
	clean := make([]string, 0, len(m.CleanDirs()))
	for _, d := range m.CleanDirs() {
		clean = append(clean, safe(d))
	}
	if len(clean) == 0 {
		clean = []string{"none"}
	}
	p("directories marked clean: %s", strings.Join(clean, ", "))
	p("entries: %d", c.Total)
	p("  *.hdb: %d", c.HDB)
	p("  *.adb: %d", c.ADB)
	p("  .kr: %d", c.KR)
	p("  keystore: %d", c.Keystore)
	if m.HasValidator {
		p("passphrase validator: present; the file cannot be installed without the passphrase (BBackupService.java:1413-1415, :1549-1566)")
	} else {
		p("passphrase validator: absent from the manifest")
	}
}

// WriteFacts prints the comparison with the target's facts.
func WriteFacts(w io.Writer, unmet []Unmet, skipped []Dep) {
	fmt.Fprintf(w, "unmet dependencies (%d):\n", len(unmet))
	for _, u := range unmet {
		sep := " "
		if u.Target == notOnTarget {
			sep = ": "
		}
		want := u.Dep.Version
		if want == "" {
			want = "-"
		}
		fmt.Fprintf(w, "  %s %s: file %s (%s), target%s%s\n", u.Dep.Kind, safe(u.Dep.Name), safe(want), safe(u.Dep.Rel), sep, safe(u.Target))
	}
	if len(skipped) > 0 {
		names := make([]string, len(skipped))
		for i, d := range skipped {
			names[i] = d.Kind + " " + safe(d.Name)
		}
		fmt.Fprintf(w, "not compared, the facts have no value for them (%d): %s\n", len(skipped), strings.Join(names, ", "))
	}
}
