package stubcompile

import (
	"strings"
	"testing"
)

// A template group that imports a sibling shared module (templates/kit-common) compiles with the module's sources on
// its source path; an API the shared module lacks still fails, and the module's own files are still compiled.
func TestTemplateImportingTheSharedModuleCompiles(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	const common = "templates/kit-common/kitCommon/kitCommon-rt/src/com/x/kitCommon/model/Cells.java"
	r.source(common, "package com.x.kitCommon.model;\npublic final class Cells {\n"+
		"  public static String quote(String s) { return \"'\" + s; }\n}\n")
	use := func(call string) string {
		return "package com.x.t;\nimport com.x.kitCommon.model.Cells;\n" +
			"public class A { String f() { return Cells." + call + "; } }\n"
	}
	r.source("templates/t/src/com/x/t/A.java", use(`quote("a")`))
	code, out, errOut := r.run(nil)
	if code != ExitOK || !strings.Contains(out, "files: 2 compile in 2 groups") {
		t.Fatalf("exit = %d, want 0 (the template compiles against kitCommon's sources)\n%s%s", code, out, errOut)
	}
	r.source("templates/t/src/com/x/t/A.java", use(`quoteAll("a")`))
	code, out, _ = r.run(nil)
	if code != ExitFailed || !strings.Contains(out, "FAIL file:"+kit+"/templates/t/src/com/x/t/A.java") ||
		!strings.Contains(out, "quoteAll") || strings.Contains(out, "does not exist") {
		t.Errorf("exit = %d, want 1 naming quoteAll only\n%s", code, out)
	}
	r.source(common, "package com.x.kitCommon.model;\npublic final class Cells { int x = nope; }\n")
	if code, out, _ = r.run(nil); code != ExitFailed || !strings.Contains(out, "FAIL file:"+kit+"/"+common) {
		t.Errorf("exit = %d, want the shared module's own file to fail\n%s", code, out)
	}
}

func TestFixtureDoesNotSeeTheSharedModule(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.source("templates/kit-common/kitCommon/kitCommon-rt/src/com/x/kitCommon/model/Cells.java",
		"package com.x.kitCommon.model;\npublic final class Cells { }\n")
	r.source("fixtures/F/F-rt/src/A.java", "import com.x.kitCommon.model.Cells;\npublic class A { Cells c; }\n")
	if code, out, _ := r.run(nil); code != ExitFailed || !strings.Contains(out, "does not exist") {
		t.Errorf("exit = %d, want a fixture's kitCommon import to fail\n%s", code, out)
	}
}
