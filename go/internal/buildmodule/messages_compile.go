package buildmodule

// Messages of --compile-only (compileonly.go) and --sign-with-user-profile (mirror.go).
const (
	msgCompileSignExclusive = "build.sh: --compile-only and --sign-with-user-profile cannot be combined: one compiles without gradle, the other builds and signs with it"
	msgCompileNoJars        = "build.sh: --compile-only needs a niagara_home (arg 3 or $niagara_home) whose modules/ holds jars, got: %q"
	msgCompileNoSources     = "build.sh: --compile-only: no .java source under %[1]s/%[2]s/%[2]s-{rt,ux,wb,doc}/src (pass --profiles for another part)"
	msgCompileNoJavac       = "build.sh: --compile-only: no javac in %s/bin and none on PATH"
	msgCompiling            = "==> compile-only: %d source file(s) of %s against %[3]s/modules/*.jar and %[3]s/bin/ext/*.jar (no gradle, no signing, no jar written)"
	msgCompiled             = "==> compile-only: %d source file(s) compile"
	msgCompileFailed        = "build.sh: --compile-only: javac failed (exit %d) — its errors are above; gradle was not run"

	msgUserProfile = "==> signing with your own profile: gradle runs under the real HOME (no mirror user.home isolation); the gate follows the build"
)
