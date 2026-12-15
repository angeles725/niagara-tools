package migrationreadiness

// The categories, in summary order.
const (
	catSecurity = "security-manager"
	catInternal = "jvm-internals"
	catReflect  = "reflection"
	catJavaEE   = "javaee-removed"
	catThread   = "thread-stop"
	catFinalize = "finalizer"
	catFlags    = "java8-flags"
)

var categories = []string{catSecurity, catInternal, catReflect, catJavaEE, catThread, catFinalize, catFlags}

// hit is one use at a 1-based line, with the category it counts in and its row text.
type hit struct {
	line     int
	cat, msg string
}

func guide(n string) string { return " (types/java-migration.md § " + n + ")" }

func securityMsg(what string) string {
	return "security-manager: " + what + " relies on the Java Security Manager, deprecated for removal and absent on a " +
		"newer Java" + guide("2")
}

func internalMsg(name string) string {
	return "jvm-internals: " + name + " is a JDK-internal API, closed to code on Java 17 and later" + guide("3")
}

const setAccessibleMsg = "reflection: setAccessible(true) opens a non-public member, which Java 17 and later refuse " +
	"for a JDK class (types/java-migration.md § 4)"

func declaredMsg(call, lit string) string {
	return "reflection: " + call + " in a file that names " + lit + ": a non-public javax.baja or com.tridium member " +
		"is no API" + guide("4")
}

func javaEEMsg(name string) string {
	return "javaee-removed: " + name + " left the JDK in Java 11: bundle a library or drop the use" + guide("5")
}

func threadMsg(call string) string {
	return "thread-stop: " + call + " is removed or throws on a newer Java: stop a thread with a flag or an interrupt" +
		guide("6")
}

const finalizeMsg = "finalizer: finalize() is deprecated for removal and may never run: free the resource in " +
	"stopped() or with a Cleaner (types/java-migration.md § 6)"

func flagMsg(key string) string {
	return "java8-flags: " + key + " 8 pins Java 8 with no --release: the compiler checks no API against Java 8" +
		guide("7")
}
