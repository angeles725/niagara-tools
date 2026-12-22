# templates/servlet-data

What `scaffold-module.sh --type servlet-data` emits: a `BWebServlet` that answers `GET /<name>/points?path=a&path=b`
with JSON, the pure classes behind it, and nothing else. It starts from the library fixture and `files/` is laid over it
(`go/internal/scaffoldmodule/typeoverlay.go`). This README is not emitted. The rules it applies are in
`types/dashboard.md` § BWebServlet override contract and its session-loss rule, `types/servlet-write.md` and
`types/security.md`.

## What is in the module

| File | Role |
|---|---|
| `BModuleADataServlet` | the thin adapter: the caller from the WebOp, the station's answers read into booleans, one JSON body written |
| `model/DataRoute` | the mount name (the module name in lower case plus `data`) and the one route, `/points` |
| `model/DataQuery` | bounds on the request: at most 50 `path` parameters of at most 200 characters; no scheme, pipe, `..` or absolute path |
| `model/DataAccess` | who may read what, and the HTTP status of each answer |
| `model/DataReply`, `model/JsonOut` | the JSON bodies, their escaping and the size cap |

The `model/` classes have no Baja dependency, so `run-pure-test.sh --all <rt dir>` runs their tests without a station.

## Registration

`BWebServlet` registers the servlet in the station's URI space when the component starts and unregisters it when it
stops; the servlet name is the mount (a name `foo` receives every request that starts with `/foo`)
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/web.txt:22`. The framework does this itself
(`BWebServlet.fw` mounts on the start event and unmounts on the stop event [ev: code BWebServlet.java:125-139]), so the
template never calls a register method. An override of `started()` or `stopped()` calls `super` first; without it the
servlet is never mounted. Here `started()` only logs a warning for an empty `scope`.

Override `doGet`, `doPost`, `doPut` or `doDelete` with a `WebOp`: `doService(WebOp)` is not an entry point
(`types/dashboard.md`). The servlet component answers 403 itself when the caller lacks operator read on it, and 410 when
it is disabled [ev: code BWebServlet.java:70-77].

## The caller, the lost session and the answers

- The caller is `op.getUser()`: the `WebOp` is the request's Context and carries the user. `getRemoteUser()` is the
  container's name for it and is not used [ev: issue #1264].
- With no user the answer is **401** with a JSON body `{"ok":false,"error":"session"}`. A script then ends the session
  once instead of parsing a login page (`types/dashboard.md` § A lost session is an ended session). The servlet only
  answers 401 for a request that reaches it without a user; whether the station answers an expired session with its own
  redirect before the servlet runs is not confirmed here [INFER], so a client still treats a redirected or HTML answer
  as a lost session, as the dashboard scaffold does.
- Every answer, errors included, is `application/json;charset=UTF-8` with `Cache-Control: no-store`, written with
  `getWriter()`; the servlet never calls `sendError`, whose body is the container's HTML.
- The body is built under a cap of 65 536 bytes (`JsonOut.MAX_BYTES`). A reply that would pass it is **413**, never a
  cut document.
- A point the caller cannot read is answered as one that is not there, so an answer never tells a caller which paths
  exist. The permission is read on the target, as the caller (`types/servlet-write.md`).

## Set the scope before use

`scope` is empty by default and an empty scope serves nothing (a warning is logged at start). Set it to the one subtree
the servlet may reach, a slot ORD ending in a slash such as `station:|slot:/Drivers/`. The request only supplies a path
below it.

## A write

This template reads. A write adds a CSRF check, the permission on the target and a write with the caller's Context:
copy `types/servlet-write.md` and keep its five steps in order. `lint-servlet-write-guards` flags a servlet that drops one.

## Add to an existing module

1. Copy `files/ModuleA-rt/src` and `srcTest` into your module's `<Module>-rt/`.
2. Rename in the paths, file names and text: `com.example` (`com/example`) to your package group, `ModuleA` to
   `<Module>`, and the lowercase `modulea` to `<Module>` in lower case.
3. Add the type inside `<types>` of `<Module>-rt/module-include.xml`:

   ```xml
   <type class="com.example.ModuleA.BModuleADataServlet" name="ModuleADataServlet"/>
   ```
4. Copy the key lines of `files/ModuleA-rt/module.lexicon` into yours (each key once), and the `<p n=...>`
   row of its `module.palette` into yours, with your module's palette symbol in place of `@SYM@`.
5. Add to `<Module>-rt/<Module>-rt.gradle.kts`:

   ```kotlin
   dependencies {
     api(":web-rt")
     compileOnly("javax.servlet:javax.servlet-api:3.1.0")
   }
   ```
6. Add to the table of `MODULE-MAP.md` in the module root (renamed as in step 2). The rows name the tests the map requires,
   and every class under `model/` keeps its own `<Class>Test`:

   | Concern | Part | Files | Tests | Change here when |
   |---|---|---|---|---|
   | data-api | rt | ModuleA-rt/src/com/example/ModuleA/BModuleADataServlet.java; ModuleA-rt/src/com/example/ModuleA/model/DataAccess.java; ModuleA-rt/src/com/example/ModuleA/model/DataQuery.java; ModuleA-rt/src/com/example/ModuleA/model/DataReply.java; ModuleA-rt/src/com/example/ModuleA/model/DataRoute.java; ModuleA-rt/src/com/example/ModuleA/model/JsonOut.java | ModuleA-rt/srcTest/test/com/example/ModuleA/model/DataAccessTest.java; ModuleA-rt/srcTest/test/com/example/ModuleA/model/DataQueryTest.java; ModuleA-rt/srcTest/test/com/example/ModuleA/model/DataReplyTest.java; ModuleA-rt/srcTest/test/com/example/ModuleA/model/JsonOutTest.java; ModuleA-rt/srcTest/test/com/example/ModuleA/model/DataRouteTest.java | a route, a query bound, a permission decision, the reply shape or the size cap changes |
7. Run `toolbelt/run-pure-test.sh --all <root>/<Module>-rt` (0 failures), then `toolbelt/report-module.sh <root>` (0 FAIL).
