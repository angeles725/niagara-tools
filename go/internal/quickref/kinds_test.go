package quickref

import "testing"

// The data-access card reads one scaffold tree, rpc-endpoint's, and says so; the dashboard also reads its guide.
func TestTheDataAccessCardReadsTheRpcEndpointTree(t *testing.T) {
	cards := miniCards(t)
	d := cards["data-access"]
	for _, want := range []string{
		"scaffold-module.sh <Module> <out-dir> --vendor <Vendor> --type rpc-endpoint", "--profiles rt ", "--mode C",
		"From `scaffold-module.sh --type rpc-endpoint`", "B<Module>Endpoint.java",
		"[data-access.md](../types/data-access.md)", "# Quick reference — data-access module\n",
		"lint-data-only.sh"} {
		if !line(d, want) {
			t.Errorf("data-access card lacks %q:\n%s", want, d)
		}
	}
	if line(d, "--type servlet-data") || line(d, "--type bajascript-data") || line(d, "no scaffold yet") ||
		line(d, "<Module>-ux") || line(d, "lint-embed-only") {
		t.Errorf("data-access card names another scaffold type, a part or lint of another kind:\n%s", d)
	}
	if !line(cards["dashboard"], "lint-data-only.sh") || line(cards["library"], "lint-data-only") {
		t.Error("the data-access guide's lint is not on the cards of the kinds that read the guide only")
	}
}

// The third-party card lists the wrapper part and the consumer part, each with its own package line, and builds rt.
func TestTheThirdPartyCardListsBothParts(t *testing.T) {
	cards := miniCards(t)
	c := cards["third-party"]
	for _, want := range []string{
		"scaffold-module.sh <Module> <out-dir> --vendor <Vendor> --type third-party", "--profiles rt ", "--mode C",
		"- `<Module>/<Module>-rt/src/com/<vendor>/<Module>/` — model/<Module>Wrapper.java\n",
		"- `<Module>/<Module>Consumer-rt/` — <Module>Consumer-rt.gradle.kts, module-include.xml\n",
		"- `<Module>/<Module>Consumer-rt/src/com/<vendor>/<Module>Consumer/` — model/<Module>ConsumerUse.java\n",
		"- `<Module>/<Module>Consumer-rt/srcTest/` — 1 file\n", "- `<Module>/<Module>-rt/third-party/` — ",
		"[third-party-libraries.md](../types/third-party-libraries.md)", "lint-embed-only.sh"} {
		if !line(c, want) {
			t.Errorf("third-party card lacks %q:\n%s", want, c)
		}
	}
	if line(c, "--profiles rt,") || line(c, "<Module>Consumer-rt/src/com/<vendor>/<Module>/") ||
		line(c, "lint-data-only") {
		t.Errorf("third-party card has a profile, a package line or a lint it should not:\n%s", c)
	}
	if !line(cards["library"], "lint-embed-only.sh") {
		t.Error("the library card lost the lint of third-party-libraries.md, which it also reads")
	}
}

// A Java package tree is one line from the module's own package, whatever the module's name ends in.
func TestCollapseRootKeepsThePackageOfEachModule(t *testing.T) {
	const (
		rt  = "<Module>/<Module>-rt/src/com/<vendor>/<Module>"
		con = "<Module>/<Module>Consumer-rt/src/com/<vendor>/<Module>Consumer"
	)
	for dir, want := range map[string]string{
		rt + "/model": rt, rt: rt, con + "/model": con,
		"<Module>/<Module>-ux/src/rc/js":                          "<Module>/<Module>-ux/src/rc",
		"<Module>/<Module>-rt/srcTest/test/com/<vendor>/<Module>": "<Module>/<Module>-rt/srcTest",
		"<Module>/<Module>-rt":                                    "",
	} {
		if got := collapseRoot(dir); got != want {
			t.Errorf("collapseRoot(%q) = %q, want %q", dir, got, want)
		}
	}
}
