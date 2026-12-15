package quickref

import "strings"

// commands are the lines a module of the kind runs, in order. The profiles are the parts the scaffold emits.
func commands(k Kind, parts []string) []string {
	profiles := strings.Join(parts, ",")
	out := []string{}
	if k.Scaffold != "" {
		out = append(out, "bash build-n4-module-kit/toolbelt/scaffold-module.sh <Module> <out-dir> --vendor <Vendor> --type "+k.Scaffold)
	}
	return append(out,
		"bash build-n4-module-kit/toolbelt/build.sh --profiles "+profiles+" <module-root> <Module> <niagara-home-mirror>",
		"bash build-n4-module-kit/toolbelt/verify-module.sh <built-jar>",
		"bash build-n4-module-kit/toolbelt/report-module.sh <module-root>/<Module>",
		"bash scripts/ng-deploy.sh --mode "+deployMode(parts),
	)
}

// deployMode is ng-deploy's mode for the parts a module has (CLAUDE.md § 1): rt only C, rt and ux A, rt and wb D.
func deployMode(parts []string) string {
	switch strings.Join(parts, ",") {
	case "rt,ux":
		return "A"
	case "rt,wb":
		return "D"
	}
	return "C"
}
