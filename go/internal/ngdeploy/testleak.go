package ngdeploy

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/verifymodule"
)

// msgTestLeak heads the leaks of checkTestTypes; each line after it names the type, why it is a test type and
// the git command that puts the include file back.
const msgTestLeak = "a test type is registered in a production module-include.xml; nothing was backed up, built or copied:"

// checkTestTypes is the phase before the backup, slotomatic and gradlew: compileModuleTestJava (plugin 7.3.40,
// 7.6.22) appends every @NiagaraType class under srcTest/ to the production module-include.xml, and the next
// :jar ships them in module.xml. A leak in a part of the mode is exit 10 here, with no jar built and the station
// untouched (#1492).
func (d *deploy) checkTestTypes() int {
	var parts []string
	for _, profile := range profilesOf[d.raw[optMode]] {
		parts = append(parts, d.profileDir(profile))
	}
	leaks := verifymodule.TestTypeLeaks(parts)
	if len(leaks) == 0 {
		return proceed
	}
	fmt.Fprintf(d.s.Err, errorPrefix+msgTestLeak+"\n%s\n", strings.Join(leaks, "\n"))
	return ExitEnv
}
