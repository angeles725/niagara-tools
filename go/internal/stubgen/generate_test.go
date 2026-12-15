package stubgen

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
)

var plainRE = regexp.MustCompile(`java\.lang\.([A-Z])|demo\.`)

// norm drops the qualifiers of java.lang types and of the demo package, which stubs spell out in full.
func norm(s string) string { return plainRE.ReplaceAllString(s, "$1") }

var (
	shared     string
	sharedOnce sync.Once
)

// TestMain generates the demo stubs once for the tests that only read them, and removes them at the end.
func TestMain(m *testing.M) {
	code := m.Run()
	if shared != "" {
		_ = os.RemoveAll(shared)
	}
	os.Exit(code)
}

// gen returns the src directory of the demo stubs.
func gen(t *testing.T) (src string) {
	t.Helper()
	sharedOnce.Do(func() {
		install := fakeInstall(t, map[string]map[string]string{"demo-rt": demoSources})
		out, err := os.MkdirTemp("", "stubgen-shared")
		if err != nil {
			t.Fatal(err)
		}
		shared = out
		res, err := Generate(Options{Install: install, Out: out})
		if err != nil {
			t.Fatalf("Generate: %v", err)
		}
		if res.Jars != 1 || res.Classes < 8 {
			t.Errorf("result = %+v, want 1 jar and at least 8 classes", res)
		}
	})
	if shared == "" {
		t.Fatal("the shared stubs were not generated")
	}
	return filepath.Join(shared, "src")
}

func TestStubsCarrySignaturesConstantsAndThrowingBodies(t *testing.T) {
	src := gen(t)
	base := read(t, filepath.Join(src, "demo/Base.java"))
	for _, want := range []string{
		"public abstract class Base<T> implements Shape<String>", "@Marker(\"m\")",
		"public static final int MAX = 7;", "public static final long BIG = -9223372036854775808L;",
		"public static final float F = Float.NaN;", "public static final char C = (char) 120;",
		"public static final byte B = (byte) 3;", `public static final String S = "a\nb";`,
		"protected final String name = null;", "protected Base(String p0, int p1)",
		"public abstract T value() throws java.io.IOException;",
		"protected <E extends java.lang.Exception> void run(java.util.List<? extends E> p0, String... p1) throws E",
		"public static int count(int[] p0, java.util.Map<String, java.util.List<Integer>> p1)",
		"public class Inner", "public static class Nested<Q>", "public enum Mode", "public String label()",
		"@Marker(nums = {3})", "throw new UnsupportedOperationException();",
	} {
		if !strings.Contains(norm(base), norm(want)) {
			t.Errorf("Base.java lacks %q\n%s", want, base)
		}
	}
	for _, bad := range []string{"hidden", "secret", "pkgPrivate", "Hidden", "return \"v\""} {
		if strings.Contains(base, bad) {
			t.Errorf("Base.java holds %q, which is not API", bad)
		}
	}
}

func TestInterfaceAndAnnotationTypes(t *testing.T) {
	src := gen(t)
	shape := read(t, filepath.Join(src, "demo/Shape.java"))
	for _, want := range []string{"public interface Shape<T extends Comparable<T>>", "double SCALE = 2.5;",
		`String NAME = "caf\u00e9 \"q\"";`, "T id();", "default String describe()", "static Shape<String> unit()"} {
		if !strings.Contains(norm(shape), want) {
			t.Errorf("Shape.java lacks %q\n%s", want, shape)
		}
	}
	marker := read(t, filepath.Join(src, "demo/Marker.java"))
	for _, want := range []string{"@interface Marker", `String value() default "x";`, "int[] nums() default {1, 2};",
		"@java.lang.annotation.Retention(java.lang.annotation.RetentionPolicy.RUNTIME)"} {
		if !strings.Contains(norm(marker), want) {
			t.Errorf("Marker.java lacks %q\n%s", want, marker)
		}
	}
}

func TestAnonymousAndPrivateTypesAreNotEmitted(t *testing.T) {
	src := gen(t)
	entries, _ := os.ReadDir(filepath.Join(src, "demo"))
	for _, e := range entries {
		if strings.Contains(e.Name(), "$") {
			t.Errorf("emitted %s: nested types live inside their outer type", e.Name())
		}
	}
	if _, err := os.Stat(filepath.Join(src, "demo/Hidden2.java")); err != nil {
		t.Errorf("a package-private top-level type is still a type signatures refer to: %v", err)
	}
}
