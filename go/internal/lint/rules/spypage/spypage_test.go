package spypage

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1290). spy-root-no-remove: a class that calls Spy.ROOT.add(name, ...) and has no
// Spy.ROOT.remove(name) of the same literal or constant in stopped(), serviceStopped() or a same-class method they call is a WARN row (the kit
// recipe as written is one; the same class with the remove is clean). spy-csrf-helper: a call of addCsrfToken, verifyNameAndCsrfToken or
// getNameWithoutCsrfToken. spy-mutation: a set<Upper>, .invoke(, .post(, System.gc(, Runtime.getRuntime().gc( or a file writer inside
// write(SpyWriter) of a class that extends Spy (or an anonymous Spy) or inside spy(SpyWriter); the same call outside a spy method, and
// super.spy(out) alone, are clean. A `// spy-page-ok: <reason>` line above a row waives it, a bare or trailing marker does not; srcTest/;
// --strict; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 10) }
