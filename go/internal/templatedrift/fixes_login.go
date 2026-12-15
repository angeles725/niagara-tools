package templatedrift

// loginFixes are the fixes of templates/dashboard-login. Old shapes are the login as first shipped (the
// scaffold of issue #847); current shapes are the hardened copy; shared shapes call kitCommon (issue #1572).
var loginFixes = []fix{
	{
		template: templateLogin, id: "login-first-screen",
		missing: "the first screen is chosen from the station's schemes, the same for every user name",
		locate:  pat("static void pointAtDashboard ("),
		// the first template, and two variants of the same per-user lookup seen in copies of an older login module
		old: []pattern{pat(". digest ( scheme == null ||"), pat(". digest ( scheme != null &&"),
			pat("speaksPassword (")},
		current: []pattern{pat("SchemeChoice . apply (")},
	},
	{
		template: templateLogin, id: "login-no-session-per-hit",
		missing: "an anonymous hit on the login page creates no web session",
		locate:  pat("static void pointAtDashboard ("),
		old:     []pattern{pat("getSession ( * , true )")},
		current: []pattern{pat("LoginRedirect . store (")},
	},
	{
		template: templateLogin, id: "login-scheme-rule",
		missing: "the scheme rule is the shared LoginScreen core",
		locate:  pat("class SchemeChoice"),
		current: []pattern{pat("TWO_FACTOR . equals (")},
		shared:  []pattern{pat("LoginScreen . digestOnly (")},
	},
	{
		template: templateLogin, id: "login-asset-paths",
		missing: "asset paths are normalised before lookup",
		locate:  pat("static String ord ( String * )"),
		old:     []pattern{pat("startsWith ( OURS ) && ! * . contains (")},
		current: []pattern{pat("unsafe ( * )")},
		shared:  []pattern{pat("SafePaths . isUnsafeAssetPath (")},
	},
	{
		template: templateLogin, id: "login-redirect-target",
		missing: "the redirect target is the shared SafePaths core",
		locate:  pat("static String target ( String * )"),
		current: []pattern{pat("SAFE_PAGE . matcher (")},
		shared:  []pattern{pat("SafePaths . dashboardTarget (")},
	},
}
