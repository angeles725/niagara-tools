package cisteps

// The frontend-budget gate (#1578): toolbelt/frontend-budget.sh measures the MinimalDash fixture's page (poll cadence,
// visibility pause, overlapping reads, leaked subscriptions, script weight, time to first data) against the kit
// defaults, because the fixture's own poll once broke the kit's rules and no lint noticed (#1563). It runs when the
// fixture, the harness or the defaults change. Without node it prints an `unchecked skip:` line, which ci-local shows
// even on a pass, and passes.
const frontendBudgetGateName = "frontend-budget (the MinimalDash fixture measured against the kit defaults)"

const frontendBudgetGateCmd = `[ -f build-n4-module-kit/toolbelt/frontend-budget.sh ] || ` +
	`{ echo "frontend-budget: no toolbelt/frontend-budget.sh in this tree"; exit 0; }; ` +
	`command -v node > /dev/null 2>&1 || { echo "unchecked skip: frontend-budget: node is not on PATH: ` +
	`the MinimalDash fixture was not measured"; exit 0; }; ` +
	`bash build-n4-module-kit/toolbelt/frontend-budget.sh ` +
	`build-n4-module-kit/fixtures/MinimalDash/MinimalDash/MinimalDash-ux/src/rc`

func init() {
	Gates = append(Gates, Gate{Name: frontendBudgetGateName, Cmd: frontendBudgetGateCmd, Triggers: []string{
		stubKit + "/fixtures/MinimalDash/**", toolbelt + "frontend-budget.sh", toolbelt + "frontend-budget/**",
		stubKit + "/frontend-budget.defaults.json"}})
}
