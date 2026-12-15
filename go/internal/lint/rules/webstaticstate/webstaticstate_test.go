package webstaticstate

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one hand-written case per testdata/*.txt (issue #1561, corpus B1316 and the per-request WebOp of
// BWebServlet.java:190-198). In a class that extends BWebServlet, BServletView or HttpServlet, directly or through a class
// of the same root, a static field that is not final and a static final field that holds a mutable, not thread-safe
// object (a java.util collection, SimpleDateFormat, DecimalFormat, Calendar, StringBuilder) is a WARN row at the field. A
// logger, a Type, a String or number constant, an unmodifiable or concurrent collection, an Atomic*, a ThreadLocal and a
// DateTimeFormatter are clean, as are an instance field, a commented or quoted field, a class that is no web class and
// a field of a nested class. "// web-static-ok: <reason>" directly above the field (annotations read past) waives it; a bare
// marker, a distant one and one that trails code do not. A -wb part, srcTest/ and a part's test/ and build/ are not read;
// --strict; usage and the empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 8) }
