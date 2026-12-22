package servletwriteguard

import "testing"

// webLine's shortcut drops no line that web matches.
func TestWebLine(t *testing.T) {
	for _, ln := range []string{"class A extends BWebServlet {", "class A extends HttpServlet", "void doGet(WebOp op)",
		"void f(HttpServletRequest r)", "BWebServletX x;", "int servlet;", ""} {
		if got, want := webLine(ln), web.MatchString(ln); got != want {
			t.Errorf("webLine(%q) = %v, web says %v", ln, got, want)
		}
	}
}
