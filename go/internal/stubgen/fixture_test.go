package stubgen

// demoSources is a small API with the shapes Niagara modules have: generics, constants, nested and enum types,
// annotations, protected members, varargs, checked exceptions, and classes whose super constructor needs arguments.
var demoSources = map[string]string{
	"demo/Marker.java": `package demo;
import java.lang.annotation.*;
@Retention(RetentionPolicy.RUNTIME) @Target({ElementType.TYPE, ElementType.METHOD})
public @interface Marker { String value() default "x"; int[] nums() default {1, 2}; }`,
	"demo/Shape.java": `package demo;
public interface Shape<T extends Comparable<T>> {
  double SCALE = 2.5; String NAME = "café \"q\""; Object NOTHING = null;
  T id();
  default String describe() { return "d"; }
  static Shape<String> unit() { return null; }
}`,
	"demo/Base.java": `package demo;
import java.util.*;
@Marker("m")
public abstract class Base<T> implements Shape<String> {
  public static final int MAX = 7; public static final long BIG = Long.MIN_VALUE;
  public static final float F = Float.NaN; public static final char C = 'x'; public static final byte B = 3;
  public static final String S = "a\nb";
  protected final String name; private int hidden; int pkgPrivate;
  protected Base(String name, int n) { this.name = name; }
  public abstract T value() throws java.io.IOException;
  @Marker(nums = {3}) protected <E extends Exception> void run(List<? extends E> xs, String... rest) throws E {}
  private void secret() {}
  public static int count(int[] a, Map<String, List<Integer>> m) { return 0; }
  public class Inner { public Inner(int x) {} public int get() { return 1; } }
  public static class Nested<Q> { public Q q; }
  private static class Hidden {}
  public enum Mode { A, B; public String label() { return "l"; } }
}`,
	"demo/Impl.java": `package demo;
public class Impl extends Base<String> {
  public Impl() { super("n", 1); }
  public String value() { return "v"; }
  public String id() { return "i"; }
  public Runnable r() { return new Runnable() { public void run() {} }; }
}`,
	"demo/Sub.java": `package demo;
public class Sub extends Impl { public Sub() { super(); } }`,
	"demo/Thrower.java": `package demo;
public class Thrower { public Thrower() throws java.io.IOException {} }`,
	"demo/SubThrower.java": `package demo;
public class SubThrower extends Thrower { public SubThrower() throws java.io.IOException { super(); } }`,
	"demo/Hidden2.java": `package demo;
class Hidden2 { public void f() {} }`,
}
