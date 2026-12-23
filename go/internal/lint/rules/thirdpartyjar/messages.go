package thirdpartyjar

// ID is the lint name printed in every row and accepted by n4lint.
const ID = "lint-third-party-jar"

const usage = "usage: lint-third-party-jar.sh [--strict] [--own-package <package>]... " +
	"<built-jar | part-root | dir-of-jars>"

const (
	ownOption = "--own-package"
	emptyRoot = "no *.jar found (give a built module jar, a part root with build/libs, or a directory of jars)"
	guide     = "types/third-party-libraries.md"
)

// The row messages; each names the section of the guide that explains the fix.
const (
	versionMsg = "class major %d (> 52 = Java 8), %s under %s: UnsupportedClassVersionError at load; " +
		"compile or take the Java 8 build of the library (" + guide + " § Java 8 bytecode)"
	licenceMsg = "licence: third-party package root %s (%s) has no licence: ship META-INF/LICENSE and META-INF/NOTICE, " +
		"or keep META-INF/maven/<group>/<artifact>/pom.xml with a <licenses> block (" + guide + " § Licence)"
	placeholderMsg = "licence: still the scaffold placeholder (%s), not the library's licence text: put the verbatim " +
		"LICENSE in third-party/ and rebuild (" + guide + " § Licence)"
	unrelocatedMsg = "unrelocated: %s (%s) is embedded under its own name: another module's copy or the boot parent's " +
		"shadows or is shadowed by it, first dependency wins; relocate it under your own package (" + guide + " § Relocation)"
)

// unrelocated are the package roots of libraries that are common enough to collide: a jar that carries one under
// its own name is a WARN (corpus B1117: the first dependency's class wins and a duplicate is silently shadowed).
var unrelocated = []string{
	"org/apache/commons", "com/fasterxml/jackson", "com/google/gson", "org/slf4j", "okhttp3", "com/github/jknack",
}

// niagaraOwn are the package roots of Niagara itself, never a third party.
var niagaraOwn = []string{"javax/baja", "com/tridium"}
