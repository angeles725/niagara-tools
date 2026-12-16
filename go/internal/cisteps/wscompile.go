package cisteps

// WR5 needs the licensed installation, not the signature stubs. When a runner
// supplies it, a skipped test or an empty selection must not count as a build.
const wsCompileCmd = `[ -n "${WS_TEMPLATE_N4_HOME:-}" ] || { echo 'unchecked skip: WR5 requires WS_TEMPLATE_N4_HOME'; exit 0; }; ` +
	`result=$(bats --tap --print-output-on-failure --filter '^WR5:' tests/ws-placement-template.bats) || { echo "$result"; exit 1; }; ` +
	`echo "$result"; [[ "$result" == $'1..1\nok 1 WR5:'* && "$result" != *'# skip'* ]]`

func init() {
	const templates = "build-n4-module-kit/templates/"
	Gates = append(Gates, Gate{
		Name: "WR5 (compile ws-placement against Niagara)",
		Cmd:  wsCompileCmd,
		Triggers: []string{
			templates + "ws-placement/**/*.java",
			templates + "kit-common/kitCommon/kitCommon-rt/src/com/example/kitCommon/model/WsGrid.java",
			templates + "station-test/srcTest/test/com/example/ModuleA/BModuleAStationTestBase.java",
			"tests/ws-placement-template.bats", "go/internal/cisteps/wscompile.go",
		},
	})
}
