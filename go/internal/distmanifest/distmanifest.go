package distmanifest

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

const (
	exitUnmet = 1
	exitUsage = 3
	usage     = "usage: dist-manifest-report [--help] <file.dist> [--facts restore_facts.json]"
)

const help = usage + `

Reads a backup .dist (a zip) the user names and prints what its META-INF/dist.xml says: installable name, host id,
licence mode, target OS, every dependency, the NUMBER of platform accounts (never a name or a hash), the
directory rules and the directories marked clean, the counts of *.hdb, *.adb, .kr and keystore entries, and whether
the passphrase validator is present. Read-only: it reads the entry list and that one entry (capped at 8 MiB) and
extracts nothing; the file is untrusted input, and an entry name with .. or an absolute path refuses the file.

--facts FILE   JSON of the target's facts (the object issue #1301 proposes: host.osName, osVersion, architecture,
               nreVersion, vmVersion and modules as [{"name","version"}] or {"name": "version"}); every dependency
               the target does not meet is listed with the file's version and the target's. Brand, model, app and
               part dependencies have no field in it and are listed as not compared.

exit:  0 nothing unmet (or no --facts) · 1 something unmet · 3 usage, an unreadable or refused file, no META-INF/dist.xml

` + Provenance

// Main is the dist-manifest-report command.
func Main(args []string, s cli.Stdio) int {
	var file, facts string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--help" || a == "-h":
			fmt.Fprintln(s.Out, help)
			return 0
		case a == "--facts" && i+1 < len(args) && facts == "":
			i++
			facts = args[i]
		case a == "--facts":
			return badArgs(s, "--facts needs one file")
		case len(a) > 0 && a[0] == '-' || file != "":
			return badArgs(s, "unexpected argument "+safe(a))
		default:
			file = a
		}
	}
	if file == "" {
		return badArgs(s, "no .dist file given")
	}
	a, err := Read(file)
	if err != nil {
		return bad(s, err.Error())
	}
	m, err := Parse(a.Manifest)
	if err != nil {
		return bad(s, err.Error())
	}
	var f Facts
	if facts != "" {
		if f, err = LoadFacts(facts); err != nil {
			return bad(s, err.Error())
		}
	}
	Write(s.Out, m, CountEntries(a.Names))
	code := 0
	if facts == "" {
		fmt.Fprintln(s.Out, "dependencies not compared: no --facts given")
	} else {
		unmet, skipped := Compare(m, f)
		WriteFacts(s.Out, unmet, skipped)
		if len(unmet) > 0 {
			code = exitUnmet
		}
	}
	fmt.Fprintln(s.Out, Provenance)
	return code
}

// bad reports a file or facts problem (text from the file is made printable); badArgs also prints the usage line.
func bad(s cli.Stdio, msg string) int {
	fmt.Fprintln(s.Err, "dist-manifest-report: "+safe(msg))
	return exitUsage
}

func badArgs(s cli.Stdio, msg string) int {
	code := bad(s, msg)
	fmt.Fprintln(s.Err, usage)
	return code
}
