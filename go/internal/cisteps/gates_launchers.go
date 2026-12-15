package cisteps

// Most toolbelt launchers repeat one stanza that differs only in the tool name; toolbelt/launchers.tsv lists them and
// toolbelt/gen-launchers.sh generates their body (#1551). Unlike the quick-reference cards, a hand edit of a generated
// body is a mistake the next regeneration would undo, so the check is hard: `gen-launchers.sh --check` names each
// launcher whose body differs from the table and a non-zero exit fails the run. The real-toolbelt test in
// internal/launchergen runs it in `go test` too, so CI fails the same edit.
const launchersCheckCmd = `[ -f build-n4-module-kit/toolbelt/gen-launchers.sh ] || ` +
	`{ echo "launchers: no toolbelt/gen-launchers.sh in this tree"; exit 0; }; ` +
	`bash build-n4-module-kit/toolbelt/gen-launchers.sh --check`

const launchersCheckName = "gen-launchers --check (a generated launcher body differs from toolbelt/launchers.tsv; " +
	"fix: toolbelt/gen-launchers.sh)"

func init() {
	Gates = append(Gates,
		Gate{Name: launchersCheckName, Cmd: launchersCheckCmd,
			Triggers: []string{toolbelt + "*.sh", toolbelt + "launchers.tsv", "go/cmd/launchergen/**",
				"go/internal/launchergen/**"}},
	)
}
