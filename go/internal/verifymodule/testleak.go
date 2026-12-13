package verifymodule

import (
	"os"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/agentonincludesync"
	"github.com/angeles725/niagara-tools/go/internal/xmlsrc"
)

// testLeakCause is appended to the types FAIL row when its first missing class is a test type (#1491).
const testLeakCause = " (a test type: compileModuleTestJava added it to module-include.xml; revert it, types/moduleTest.md)"

// isTestType reports whether a declared class that has no class file in the jar is a test type: it sits in a
// package named test (test.com.acme.BX, com.acme.test.BX), or, with --src, the part's moduleTest-include.xml
// lists it. An unreadable or malformed moduleTest-include.xml is no evidence either way (the moduletest check
// reports it).
func (r *run) isTestType(class string) bool {
	if i := strings.LastIndex(class, "."); i > 0 {
		for _, seg := range strings.Split(class[:i], ".") {
			if seg == "test" {
				return true
			}
		}
	}
	if r.src == "" {
		return false
	}
	p := r.src + "/" + basename(r.jar.path, ".jar") + "/moduleTest-include.xml"
	data, err := os.ReadFile(p)
	if err != nil {
		return false
	}
	doc, err := xmlsrc.Parse(p, data)
	if err != nil {
		return false
	}
	for _, i := range doc.Find("type") {
		if c, _ := doc.Elements()[i].Attr("class"); c == class {
			return true
		}
	}
	return false
}

// testLeakMsg is the moduletest row of a production <type> that registers a test type: moving the line to
// moduleTest-include.xml is no fix (compileModuleTestJava appends it to module-include.xml again on the next
// test compile), so the row says to revert the file. It gives the same advice, in the same words, as
// agentonincludesync's TestLeak.Msg (#1510); only the file path in the git command differs.
func testLeakMsg(l agentonincludesync.TestLeak, pd string) string {
	return l.Class + ": test type in the production module-include.xml (" + l.Why + ") -- revert the line (`git checkout -- " +
		pd + "/module-include.xml`) after every moduleTest compile; moving it to moduleTest-include.xml does not stick, " +
		"compileModuleTestJava appends it again (types/moduleTest.md)"
}

// TestTypeLeaks is the check before a build (#1492): one line per production <type> of the module-include.xml
// of every part in parts that registers a test type (its class under srcTest/ or in moduleTest-include.xml),
// each ending with the git command that reverts the file. A part whose files cannot be read or parsed gives no
// line: the build and the gate after it report that. It reads files only.
func TestTypeLeaks(parts []string) []string {
	var lines []string
	for _, part := range parts {
		leaks, err := agentonincludesync.PartTestLeaks(part)
		if err != nil {
			continue
		}
		for _, l := range leaks {
			lines = append(lines, testLeakMsg(l, part))
		}
	}
	return lines
}
