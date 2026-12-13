package nullcontext

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// noCtx is the row of a write that carries no Context at all (issue #1263): place names where it stands.
func noCtx(place, src string) string { return "no-Context write in " + place + ": " + src }

const (
	inDo   = "doSync(), a do<Action> with no Context parameter"
	inPost = "doPost(), a request handler"
	inRun  = "run(), a thread body"
)

// The N1263 cases: add( with two or three arguments, remove( with one and a generated one-argument setter, on a
// component other than this, in a do<Action> with no Context parameter, a request handler or a thread body; any set, add,
// remove or invoke with no Context argument in a task given to a thread or an executor. A `// null-context-ok: <reason>`
// line directly above waives a row. Each case lists "<line>: <message>" in report order: the null-Context write rows, the
// no-Context rows in line order, then the bql rows.
var noCtxCases = []struct {
	name, path string
	src        []string
	want       []string
}{
	{"N1263-1 add and remove and a generated setter in a do<Action> with no Context", "M/x-rt/src/A.java",
		[]string{"class A extends BComponent {", "  BComponent parent;", "  public void doSync() {", `    parent.add("n", new BFolder());`,
			`    parent.add("m", new BFolder(), Flags.NONE);`, "    parent.remove(slot);", "    comp.setX(1);", "  }", "}"},
		[]string{"4: " + noCtx(inDo, `parent.add("n", new BFolder());`), "5: " + noCtx(inDo, `parent.add("m", new BFolder(), Flags.NONE);`),
			"6: " + noCtx(inDo, "parent.remove(slot);"), "7: " + noCtx(inDo, "comp.setX(1);")}},
	{"N1263-2 the same with a Context parameter, passed or not, is clean", "M/x-rt/src/A.java",
		[]string{"class A extends BComponent {", "  public void doSync(Context cx) {", `    parent.add("n", new BFolder(), Flags.NONE, null, cx);`,
			"    comp.setX(1);", "  }", "}"}, nil},
	{"N1263-3 this, no receiver and a station-internal own-child seed are clean", "M/x-rt/src/A.java",
		[]string{"class A extends BComponent {", "  public void doSync() {", `    this.add("n", new BFolder());`, `    add("m", new BFolder());`,
			"    setX(1);", "    this.setY(2);", `    BComponent child = (BComponent) get("a");`, `    child.add("n", new BFolder());`, "    child.setZ(3);", "  }", "}"}, nil},
	{"N1263-4 a receiver declared with a collection or a servlet type is no component", "M/x-rt/src/A.java",
		[]string{"class A extends BComponent {", "  private final List<String> names = new ArrayList<>();", "  private AtomicBoolean running;",
			"  public void doSync(HttpServletResponse resp) {", `    names.add(0, "a");`, "    names.remove(x);", "    running.set(true);", "    resp.setStatus(200);", "  }", "}"}, nil},
	{"N1263-5 a request handler (a WebOp parameter, doPost) with no Context argument", "M/x-ux/src/S.java",
		[]string{"class S extends BWebServlet {", "  public void doPost(WebOp op) throws Exception {", "    comp.setX(1);", "    parent.remove(slot);", "    comp.setY(2, op);", "  }", "}"},
		[]string{"3: " + noCtx(inPost, "comp.setX(1);"), "4: " + noCtx(inPost, "parent.remove(slot);")}},
	{"N1263-6 a task given to an executor or a thread, with no Context argument", "M/x-rt/src/A.java",
		[]string{"class A extends BComponent {", "  void kick() {", "    executor.submit(() -> comp.setX(1));", `    new Thread(() -> parent.add("n", new BFolder())).start();`,
			"    executor.execute(() -> comp.set(p, v, cx));", "    executor.execute(() -> comp.set(p, v, null));", "    executor.execute(() -> this.setX(1));", "    list.forEach(o -> comp.setX(1));", "  }", "}"},
		[]string{"6: null-Context write: executor.execute(() -> comp.set(p, v, null));",
			"3: " + noCtx("a task given to submit()", "executor.submit(() -> comp.setX(1));"),
			"4: " + noCtx("a task given to new Thread()", `new Thread(() -> parent.add("n", new BFolder())).start();`)}},
	{"N1263-7 a run() body with no Context argument, and one with a captured Context", "M/x-rt/src/A.java",
		[]string{"class A extends BComponent {", "  void kick(Context cx) {", "    new Thread(new Runnable() {", "      public void run() {", "        comp.set(p, v);",
			"        comp.invoke(act, arg, cx);", "        comp.setX(1, cx);", "      }", "    }).start();", "  }", "}"},
		[]string{"5: " + noCtx(inRun, "comp.set(p, v);")}},
	{"N1263-8 a run() of a worker class", "M/x-rt/src/W.java",
		[]string{"class W implements Runnable {", "  public void run() {", "    comp.invoke(act, arg);", "    log.fine(x);", "  }", "}"},
		[]string{"3: " + noCtx(inRun, "comp.invoke(act, arg);")}},
	{"N1263-9 the own-child seed in a file that serves requests is still a row", "M/x-ux/src/S.java",
		[]string{"class S extends BWebServlet {", "  public void doSync() {", `    BComponent child = (BComponent) get("a");`, "    child.setZ(3);", "  }", "}"},
		[]string{"4: " + noCtx(inDo, "child.setZ(3);")}},
	{"N1263-10 a null-context-ok marker with a reason waives a row; a bare or distant one does not", "M/x-rt/src/A.java",
		[]string{"class A extends BComponent {", "  public void doSync() {", "    // null-context-ok: a one-time import by the operator, audited by the caller",
			"    comp.setX(1);", "    // null-context-ok:", "    comp.setY(2);", "    // null-context-ok: two lines up", "", "    comp.setZ(3);", "    comp.setW(4); // null-context-ok: trails code", "  }", "}"},
		[]string{"6: " + noCtx(inDo, "comp.setY(2);"), "9: " + noCtx(inDo, "comp.setZ(3);"), "10: " + noCtx(inDo, "comp.setW(4); // null-context-ok: trails code")}},
	{"N1263-11 comments, strings and a do<Action> that is only mentioned give no row", "M/x-rt/src/A.java",
		[]string{"class A extends BComponent {", "  public void doSync() {", `    // comp.setX(1);`, `    String s = "comp.setX(1)";`, "  }", "}"}, nil},
	{"N1263-12 the issue's examples, receiver not declared", "M/x-rt/src/A.java",
		[]string{"class A extends BComponent {", `  public void doSync() { parent.add("n", new BFolder()); }`,
			`  public void doSync(Context cx) { parent.add("n", new BFolder(), Flags.NONE, null, cx); }`, "  void kick() { executor.submit(() -> comp.setX(1)); }", "}"},
		[]string{"2: " + noCtx(inDo, `public void doSync() { parent.add("n", new BFolder()); }`),
			"4: " + noCtx("a task given to submit()", "void kick() { executor.submit(() -> comp.setX(1)); }")}},
}

func TestNoContext(t *testing.T) {
	r := Spec().Rule
	for _, tc := range noCtxCases {
		t.Run(tc.name, func(t *testing.T) {
			fds, err := r.Check(javasrc.NewFile(tc.path, tc.src))
			if err != nil {
				t.Fatalf("Check error: %v", err)
			}
			var got []string
			for _, f := range fds {
				got = append(got, fmt.Sprintf("%d: %s", f.Line, f.Msg))
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Check\n got %q\nwant %q", got, tc.want)
			}
		})
	}
}
