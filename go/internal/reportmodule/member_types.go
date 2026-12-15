package reportmodule

// input is the directory a member reads.
type input int

const (
	inSrc      input = iota // <artifact>/src; a SKIP "no src/" row when it is not a directory
	inArtifact              // <artifact> itself (the module root for a module member), ungated
	inRc                    // <artifact>/src/rc; a SKIP "no src/rc/" row when it is not a directory
)

// verdict is the row a lint member adds after its relayed rows.
type verdict int

const (
	none     verdict = iota // no verdict row: the member's own rows speak
	rows                    // PASS "clean" when no row was relayed
	failRows                // PASS "clean" when no FAIL row was relayed (WARN rows do not block)
)

// member is one step of the report. A table member runs <toolbelt>/<script>.sh on its input and relays the
// rows filter f selects, then its verdict; an advisory one relays its WARN rows with a PASS verdict row and turns
// any non-zero exit into an ERROR row; a module member with a noSource text SKIPs on its own "no ... sources"
// exit 3; a table member's rows carry its script name as the check. A special member (special*.go) does its own
// rows and names its own checks (plano, vendor-floor, eslint, dup-keys, ...).
type member struct {
	script   string // toolbelt member, without .sh ("" for ESLint, which is not a toolbelt script)
	suffix   string // the artifact name must end with it ("" any artifact)
	in       input
	f        filter
	v        verdict
	advisory bool
	// modeAware: an advisory member whose rows FAIL in a `modularity: strict` module (lint-size), so its exit 1
	// with a FAIL row is relayed as FAIL; any other advisory member's exit 1 is an env fault.
	modeAware bool
	noSource  string
	// unreadable: an exit 3 whose output holds this text is a SKIP row carrying the member's own line, not an env
	// fault: the input is content the member cannot judge (a built jar that is not a zip), not a fault of the run.
	unreadable string
	// floor: a floor check (BUILD-LOOP §5): its FAIL rows can never be baselined (baseline.go).
	floor bool
	// home: the member takes the installation, `--niagara-home <dir>` before its input when report-module
	// was given one; without it the member reads NIAGARA_HOME from the environment it inherits.
	home bool
	// target: the member takes the build's Niagara version, `--version <x.y>` before its input; without --target-version it does
	// not run and prints no row (there is no version to judge against).
	target bool
	// noIndex: the member needs the type index of the target version (toolbelt/type-index.sh), and its exit 4 ("type index not
	// available, run type-index") is a SKIP row, not an env fault: a module built where nothing indexed the install is still reported.
	noIndex bool
	// onDoc: the member also runs on a -doc artifact (help pages only: no Java, no rc, no types). Every other
	// member without a suffix is skipped there, one SKIP row in all (docPartNote), not an env fault per lint.
	onDoc   bool
	special func(r *report, a artifact)
}

// ntplScript is the template lint: a module member that needs the installation to know the stock modules.
const ntplScript = "lint-ntpl-manifest-deps"

// artifact is what a member runs on: a profile artifact (its directory name labels the rows) or, for the
// once-per-module members, the module root labelled "(module)".
type artifact struct{ name, dir string }
