package stubgen

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/fsutil"
)

// The install carries no TestNG (the Niagara gradle plugin brings it), yet every station-test template uses it.
// These are small hand-written API-only stubs of TestNG 6.x (the annotations and org.testng.Assert); they are not
// TestNG's code. Extend them when a template or guide uses more of the API. A class the install already has wins.
const annotationHead = "package org.testng.annotations;\nimport java.lang.annotation.*;\n" +
	"@Retention(RetentionPolicy.RUNTIME)\n@Target({ElementType.METHOD, ElementType.TYPE, ElementType.CONSTRUCTOR})\n"

func lifecycle(name string) string {
	return annotationHead + "public @interface " + name + " {\n  boolean alwaysRun() default false;\n" +
		"  String[] groups() default {};\n  boolean enabled() default true;\n  String[] dependsOnGroups() default {};\n" +
		"  String[] dependsOnMethods() default {};\n  String description() default \"\";\n" +
		"  boolean inheritGroups() default true;\n  long timeOut() default 0;\n}\n"
}

var supportSources = map[string]string{
	"org/testng/annotations/Test.java": annotationHead + `public @interface Test {
  String[] groups() default {};
  boolean enabled() default true;
  String[] dependsOnGroups() default {};
  String[] dependsOnMethods() default {};
  long timeOut() default 0;
  long invocationTimeOut() default 0;
  int invocationCount() default 1;
  int threadPoolSize() default 0;
  int successPercentage() default 100;
  String dataProvider() default "";
  Class<?> dataProviderClass() default Object.class;
  boolean alwaysRun() default false;
  String description() default "";
  Class[] expectedExceptions() default {};
  String expectedExceptionsMessageRegExp() default ".*";
  String testName() default "";
  boolean singleThreaded() default false;
  Class<?> retryAnalyzer() default Object.class;
  int priority() default 0;
}
`,
	"org/testng/annotations/DataProvider.java": annotationHead +
		"public @interface DataProvider {\n  String name() default \"\";\n  boolean parallel() default false;\n}\n",
	"org/testng/annotations/BeforeClass.java":  lifecycle("BeforeClass"),
	"org/testng/annotations/AfterClass.java":   lifecycle("AfterClass"),
	"org/testng/annotations/BeforeMethod.java": lifecycle("BeforeMethod"),
	"org/testng/annotations/AfterMethod.java":  lifecycle("AfterMethod"),
	"org/testng/annotations/BeforeSuite.java":  lifecycle("BeforeSuite"),
	"org/testng/annotations/AfterSuite.java":   lifecycle("AfterSuite"),
	"org/testng/Assert.java":                   assertSource(),
}

// assertSource writes org.testng.Assert: each assertion with and without a message.
func assertSource() string {
	var b strings.Builder
	b.WriteString("package org.testng;\npublic class Assert {\n  protected Assert() { }\n")
	body := " { throw new UnsupportedOperationException(); }\n"
	add := func(name string, types ...string) {
		for _, msg := range []string{"", ", String message"} {
			var ps []string
			for i, t := range types {
				ps = append(ps, fmt.Sprintf("%s a%d", t, i))
			}
			b.WriteString("  public static void " + name + "(" + strings.Join(ps, ", ") + msg + ")" + body)
		}
	}
	add("assertTrue", "boolean")
	add("assertFalse", "boolean")
	add("assertNull", "Object")
	add("assertNotNull", "Object")
	for _, name := range []string{"assertSame", "assertNotSame"} {
		add(name, "Object", "Object")
	}
	for _, name := range []string{"assertEquals", "assertNotEquals"} {
		for _, t := range []string{"Object", "String", "boolean", "byte", "char", "short", "int", "long",
			"java.util.Collection<?>", "java.util.Set<?>", "java.util.Map<?, ?>", "Object[]", "byte[]"} {
			if name == "assertNotEquals" && strings.Contains(t, "[]") {
				continue
			}
			add(name, t, t)
		}
		add(name, "double", "double", "double")
		add(name, "float", "float", "float")
	}
	b.WriteString("  public static void fail()" + body + "  public static void fail(String message)" + body)
	b.WriteString("  public static void fail(String message, Throwable cause)" + body)
	b.WriteString("  public interface ThrowingRunnable { void run() throws Throwable; }\n")
	for _, name := range []string{"assertThrows", "expectThrows"} {
		ret, void := "<T extends Throwable> T ", "<T extends Throwable> void "
		if name == "assertThrows" {
			ret = void
		}
		b.WriteString("  public static " + ret + name + "(Class<T> type, ThrowingRunnable r)" + body)
	}
	b.WriteString("}\n")
	return b.String()
}

// writeSupport adds the hand-written stubs the install lacks, and records the install's own libraries (bin/ext)
// that the stubs' signatures refer to (bin/ext, the Tridium jars apart) in classpath.txt.
func writeSupport(o Options, libs []string) error {
	for name, text := range supportSources {
		p := filepath.Join(o.Out, "src", filepath.FromSlash(name))
		if !fsutil.Exists(p) {
			if err := fsutil.WriteFile(p, text); err != nil {
				return err
			}
		}
	}
	return fsutil.WriteFile(filepath.Join(o.Out, "classpath.txt"), strings.Join(libs, "\n")+"\n")
}
