package cisteps

// The eslint gate (#1626): report-module's eslint rows run in CI, where the npm step installs the pinned eslint, and
// used to be skipped in a worktree without toolbelt/eslint/node_modules, so a template store over the function-length
// limit passed the pre-push and failed CI. scripts/lib/ci-local-eslint-gate.sh takes the shared install keyed by the
// package-lock.json hash (scripts/lib/ci-local-js.sh) and installs it, or fails naming the npm command; without node
// it prints an `unchecked skip:` line, which ci-local shows even on a pass. It lints the template and fixture
// artifacts.
const eslintGateName = "eslint (report-module eslint rows over the template and fixture artifacts, shared install)"

const eslintGateCmd = `[ -f scripts/lib/ci-local-eslint-gate.sh ] || ` +
	`{ echo "eslint: no scripts/lib/ci-local-eslint-gate.sh in this tree"; exit 0; }; ` +
	`bash scripts/lib/ci-local-eslint-gate.sh`

func init() {
	Gates = append(Gates, Gate{Name: eslintGateName, Cmd: eslintGateCmd, Triggers: []string{
		stubKit + "/templates/**/*.js", stubKit + "/fixtures/**/*.js", toolbelt + "eslint/**",
		toolbelt + "eslint.config.mjs", toolbelt + "eslint.module.config.mjs", "go/internal/reportmodule/eslint*.go",
		"scripts/lib/ci-local-js.sh", "scripts/lib/ci-local-eslint-gate.sh"}})
}
