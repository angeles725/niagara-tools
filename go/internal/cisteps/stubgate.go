package cisteps

// The stub-compile gate (#1571): the Java a template or fixture ships, and the java snippets of the guides, compile
// against signature-only stubs of a Niagara install (go/cmd/stub-gen, go/cmd/stub-compile). The stubs are generated
// from an install, never committed, so a tree without them reports "not available" in a line `ci-local` prints on a
// pass (`unchecked skip: ...`), and fails instead when KIT_REQUIRE_STUBS is set (a CI that provides the stubs).
// It is a local-only gate on purpose (#1626): main CI cannot run it. stub-gen reads the *.jar files of a Niagara
// install, which no hosted runner has and the repository does not hold; neither those jars nor stubs generated from
// them are committed (a signature-only set is a licence question nobody has settled). The pre-push runs it for every
// file stub-compile reads (the triggers below are exactly those inputs: the .java of templates/ and fixtures/, the
// fences of types/*.md, the baseline and the code of the gate), and ci.yml prints a notice that it is local-only
// (ciStubNoticeStep).
const ciStubNoticeStep = "stub-compile is a local-only gate*"

const stubGateName = "stub-compile (templates, fixtures and guide snippets against the Niagara stubs)"

const stubKit = "build-n4-module-kit"

const stubGateCmd = `[ -f scripts/lib/ci-local-stubs.sh ] || ` +
	`{ echo "stub-compile: no scripts/lib/ci-local-stubs.sh in this tree"; exit 0; }; bash scripts/lib/ci-local-stubs.sh`

func init() {
	Gates = append(Gates, Gate{Name: stubGateName, Cmd: stubGateCmd, Triggers: []string{
		stubKit + "/templates/**/*.java", stubKit + "/fixtures/**/*.java",
		stubKit + "/types/*.md", stubKit + "/stub-compile-baseline.txt",
		"go/internal/stubgen/**", "go/internal/stubcompile/**", "go/cmd/stub-gen/**", "go/cmd/stub-compile/**",
		"scripts/lib/ci-local-stubs.sh"}})
}
