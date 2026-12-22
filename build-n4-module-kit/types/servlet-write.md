# Servlet write template — CSRF token + permission on the TARGET

A copy-ready `doPost` for any `-ux`/`-rt` servlet endpoint that writes a slot. It has the two guards every write
needs (`types/dashboard.md` § DWS1, gates 1 and 2): the session-bound **CSRF token**,
and the caller's permission **on the component being written**, never on the servlet or on the user.
`toolbelt/lint-servlet-write-guards.sh` flags code that drops either one; `tests/lint-servlet-write-guards.bats`
lints the template below, so the template and the lint cannot drift apart.
`[ev: retro mcpn4-history-batch-tools Δ6]` `[ev: retro kit-p1-security-guards Δ2]`
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/security/csrfProtection.txt:36` "A CSRF token is generated
per session and must be passed with every request that is intended to be protected". Not documented by Tridium: the
permission check on the written target (`BIProtected`; the guide's source is the javadoc cited in the lint header).

## Template

```java
public final class BPanelServlet extends BWebServlet {
  /** The only subtree this endpoint writes: a pinned service ORD, never a client-supplied absolute ORD. */
  private static final String BASE = "station:|slot:/Services/PanelService/";

  @Override
  public void doPost(WebOp op) throws Exception {
    // 1. CSRF: the session-bound Niagara token (x-niagara-csrfToken header, else the csrfToken parameter)
    try {
      CsrfUtil.verifyCsrfToken(op.getRequest());   // throws javax.baja.session.CsrfException
    } catch (CsrfException e) {
      op.getResponse().sendError(403);
      return;
    }
    // 2. an authenticated caller: with no user in the Context every permission reads as BPermissions.all
    if (op.getUser() == null) {
      op.getResponse().sendError(403);
      return;
    }
    // 3. the TARGET, resolved under the pinned base with the caller's Context (op), never with null
    String rel = op.getRequest().getParameter("path");
    String slot = op.getRequest().getParameter("slot");
    double value;
    try {
      value = Double.parseDouble(op.getRequest().getParameter("value"));
    } catch (NumberFormatException | NullPointerException e) {
      op.getResponse().sendError(400);
      return;
    }
    if (rel == null || slot == null || rel.indexOf(':') >= 0 || rel.contains("..")) {
      op.getResponse().sendError(400);
      return;
    }
    BObject obj = BOrd.make(BASE + rel).get(Sys.getStation(), op);
    if (!(obj instanceof BComponent)) {
      op.getResponse().sendError(404);
      return;
    }
    BComponent target = (BComponent) obj;
    Property prop = target.getProperty(slot);
    // 4. the caller's permission ON THE TARGET, and the slot must be an operator slot
    if (!requireTargetWrite(target, prop, op)) {
      op.getResponse().sendError(403);
      return;
    }
    // 5. write with the caller's Context: the audit names the user (types/security.md § 1.1)
    target.set(prop, BDouble.make(value), op);
    op.getResponse().setStatus(204);
  }

  /** Write gate on the TARGET: a mounted component, OPERATOR_WRITE on it for this caller, an OPERATOR slot. */
  static boolean requireTargetWrite(BComponent target, Property prop, Context cx) {
    if (cx == null || cx.getUser() == null || prop == null || !target.isMounted()) {
      return false;
    }
    if (!target.getPermissions(cx).hasOperatorWrite()) {
      return false;
    }
    return (target.getFlags(prop) & Flags.OPERATOR) != 0;
  }
}
```

Adapt the parameter names, the base and the value type; keep the five steps and their order. In a
web-module servlet (`HttpServlet` + `WEB-INF/web.xml`, the web-module recipe of `types/dashboard.md`) map
`CsrfProtectedFilter` on its write verbs instead of step 1 (`types/security.md` § 3.1); steps 2-5 stay.

## Why each guard is there

| # | Fact | Grade | Source |
|---|---|---|---|
| 1 | `CsrfUtil.verifyCsrfToken(HttpServletRequest)` reads `x-niagara-csrfToken` (URL-decoded), else the `csrfToken` parameter, and compares it to the session token; a missing or different token throws `CsrfException` (a `SecurityException`) | `[CERT]` | web-rt (vineflower) `javax/baja/web/CsrfUtil.java:13-14,17-20,36-55`; corpus B602 §602.3, B803 §803.5 |
| 2 | The framework CSRF filter covers only the paths it is mapped on (`/rpc/*`, `/file/*`, …); a `BWebServlet` gets no CSRF check unless it calls one; `X-Requested-With` alone is a same-origin heuristic, not a session-bound token | `[CERT]` | corpus B813 §813.4, B1063 §1063.2 |
| 3 | `BIProtected.getPermissions(cx)` is `cx.getUser().getPermissionsFor(this)`: the caller's permissions on THAT object. `BComponent.getPermissions(cx)` first returns `slotMap.getCachedPermissions()` when it is set, which only sync sets, on proxy components (`SyncDecoder.java:74`, `LoadOp.java:71`), so on a station component it is `getPermissionsFor(this)` | `[CERT]` | baja `BIProtected.java:14`, `BComponent.java:896-903`; corpus B612 §612.2 `[ev: retro kit-p1-security-guards Δ10]` |
| 4 | So `getPermissionsFor(this)` / `this.getPermissions(cx)` in a servlet reads the permissions on the SERVLET, and `user.getPermissions(cx)` reads the caller's permissions on the `BUser` object (admin-read gated), neither on the written target | `[CERT]` | baja `BUser.java:810-835` |
| 5 | `getPermissionsFor(target)` returns `BPermissions.all` for an unmounted component with no category mask, and `getPermissions(cx)` returns `all` when `cx` has no user: check `isMounted()` and the user first | `[CERT]` | baja `BUser.java:837-840`, `BComponent.java:896-903`, `BISpaceNode.java:27`; `types/security.md` § 4.4 |
| 6 | The global `OPERATOR_WRITE` bit of the user (`getUser().getPermissions().has(…)`) is one station-wide capability; a category-scoped station can grant it and still deny the target | `[CERT]` | corpus B763 §763.2 (residual) |
| 7 | `Flags.OPERATOR` (256) on the slot is the operator tier; `BComplex.getFlags(Slot)` returns the int | `[CERT]` | baja `Flags.java:17`, `BComplex.java:462`; `types/dashboard.md` (generic per-ORD write endpoint) |

## Anti-patterns the lint flags

- `getPermissionsFor(this)`, `this.getPermissions(op)`, an unqualified `getPermissions(op)` in the servlet — the
  servlet's own permissions (`self-permission`, FAIL).
- `user.getPermissionsFor(user)`, `getPermissionsFor(op.getUser())`, `op.getUser().getPermissions(op)` — the
  permissions on the user object (`self-permission`, FAIL); `super.getPermissions(op)`, and the same reads through a
  local bound to the user or the servlet (`BUser caller = op.getUser(); caller.getPermissions(op)`,
  `BComponent self = this; self.getPermissions(op)`), FAIL too. `[ev: retro kit-p1-security-guards Δ9]`
- `user.getPermissions(cx)` is the user's rights on their own account object, not on what is written; ask the target:
  `target.getPermissions(op)` or `user.check(target, perm)`. The same call is `self-permission` on a user looked up by
  name (`BUser u = userService.getUser(name); u.getPermissions((Context) u)`, `Context` plain or fully qualified), also in
  a helper class that names no servlet type, when a servlet of its directory names it (a helper in another directory is
  not seen). `[ev: code BUser.java:1509-1545]` `[ev: code BIProtected.java:39-52]` `[ev: issue #1256]`
- A handler that writes with no permission decision that stops the request first (`auth`, FAIL, in `lint-servlet`).
  Naming the user is not a decision: `op.getUser() == null`, a logged user or a check whose result is only logged
  still fail. A target check passes. The user's global bit (`op.getUser().getPermissions().has…`, `checkCanWrite`,
  `types/dashboard.md` § DWS1) passes `auth` but still gives the next row. `[ev: issue #1798]`
- A component write with no check of its target that stops the request first (`no-target-permission`, WARN). The
  lint reads these forms: the write inside `if (check)` or in the `else` of `if (!check)`; `return`, `throw`,
  `break` or `continue` in the branch taken when the check fails; a `boolean` or `BPermissions` local holding the
  decision; `user.check(target, permissions)`, `checkWrite` or `checkInvoke`, which throw, also inside a bare block,
  `synchronized`, or a `try` whose every `catch` leaves; `requireTargetWrite(…)`. The check is
  `target.getPermissions(op)`, `user.getPermissionsFor(target)` or `ordTarget.canWrite()`. `user` is `getUser()`
  asked of a parameter of the method (`op`, `cx`, `req`) or of the servlet's own request, or a local holding it.
- Check the object you write: both must be the same expression, apart from casts, `this.`, `.get()`,
  `.getComponent()` and `.asComponent()` (`other.getPermissions(op)` does not guard `target.set(…)`, nor does
  `folder` guard `folder.get(n)`). Every name in it must keep one value: a local assigned once, a parameter never
  assigned, a field the method does not assign; a cursor or iterator moved with `next()` counts as assigned. A local
  given such an expression with no call in it stands for it (`BComponent c = target;`).
- These do not count: a read bit; a `null` Context or one made there (`new BasicContext()`); `check` or `has` with a
  permission the lint cannot see (a field, a parameter); `strict && !check`; `admin || check`; a refusal that only
  some paths reach. An invoke permission guards only `invoke`. A form the lint does not read keeps the row: write
  one of the forms above.
- Both rules count the same calls as writes: `set`, `setBoolean`, `setDouble`, `setFloat`, `setInt`, `setLong`,
  `setRelTime`, `setString`, `add`, `remove`, `invoke`, `rename`, `setFlags`, `reorder`, also as a method reference.
  Not writes: `set(v)`, `add(v)`, `rename(x)` or `setFlags(x)` with one argument, `remove()` with none, a numeric
  first argument followed by a value (JDBC `setInt(1, v)`, `List.set(0, x)`), and a receiver the file declares only
  as a collection, `PreparedStatement`, `Atomic*`, `Calendar` or `ThreadLocal`, nor `ArrayUtil`. A generated
  one-argument setter is a write when it is one of the calls above (`comp.setDouble(42.0)`); others, such as
  `setEnabled(true)`, are not seen. `[ev: retro kit-p1-security-guards Δ6]` An unqualified `set(…)` writes the
  servlet itself: it counts only in a method that takes the `WebOp` or `HttpServletRequest`, so the servlet's
  generated slot setters do not.
- A write check also allows `invoke`, a labelled `break` is read as leaving the method, and the same call text is
  read as the same object (`getService()` checked, `getService()` written). The lint follows no data flow.
- The check and the write stay in the same method body: `lint-servlet-write-guards.sh` judges each write in the method
  that holds it, so a check in the handler does not cover a write in a private helper. `lint-servlet` `auth` follows
  the handler one level into private methods of the class, where a permission call before the call protects the helper
  (issue #1800). A `requireTargetWrite` declared in the same file counts only when it cannot answer yes without
  checking its first parameter.
- A `BWebServlet` that writes with no CSRF token check (`no-csrf`, WARN): only a `verifyCsrfToken(` call or a mapped
  `CsrfProtectedFilter` counts, never a variable named `csrfToken`; `lint-servlet` `csrf-xrw-only` reports the
  X-Requested-With-only case. A servlet that is a thin adapter over its dispatch class (`types/dashboard.md` DUX1)
  takes the check from it: a type the servlet names in code, declared in the servlet's own directory by a file named
  after it, that calls `verifyCsrfToken(` (a dispatch class in another directory is not seen).
  `[ev: retro kit-p1-security-guards Δ4]`
  [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/security/csrfProtection.txt:102-110`:
  `CsrfUtil.verifyCsrfToken(request)` "may be used only for code that cannot use the CsrfProtectedFilter"; the filter
  is `csrfProtection.txt:12-32`.
- `req.getRemoteUser()` used as a value (assigned, passed on, logged, returned) in a method that has a `WebOp`
  (`identity-from-request`, WARN, in `lint-servlet`): take the caller from the `WebOp`, `op.getUser().getUsername()`; the
  `WebOp` is the request's Context and already carries the `BUser`, while the container name is SlotPath-escaped
  (unconfirmed on a station) and needs an unescape and a second user-service lookup. `req.getRemoteUser() == null`
  as an authenticated-or-not test stays clean, and so does a servlet filter with no `WebOp`. `[ev: issue #1264]`

## Concurrency — two users on one slot, and per-request state

**Two users writing the same slot: the last write wins, silently.** Each `set` takes the component's monitor for its
own duration and nothing more, so a second write is accepted over the first with no error and no record that a value
was overwritten. The framework has no compare-and-set on a slot `[INFER]`: a search of `javax/baja/sys` in the
4.14.0.162 decompile finds no `compareAndSet` or `compareAndSwap`, and the corpus treats the race window of a write
server as open (B1273-G2). A shipped alarm-latch
model records the same choice, "last-write-wins v1, no distributed lock" `[ev: corpus B166 §166.4]`, and the
data-egress review lists an optional compare-and-set on the old-value read, answered with 409, for a write service
`[ev: corpus B1278 §1278.5b]`.

**Pattern, when a stale write must be refused: a version slot and a 409.** Add a `long` property `version` to the
written component. The GET that fills the client's form returns it next to the value; the POST sends it back as
`expectedVersion`; the servlet compares and writes under one private lock, and answers 409 when they differ:

```java-pseudo
private final Object writeLock = new Object();   // a private final Object, never `this` (types/logic.md)

// in doPost, after requireTargetWrite(...) and in place of the bare set:
long expected;
try {
  expected = Long.parseLong(op.getRequest().getParameter("expectedVersion"));
} catch (NumberFormatException e) {
  op.getResponse().sendError(400);
  return;
}
synchronized (writeLock) {
  if (target.getLong(versionProp) != expected) {
    op.getResponse().sendError(409);             // the client re-reads the value and the version, and decides
    return;
  }
  target.set(prop, BDouble.make(value), op);
  target.setLong(versionProp, expected + 1L, op);
}
```

What it covers and what it does not `[INFER]`: the lock serialises the writers that go through this servlet. A write
from Workbench, BOX, oBIX or a link does not take `writeLock` and does not bump `version`, so it can still slip in
between the comparison and the set. Where every channel must be covered, put the check in the component's property
validator (`types/security.md` § 2.9) and keep the version bump in the same code. The value and the version are two
sets, so two propagations (`types/logic.md`, "Write a status value once"): `changed()` and the links of the target run
inside the block, on this thread, so keep them fast (`types/logic.md` § Which thread runs `changed()`).

**Per-request state: the servlet is one object, the operation is new for each request.** `BWebServlet` builds a new
`WebOp` for every request (`BWebServlet.java:190-198`), but the servlet instance, with its fields, is shared by every
request thread of the web pool. A mutable field of the servlet or a static field, a `SimpleDateFormat`, a
`StringBuilder`, a "current user" or "current target" variable, is read and written by two users at the same time, and
the answer to one can carry the data of the other. Keep request state in locals and in the `WebOp`; build a formatter
per call (or use an immutable `DateTimeFormatter`); keep shared state in a component slot or an `Atomic*`, behind a
private lock. `toolbelt/lint-web-static-state.sh` WARNs, in a class that extends `BWebServlet`, `BServletView` or
`HttpServlet`, a static field that is not final and a static final `SimpleDateFormat`, `java.util` collection or
`StringBuilder`; `// web-static-ok: <reason>` above the field waives one (instance fields are not read).
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/servlets/servletViews.txt:32`: "BServletView extends
BSingleton. Therefore, there's only ever one instance of a View." `[INFER]` for the pool: the code names the web pool
`Jetty:ThreadPool` (`BJettyWebServer.java:513-515`), and no dump has caught two requests inside one servlet.
Not documented by Tridium: the threading of a `BWebServlet`; the rule rests on the source cited above.
`[ev: issue #1561]` See `templates/request-isolation/` for a pure test: eight callers share one servlet stand-in.
The test overlaps their lookups and checks each complete reply. It does not exercise the station's web pool.
