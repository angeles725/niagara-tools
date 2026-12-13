package buildmodule

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/verifymodule"
)

// msgTestLeak heads the leaks of checkTestTypes; each line after it names the type, why it is a test type and
// the git command that puts the include file back.
const msgTestLeak = "build.sh: FAIL — a test type is registered in a production module-include.xml; nothing was built and modules/ was not touched:"

// checkTestTypes is the step before slotomatic and gradle: compileModuleTestJava (plugin 7.3.40, 7.6.22) appends
// every @NiagaraType class under srcTest/ to the production module-include.xml, and the next :jar ships them in
// module.xml. A leak is exit 10 here, while no jar exists yet and modules/ is untouched, not at the verify gate
// after :jar installed the jar (#1492).
func (b *build) checkTestTypes() int {
	var parts []string
	for _, p := range b.profiles {
		parts = append(parts, b.profileDir(p))
	}
	leaks := verifymodule.TestTypeLeaks(parts)
	if len(leaks) == 0 {
		return proceed
	}
	b.warn("%s\n%s", msgTestLeak, strings.Join(leaks, "\n"))
	return ExitEnv
}
