# Security — audit, RBAC, CSRF, secrets, injection

Four cross-cutting concerns every module must handle. Format per entry: what it is /
correct pattern / gotcha. Anti-patterns section at the end.

---

## 1 · Audit — who-changed-what

### 1.1 The null-Context double hazard

`parent.set(prop, val, null)` has **two** silent effects:

1. **Skips the audit record** — no entry appears in the audit history.
2. **Grants `BPermissions.all`** — the null context bypasses every permission check;
   any caller-supplied permission that would normally be refused is silently granted.

This is the most dangerous single-line mistake in a servlet handler.

**Correct servlet pattern:**

```java-pseudo
// Servlet or @NiagaraRpc handler — attribute the write to the real user
NiagaraSuperSession session = SessionManager.getCurrentNiagaraSuperSession();
Subject subject = session.getSubject();
BUser user = BUser.getUserFromSubject(subject);
Context cx = new BasicContext(user);              // import javax.baja.sys.BasicContext

component.set(myProp, newValue, cx);              // audit fires, permissions checked
component.invoke(myAction, arg, cx);              // same rule for invoke()
```

Both `set()` and `invoke()` must receive a real `Context`. Passing `null` to either
skips the record and opens the permission gate. [ev: code BAlarmList.java `new BasicContext(user)`; corpus B1316 §1316.2; devguide security/security.txt:159-173,215]

**Pass the caller's Context.** [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/security/security.txt:215`
Auditing a component change requires a Context with a non-null `BUser` on the modifying call. This matters even
when the caller's Context is available in `do<X>(…, Context cx)`, an `@NiagaraRpc` or `BIServerSideCallHandler`
method, or a job's `run(Context cx)`. The generated `other.setFoo(v)` passes null (`ComplexSlotMap.java:662`).
Use `other.set(prop, value, cx)` instead so the caller's identity reaches the permission check and the audit trail.
`toolbelt/lint-context-unused.sh` WARNs a method of those four kinds that sets another component and never names its
Context (it follows one level into private methods of the class; naming `cx` anywhere in the method clears the row;
the literal-null case stays with `lint-null-context-write`). `[ev: code ComplexSlotMap.java:662; corpus B1477 §1477.6]`

**A write with no Context at all is the same hazard in three more places.** `add(name, value)` and `remove(property)`
have no Context overload that a handler can skip, a generated one-argument setter passes null, and the body of a thread,
an executor task or a worker has no caller to take a Context from. `toolbelt/lint-null-context-write.sh` WARNs, on a
component other than `this`, an `add(` with two or three arguments, a `remove(` with one and a generated setter
`setX(v)` inside a `do<Action>` that has no Context parameter, a request handler (a `WebOp` or servlet request
parameter, `doGet`, `doPost`) and a thread body (a `run()`, or a lambda or anonymous class given to `new Thread(` or an
executor); in a thread body it also WARNs `set`, `setInt`, ... and `invoke` with no Context argument. A component
seeding itself (`this`, an own child) is no row; a Context captured from the caller and passed on is no row;
`// null-context-ok: <reason>` on the line above silences one. The platform checks the permission and writes the audit
record only when the Context has a user. [CERT-doc] `niagara-help/devguide-clean/security/security.txt:159-173,213-215`
(`set`, `add`, `remove`, `invoke` check permissions with a non-null Context and user; changes are audited only then).
`[ev: issue #1263]`

### 1.2 oBIX PUT attribution gap (known limitation)

Writes arriving via oBIX PUT go through a shared machine-level login user (not the
individual browser user). The audit entry shows the shared user name, not the human
operator. This is a Niagara platform limitation, not a module bug — document it in
your module's README so integrators are not surprised. [ev: corpus B829 §829.2; corpus B1273 §1273.2]

### 1.3 Servlet write audit — the customer-visible record `[ev: retro servlet-write-audit Δ1]`

Platform audit (§1.1) and a customer-visible audit are different deliverables: the station
audit history needs an admin and Workbench, a shared write-server/oBIX user erases the human
identity (§1.2), and a record nobody can read does not answer "who changed this".

**Contract — every servlet write handler (`doPost`/`doPut`/`doDelete`):**

1. **Record** user (the human identity, carried in the payload when a shared service account
   performs the station write), target ord/slot, old value, new value, source
   (`HMI` / `viewer` / `API`) and timestamp — for every accepted write, before answering success.
2. **Persist** the record in a BOUNDED store (ring of the last N entries, or a bounded history)
   that survives a station restart; never only in memory, never unbounded.
3. **Make it readable** to authorized users through a read endpoint; the dashboard's
   "recent changes" view reads that store, never the browser's local state.
4. **Echo what was stored:** the write response carries the value ACTUALLY stored (after
   coercion/clamping) — the same value the audit record holds as "new".

Still pass the real `Context` to `set()`/`invoke()` (§1.1) so the platform audit fires too.
Client side (per-field confirmation, recent-changes view):
[`dashboard.md` § Critical-write step-up auth](dashboard.md) — not restated here.

Enforced: `toolbelt/lint-write-path.sh` WARNs a src file that declares a servlet write handler
and contains no audit-recording call (an identifier containing `audit` invoked, getters and
comments excluded); advisory for legacy modules, `--strict` promotes it to exit 1.
`[ev: retro servlet-write-audit Δ2]`
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/security/security.txt:201-215`: the framework audits
property changes and action invocations, but only when the modification method is passed a non-null Context with a
non-null user (`lint-write-path`).

### 1.4 Code that bypasses or removes the audit from inside the module `[ev: issue #1209]`

**A history edit, clear or delete made for a user passes that user's Context.** A history connection opened with a null
Context edits and deletes records with no audit record, a clear made through it is recorded with no user, and with no
user the permission check grants everything (`LocalDbConnection.java:105-128`, `:293-303`, `:359-376`, `:400-417`;
`BLocalDbHistory.java:82-84`). A Context on the connection does not filter a READ: it is checked only for delete, clear
and rename (`:243-249`, `:344-349`, `:385-390`); resolve the history and test
`history.getPermissions(op).hasOperatorRead()`, or read through `getRelation(id, op)`. `ackAlarm` has no Context
overload and its handler checks no alarm class: look up the record's class and test operator write first (the platform's
own consoles do). `toolbelt/lint-history-null-context.sh` WARNs, in request-serving code (a servlet, an RPC, a
`do<Action>`): `history-edit` (a null-Context connection and an `update`, `clearAllRecords`, `clearOldRecords`,
`deleteHistory` or `deleteHistories` in the method), `history-read` (a `scan`, `timeQuery` or context-less `getRelation`
with no `hasOperatorRead()` before it) and `ack-no-class-check`; `// history-ctx-ok: <reason>` on the line above
silences one row. [CERT-doc] `niagara-help/devguide-clean/security/security.txt:213-215` ("Component modifications are
only audited when the modification method is passed a non-null Context with a non-null BUser"). The test-seeding recipe
`getDbConnection(null)` (`types/moduleTest.md`) is for test sources.

**Nothing in a module touches the auditor.** `Sys.setAuditor(null)` has no permission check, `Nre.auditor` is a public
static field and removing the security auditor needs only the permission `SET_SECURITY_AUDITOR` (`Sys.java:463-466`;
`Nre.java:137`, `:1392-1399`): one call from any code in the station VM switches the audit trail off and leaves no trace
(shut off this way in a recorded incident, B75 §75.2). `toolbelt/lint-auditor-tamper.sh` FAILs a reference to either
setter and an assignment to the field in main source (a read is no tampering; a string or comment that merely contains a
name is no reference; test sources are not read).
[CERT-doc] `niagara-help/devguide-clean/security/security.txt:213-215` (the audit exists only for a Context with a
user). `[ev: corpus B1471 §1471.3.2, §1471.3.4 items 7 and 8, §1471.3.5 ways 4 and 5]`

A third-party module's source is not read, so `toolbelt/verify-module.sh` checks its bytecode: the default
`auditor-tamper` check reads each class's constant pool and WARNs (FAIL under `--strict`) when a class refers to one of
the three names. A clean jar prints no row. `[ev: issue #1209]`

---

## 2 · RBAC — role-based access control

### 2.1 BPermissions bit table

`BPermissions` encodes six bits. The two tiers (operator / admin) each carry read,
write, and invoke:

| Constant | Bit | Meaning |
|---|---|---|
| `operatorRead` | 1 (0x01) | operator can read |
| `operatorWrite` | 2 (0x02) | operator can write |
| `operatorInvoke` | 4 (0x04) | operator can invoke actions |
| `adminRead` | 16 (0x10) | admin can read |
| `adminWrite` | 32 (0x20) | admin can write |
| `adminInvoke` | 64 (0x40) | admin can invoke actions |
| `all` | 119 (0x77) | all bits set — null-Context grants this implicitly |

Usage: `perms.has(BPermissions.operatorWrite)` — returns true when the permission set
includes the required bit. [ev: code BPxViewTag.java `BPermissions.operatorRead`; devguide security/security.txt:97,220-222]

### 2.2 Slot tier selection

`Flags.isOperator(component, slot)` returns `true` when the slot carries the
`OPERATOR` flag; it picks the operator tier for that slot's permission check.
Slots without `OPERATOR` default to the admin tier.

**Rule of thumb:** leave `Flags.OPERATOR` off every destructive or irreversible action, so it needs `adminInvoke`
(`faultReset`, `clearHistory`, device wipe). For a read-only status action that
an operator panel calls, add `Flags.OPERATOR` to reduce the required permission
to `operatorInvoke`. [ev: code docSource Flags.java:191,451; BUser.java:1680-1686]

### 2.2a Slot flags are not a security boundary `[ev: retro n4-course-slots-components-contracts Δ2]`

`set(prop, value, cx)` with a user checks only operator vs admin write (`BUser.checkWrite`, vineflower baja 4.14.0.162
`javax/baja/user/BUser.java:902-912`); it does not look at READONLY. READONLY counts in `BComponent.canWrite(OrdTarget)`
(vineflower baja 4.14.0.162 `javax/baja/sys/BComponent.java:925-939`), which a surface that asks the `OrdTarget` honours; whether every remote surface
asks is not verified. CONFIRM_REQUIRED is a UI hint. A user with admin write can also change a frozen slot's flags:
the `setFlags` path calls the no-op hook `checkSetFlags` (`BComponent.java:619`) and has no frozen-READONLY check
(corpus B1231 §1231.9). So: protect a slot with the operator/admin tier and categories (§ 2.2), gate sensitive values
in the setter path with the Context's permissions, and override `checkSetFlags` (throw a
`LocalizableRuntimeException`) when a flag must not be cleared.

### 2.3 Fail-closed authorization default for WB controls and PX widgets [ev: retro honeywell-wb-rt-wb-deltas Δ3]

A control whose authorization mixin or PIN slot is absent must be **DISABLED and HIDDEN** by default — never open-by-default. The rule applies to both Workbench manager rows and PX widgets:

1. Treat an absent authorization mixin as no access. In Galileo a pin of `-1` means any level passes once the user carries the mixin, so `-1` is not the closed state (corpus B1079).
2. On `loadValue()` or render, check the pin against the current session's permissions.
3. If absent or insufficient: call `widget.setEnabled(false)` **and** `widget.setVisible(false)`.
4. Never fall through with `setEnabled(true)` when the authorization check returns an inconclusive or missing result.

A missing mixin ≠ "unprotected"; it equals "no access". See `types/wb-widgets.md §Integer visibilityPin/actionPin` for the integer-pin slot pattern and `types/wb-widgets.md §Good -wb artifact doctrine` rule 11. `[ev: corpus B1079]`

### 2.4 `post()` drops the caller's RBAC context — always check permission before post() `[ev: retro module-hardening-failure-modes-deltas Δ4]`

`BComponent.invoke(action, arg, context)` enforces permission via `checkInvoke` on the caller's `context` (operator = bit 4 `operatorInvoke`; admin = bit 64 `adminInvoke`; a null context skips the check and is **system-privileged**).

**The default `post()` is DIFFERENT:** `post(action, arg)` enqueues the dispatch asynchronously. The enqueued invocation runs with **NO RBAC enforcement** — the caller's `Context` is dropped entirely. The dispatched action executes as system-privileged regardless of who posted it, and writes **no audit record**, even for a logged-in user: the framework writes it only when the Context has a user (`com/tridium/sys/engine/EngineUtil.java:33-35`). A `post()` override that queues `new Invocation(this, action, arg, cx)` keeps the Context (`javax/baja/util/Invocation.java:24-26`): that run is permission-checked and audited. `toolbelt/lint-async-audit.sh` WARNs a visible `ASYNC` action whose class has no such override. `[ev: issue #1208]` `[ev: corpus B1477 §1477.2]`

**Security rule:** check the caller's permission yourself **before** calling `post()` for any action that requires `OPERATOR` or `ADMIN` authority. Pattern:

```java-pseudo
// Before posting a privileged action
BUser user = cx.getUser();  // cx = the caller's Context
if (user == null) throw new PermissionException("no user");
user.checkInvoke(myComponent, myAction);  // throws PermissionException if denied
post(myAction, arg, cx);  // safe to post after the check
```

Never rely on the framework to enforce RBAC across the `post()` boundary. This complements §1.1 (null-Context write hazard): that rule covers `set()`/`invoke()` with explicit null; this rule covers the default `post()`, which implicitly drops context on every call.

**Gate:** `toolbelt/lint-post-permission.sh` FAILs a `post(` in a request, RPC or `do<Action>(…, Context)`
handler with no `checkInvoke`/`checkWrite`/`getPermissionsFor`/`canInvoke`/`hasOperatorInvoke`/`hasAdminInvoke`
before it, in its own body or in a private method of the class that it calls (one level)
(`BComponent.java:590-593`, 4.15.6.20 :1259-1262, drops `cx`; `EngineManager.java:310` invokes with `null`).
Waive one post
with `// post-permission: ok <reason>` on its line or the line above. `report-module` runs it on every artifact's
`src/`.
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/security/security.txt:159-175`: `set()`, `add()`,
`remove()` and `invoke()` check permissions only when a non-null Context carries a non-null user; with none, nothing
is checked. Not documented by Tridium (`lint-post-permission`): that `post()` drops the Context
(`BComponent.java:590-593`, 4.15.6.20 :1259-1262); that part is read from the code.

**Worker threads keep the caller's Context.** When an action hands work to its own thread or executor, capture
the action's `Context` before the hand-off and pass it to every `BOrd.get/resolve`, BQL query and `toString(cx)`
inside the worker: with `null`, BQL and file reads are no longer filtered by the invoking user (§ 4.4) and value
text falls back to the default locale. `[ev: retro review2-signing-build-route Δ5]`

### 2.5 oBIX exposure — licence, writes, watches, hidden ≠ protected `[ev: retro devguide415-r2-drivers-protocols Δ9]`

The client A read/write users talk oBIX (`types/dashboard.md` § Facade contract). Rules for the station side
(4.15.6.20 guide; encoder read in obixDriver-rt 4.14.0.162 vineflower; other versions not verified):
- **Licence:** the server needs the `obixDriver` feature with `export=true` and the `web` feature
  (`Obix/LicenseRequirement-OBIXDriver-9F25675C.txt:9` "To support an oBIX server, the obixDriver license"). Server disabled → HTTP 410 to every request; enabled but
  unlicensed (fault) → HTTP 500 (`Obix/obixDriver-ObixNetwork.txt:19` "true (default) or false").
- **External writes to a control point** go through an `ObixExport` descriptor at a priority level the module
  never drives; a level that is already linked faults the descriptor (`Obix/obixDriver-ObixExport.txt:19-20` "Reports the health of this manager view. It").
  `set` (fallback, persists) and `override` (timed) are different writes: pick one on purpose (corpus B607 §607.2).
- **Watches** are leased: a client polls the watch well inside the lease and re-creates it after a lease expiry;
  the client driver's requested lease is the larger of 2 × interval and interval + safety factor
  (`Obix/obixDriver-ObixClient.txt:30` "Watch Safety Factor"). `[ev: corpus B1343]`
- **HIDDEN is not protection.** The encoder drops a HIDDEN slot from child listings only (`ObixEncoder.java:588-589`);
  a direct request for the slot's path checks `canRead()` alone (`ObixEncoder.java:234-236`). The boundary for the
  read user is categories and permissions, never the flag. `[ev: corpus B1347 §1347.1]`
  `[ev: retro devguide415-r3-web-session-headers Δ6]`
- Bind each oBIX user to the authentication scheme its client actually speaks (corpus B605).

### 2.6 Least privilege for a module's users `[ev: retro devguide415-r2-security-tags-analytics Δ2]`

The README names the category and role each module user needs (read user, write user, kiosk user) instead of
`admin`. Facts that shape that role (4.15.6.20 `StationSecurity/` guide; corpus B1326 rows 4-7):
- **Ancestors are automatic:** a user granted a component by category gets operator read-only on its ancestors so
  the tree stays navigable; the station recomputes this periodically, and CategoryService `Update` forces it
  (`role_AncestorPermissions.txt:7-9`). Do not add categories to parent folders just for navigation.
- **Histories need the operator tier:** history views open only with the operator permission level set and
  operator read (`r`) granted (`role_HistoryPermissions.txt:7`). Test a module's history ext with an operator user.
- **`UserService` slots are per own account:** with the Operator flag on the slot, `r` reads and `rw` writes the
  user's own Email, Password, Cell Phone and Facets; all other users stay hidden. A self-service password change
  needs `rw` on `UserService.Password` (`role_UserServiceComponentPermission.txt:26-39`).

### 2.7 `@NiagaraRpc` is never `unrestricted`, and a mutating RPC checks write `[ev: corpus B752 §752.2]`

An RPC (`baja.rpc` over fox, box or web) runs for any authenticated user unless the annotation or the body checks a
permission. The annotation's attributes are `transports` (required), `permissions` (default `"I"`),
`protectedTargets` and `isSecure` (`javax/baja/rpc/NiagaraRpc.java:15-23`). The station compares `permissions`
case-insensitively and takes `"unrestricted"` and `""` as no requirement, also inside a nested `@Protected`
(`com/tridium/util/NiagaraRpcUtil.java:138-151`, `:161-166`); a literal `w` or `W` in it is a check the station
enforces itself (`:138-171`).
- **No `permissions = "unrestricted"` (or `""`).** The station's own classes use it for public read-only helpers
  (`BFormatRpc.java:38`, `BUserService.java:411`), but not only there: the stock schedule RPC declares all nine methods
  `unrestricted`, one of them the mutating `save`, which checks operator write in a private helper
  (`getSourceComp(sourceOrd, BPermissions.operatorWrite, cx)`) and has no write call of its own in the body
  (`BScheduleRpc.java:54-196`, `:242-251`). A module's RPC is not that: the browser is never the boundary, and
  copying the stock pattern meets the lint's `unrestricted` FAIL. `[ev: code BScheduleRpc.java:54-196]`
- **Every mutating RPC checks write before its first write:** `BPermissions.has(OPERATOR_WRITE)` (or
  `hasOperatorWrite()`, `checkCanWrite`, `requireTargetWrite`; `types/dashboard.md` RBAC, `types/servlet-write.md`),
  or a literal `permissions` holding `w`/`W`. A write is `.set(`, `.invoke(`, a typed setter with two or more
  arguments, or a `doXxx(` call.
- **Lint:** `toolbelt/lint-niagara-rpc.sh <src-root>...` FAILs `unrestricted`, `unguarded-write` and a bare waiver
  (rule `go/internal/lint/rules/niagararpc`). It reads the method body and, one level, the private methods of the class
  it calls: a write further away, a Slot-o-Matic setter `c.setFoo(v)` and a `permissions` held in a constant are not
  seen. A reviewed exception carries
  `// lint-niagara-rpc: reviewed <reason>` on the line above the `@NiagaraRpc` or on a line through the method
  name; the reason is mandatory. The stock schedule RPC's shape is kept as fixtures (`tests/fixtures/lint-niagara-rpc/
  BStockSchedule*.java`): the lint reports `unrestricted` on every method, and the route is the waiver with a reason
  such as "operator write is checked in getSourceComp before any write". A copy whose `save` also writes in its own
  body after that helper (`source.set(...)`) gets `unguarded-write` too: a permission check in a helper is not a guard
  the lint knows, an accepted false positive (decision #1341: no data flow) that the same waiver covers.
  **Run it by hand** on an RPC's source root when you add or change an `@NiagaraRpc`: `report-module` does not run it,
  because `unrestricted` also FAILs a read that exposes nothing (a constant table, a pure conversion of the caller's
  own input); read each row. [ev: issue #1801]
- **Two wires, one rule:** `baja.rpc` rides BOX `sys/rpc` and `/rpc` is plain HTTP with CSRF; `transports` names each
  wire the method serves (`types/data-access.md` § 8).
- **The stock schedule RPC is the example:** `ScheduleRpc` is `unrestricted` at the annotation, and its `save` checks
  operator write on the schedule inside the method, once and on no child; what it validates, audits and persists is in
  `types/schedule-editing.md`. `[ev: corpus B1490 §1490.4]`

### 2.8 An RPC that applies a client copy: token, validator, read-only, Context `[ev: corpus B1490 §1490.6]`

An "edit it in the browser, save it back" feature fetches a copy of a component, lets the client edit it and sends the
whole copy to one RPC that merges it into the live component. The stock schedule editor is that pattern, and a
module author copies it. Four things the browser hides are open to a second client (the Workbench, a script, a direct
call). Worked example: the stock `save` of the schedule editor, 4.14.0.162; the classes named are identical in
4.15.6.20 `[ev: corpus B1490 §1490.8]`. For such an RPC:

1. **Carry a version token, and compare it inside the RPC.** A slot such as `lastModified`, read from the live
   component and refused when it differs from the copy's; a component with no such slot gets one. The stock merge skips
   `lastModified` and nothing compares it
   (`organized/schedule/schedule-rt/vineflower/com/tridium/schedule/ScheduleUtil.java:226`), so the second of two saves
   removes what the first added after the second's read and reverts what it changed
   `[ev: corpus B1490 §1490.6.1]` `[ev: corpus B1490 §1490.6.2]`. The merge is a whole-tree replace, not a patch: it
   removes every live non-frozen child the copy lacks
   (`organized/schedule/schedule-rt/vineflower/com/tridium/schedule/ScheduleUtil.java:279-286`)
   `[ev: corpus B1490 §1490.3.3]`. A check just before the write narrows the window and does not close it
   `[INFER]` `[ev: corpus B1490 §1490.6.3]`.
2. **Re-run on the station every rule the browser checks.** A second client skips the browser. The editor checks
   overlap and start-before-finish in the browser
   (`organized/schedule/schedule-ux/vineflower/rc/baja/fe/TimeScheduleEditor.js:72-118`); `save` accepts a date range
   that starts after its end and 31 February, because `ScheduleValidator` runs only in the `validateSchedule` RPC
   (`organized/schedule/schedule-ux/vineflower/com/tridium/schedule/ux/rpc/BScheduleRpc.java:73`), the Workbench field
   editor and the Hx events table `[ev: corpus B1490 §1490.5.2]`. The validator hook `save` does call iterates
   properties of type `BIScheduleValidator`
   (`organized/schedule/schedule-rt/vineflower/com/tridium/schedule/ScheduleUtil.java:355-362`), and no class under
   `organized/` implements that interface, so the call validates nothing in a stock station
   `[ev: corpus B1490 §1490.5.2]`.
3. **Refuse when the component is read-only in the same sense the widget shows: every input of that answer, not only
   the permission.** The widget goes read-only when the parent slot is read-only, the user lacks operator write, or the
   schedule has an `ext` child (an imported schedule)
   (`organized/schedule/schedule-rt/vineflower/com/tridium/schedule/BScheduleSnapshotHandler.java:163`). `save` checks
   only operator write on the schedule
   (`organized/schedule/schedule-ux/vineflower/com/tridium/schedule/ux/rpc/BScheduleRpc.java:125`), so an imported
   schedule and a read-only parent slot are writable by a direct call `[ev: corpus B1490 §1490.4]`. Compute the
   answer in one method that both the options call and the write call use.
4. **Say whether the writes carry the user's Context, or the method writes its own record; never leave both out.**
   The slot map checks permission per slot and writes its record only when the Context holds a user
   (`organized/baja/baja/vineflower/com/tridium/sys/schema/ComplexSlotMap.java:662-666`). The stock merge writes
   without a Context
   (`organized/schedule/schedule-rt/vineflower/com/tridium/schedule/ScheduleUtil.java:234`), so it gets neither, and its
   helper writes its own audit record only when a user name exists
   (`organized/schedule/schedule-rt/vineflower/com/tridium/schedule/ScheduleUtil.java:208`)
   `[ev: corpus B1490 §1490.3.3]`. § 1.1 has the general null-Context hazard.
5. **Say what happens to the children the client copy does not have.** A replace deletes them (rule 1); a patch
   leaves them. Choose, and state it in the design.
6. **Never swallow a failed merge and fall back to a plain copy without telling the caller.** The stock helper
   catches any exception, prints the stack trace and runs `copyFrom`; the caller sees success and nothing is audited
   (`organized/schedule/schedule-rt/vineflower/com/tridium/schedule/ScheduleUtil.java:200-203`)
   `[ev: corpus B1490 §1490.3.3]`.

The stock class fails rules 1 to 3 and 6. The write check of § 2.7 is needed and covers none of the six. No lint checks
this yet (`lint-niagara-rpc` reads the permission check before a write, § 2.7; `lint-null-context-write` an
explicit null Context, § 1.1). `ORCHESTRATION.md` § 3.b item 13 asks the six at design time.

### 2.9 One write, four channels — the same rules on every path `[ev: corpus B1477 §1477.5]`

A slot is written from Workbench (Fox), from a browser (BOX), over oBIX and by your own servlet or RPC. All of them end
in `set` and `invoke` on the component, so the permission check and the audit record are one gate when the Context
carries the user. The channels differ in who supplies that Context, on which thread, and what the module has to add by
hand. A user with a session passes through the slot map; a path the module writes passes only what the module passes.

| Channel | Context the write carries | CSRF token | What the module must add |
|---|---|---|---|
| Fox / Workbench | the session's Context, with a user | not HTTP | nothing: the slot map checks and audits as that user |
| BOX / browser | `BoxOp` over the request's `WebOp`, with a user | none on `/box` | nothing for a set; an RPC method checks by hand |
| oBIX | the `BUser` is the Context | none | nothing for a PUT or a POST |
| your servlet or RPC | the `WebOp`, only if the code passes it on | only if the code verifies | the Context, the target check, the token |

`[CERT]` for the Context column, from the code paths of B1477 §1477.5 (`BComponentSpaceSessionHandler.java:763-771`,
`ObixUtils.java:558`, `WebOp.java:37-39`). That the same operation can be accepted on one channel and refused on another,
because a path passes a different Context or no validator runs, is `[INFER]` from those paths: no lab run has compared
the four channels yet.

**Parity checklist for a write path the module adds** (a servlet, an RPC, a call handler, a job):

1. **The caller's Context on every `set` and `invoke`.** A null Context skips the audit record and every permission
   check passes (§ 1.1, § 4.4).
2. **The permission on the target**, asked of the target and not of the servlet or the user
   (`types/servlet-write.md`). `toolbelt/lint-servlet-write-guards.sh` and `toolbelt/lint-niagara-rpc.sh` read it.
3. **One validator for every path.** A range or enum rule lives in the component's property validator or in one pure
   function that every write path calls. The framework runs a validator only when the Context has a user (or the set
   forces it), so a link, a timer or a write with a null Context skips it: clamp in the logic as well
   (`types/logic.md` § Tridium rt idioms, "A validator does not guard link-fed values").
4. **The CSRF token on a browser write.** BOX and oBIX do not ask for one; a servlet asks for it only when its code
   does (§ 3).
5. **The audit record through the slot.** Write the slot with the caller's Context rather than a field or a side store
   that no audit sees (§ 1.3, § 1.4).
6. **A rule for two writers.** The last write wins on every channel; a servlet that must not overwrite a newer value
   carries a version (`types/servlet-write.md` § Concurrency).

A new write channel is not done until each item has a test that goes through that channel.
`[ev: code ComplexSlotMap.java:490]` `[ev: corpus B1232 §1232.4]`
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/security/security.txt:159-173` (permissions are checked
only "if a non-null Context is passed with a non-null BUser"). Not documented by Tridium: the per-channel Context
and the validator condition; they rest on the source cited above.

---

## 3 · CSRF + secrets

A servlet write path needs both the CSRF token and the caller's permission on the written TARGET (never on the
servlet or the user): the copy-ready template is `types/servlet-write.md`, linted by
`toolbelt/lint-servlet-write-guards.sh`. `[ev: retro mcpn4-history-batch-tools Δ6]`

### 3.1 Official CSRF filter (preferred)

`javax.baja.web.filters.CsrfProtectedFilter` is the platform-provided, correct CSRF
guard. Wire it in `web.xml` for every servlet that mutates state:

```xml
<!-- web.xml — protect POST on your custom servlet -->
<filter>
  <filter-name>csrfMyServlet</filter-name>
  <filter-class>javax.baja.web.filters.CsrfProtectedFilter</filter-class>
  <init-param>
    <param-name>httpMethod</param-name>
    <param-value>POST,PUT</param-value>
  </init-param>
</filter>
<filter-mapping>
  <filter-name>csrfMyServlet</filter-name>
  <url-pattern>/myServlet</url-pattern>
</filter-mapping>
```

`httpMethod` is split on `,` and matched exactly against `getMethod()` (javap of web-rt.jar 4.15.6.20
`CsrfProtectedFilter.init`/`doFilter`; census: `unzip -p` of the 14 `WEB-INF/web.xml` under 4.15.6.20 `modules/`), so write it without spaces and list every mutating method the servlet
accepts. The shipped 4.15.6.20 modules use `POST`, `POST,PUT`, `GET,POST` or `GET`; none lists `DELETE`
(6 of the 14 jars with a `WEB-INF/web.xml` map the filter, e.g. web-rt `POST,PUT`
(`organized/web/web-rt/extracted/WEB-INF/web.xml:35`, the 4.14.0.162 copy),
bacnetAws-rt `:27` `GET,POST`). Add `DELETE` only if your servlet accepts it.

The token must travel with every mutating request. Three carrier options:

- **AJAX header (strongly preferred for POST/PUT):** `"x-niagara-csrfToken": token`
- Query string: `?csrfToken=<token>` (GET only, state-read operations)
- Form field: auto-embedded in all Niagara profiles

Retrieve the token in JS: `csrfUtil.getCsrfToken()` (bajaux) or `hx.getCsrfToken()`
(HxViews). In Java: `SessionManager.getCurrentNiagaraSuperSession().getCsrfToken()`.
[ev: devguide security/csrfProtection.txt:81-98; code bacnetAws BackupCommand.js `x-niagara-csrfToken`]

**Legacy fallback note:** our modules currently use the `X-Requested-With` header
guard as the CSRF check. That is a weaker heuristic — valid for same-origin XHR, but
not a token-based proof. Migrate to `CsrfProtectedFilter` in new modules; keep the
`X-Requested-With` check only where a full migration is not yet planned.

### 3.2 BPassword — safe handling

`BPassword` is a guarded value. Rules:

- `toString()` returns the masked string `"--password--"` — safe to log, safe in
  error messages.
- `getValue()` returns the plaintext `String`; `getSecretChars()` returns a `SecretChars`. It requires a Java security privilege;
  call it inside `AccessController.doPrivileged(...)` (§ 11). **Never log the result.**
- Use `SecretChars` (try-with-resources) to zero the char array after use — prevents
  the plaintext from sitting in a GC-able heap object.
- A secret a component must keep is a `BPassword` **slot**: a private Java field is not saved to `config.bog`
  and is lost on restart. `[ev: corpus B1416 §1416.4 b]` `[ev: retro course-recordings Δ7]`

```java-pseudo
try (SecretChars sc = AccessController.doPrivileged(
         (PrivilegedAction<SecretChars>) myBPassword::getSecretChars)) {
    // use the chars; zeroed on close
}
// Never: log.info("password=" + myBPassword.getValue())
```

`SecretChars` is `AutoCloseable` and its `close()` is `Arrays.fill(value, 0)` (javap on the 4.15.6.20 bin/ext nre jar).
[ev: code docSource BPassword.java:440-450, :486-492] [deferred: unverifiable — the nre jar lives only in the Windows Niagara 4.15.6.20 home, in no tree the resolver reads]

### 3.3 Credential header redaction in structured logging [ev: retro honeywell-wb-rt-wb-deltas Δ7]

Redact `Authorization`, `X-Api-Key`, and similar credential headers **at every log level, including `FINEST`**. A cloud/HTTP connector that logs the full `HttpURLConnection` request properties at FINEST leaks Bearer tokens to the station log history:

```java-pseudo
// WRONG — logs the Authorization header value at FINEST
LOG.finest("request headers: " + conn.getRequestProperties());

// CORRECT — redact before logging
private static final Set<String> REDACT_HEADERS =
    Collections.unmodifiableSet(new HashSet<>(Arrays.asList(
        "Authorization", "X-Api-Key", "X-Auth-Token")));

Map<String, List<String>> safe = new LinkedHashMap<>();
for (Map.Entry<String, List<String>> e : conn.getRequestProperties().entrySet()) {
    safe.put(e.getKey(),
             REDACT_HEADERS.contains(e.getKey()) ? Collections.singletonList("***") : e.getValue());
}
LOG.finest("request headers: " + safe);
```

The production log level is typically INFO, but a support engineer enabling FINEST for diagnostics must not accidentally capture credentials. Add this guard to any code that iterates HTTP headers or logs connection state. `[ev: corpus B1082]`

**Security messages carry no stack trace:** `log(Level, msg, ex)` appends the exception's trace; for an
authentication, authorization or crypto failure log the message only (`log(Level.WARNING, msg)`). `[ev: corpus B1418 §1418.2 d]` `[ev: retro course-recordings Δ7]`

### 3.4 Unattended panels — session lifetime and client-certificate SSO

A wall panel's session ends by idle auto logoff, by the 4.15 absolute logoff, or by a reboot; the recipe and the
kiosk-user checklist live in `types/dashboard.md` § Session lifetime. For a panel that must log back in on its
own after a reboot, prefer client-certificate SSO over a stored password: a `ClientCertAuthScheme` (one ships by
default) with Auto Attempt Single Sign-On = true and Ignore Auto SSO if User Cookie Present = false
(4.15.6.20 guide `Touch/SettingUpAuth-1ABCB56A.txt:12,21` "By default, this station comes with one ClientCertAuthScheme."). `[ev: retro devguide415-r2-web-ui-hmi Δ7]`
`[ev: retro devguide415-r3-web-session-headers Δ2]`

---

## 4 · Anti-injection — BQL and ORD

BQL has **no parameterized query API**. Constructing a query by string concatenation
with user-supplied input is a direct injection vector. Where tags can express the query, NEQL is the
injection-safe route: it "supports parameterized queries" (devguide `neql.txt:16`), reading `{facetName}`
values from the resolve Context — `BOrd.make("neql:childValue50 = {integerValue50}").resolve(root, facets)` with
`facets = BFacets.make("integerValue50", 50)` (`neql.txt:262-285`; recipe in `types/logic.md` § Ship a tag dictionary). `[ev: corpus B1308 §1308.2 C3]`
`[ev: retro devguide415-nav-subscriptions-tags-ords Δ9]`

### 4.1 Safe literal embedding

```java-pseudo
// SAFE: escape the value before embedding
BSimple userVal = BString.make(req.getParameter("name"));
String literal  = BqlQuery.toBqlLiteral(userVal);      // quotes and escapes
String bql      = "bql:select * from module:MyType where displayName=" + literal;

// SAFE: escape a slot name from user input
String safeName = SlotPath.escape(rawSlotName);
```

[ev: code tagdictionary-rt javax/baja/tagdictionary/BRelationInfoList.java:98,100 `SlotPath.escape(...)`; code bql-rt javax/baja/bql/BqlQuery.java:87 `toBqlLiteral`]

### 4.1a BQL literal rules `[ev: corpus B1237 §1237.6]`

Paths are `bql-rt/…` (vineflower) unless named.

- **The whole query text is slot-unescaped before it is tokenized** (`javax/baja/bql/BqlQuery.java:22-25`): a `$xx`
  sequence in an embedded value is decoded first. To match a literal `$20` write `'%$2420%'`. `toBqlLiteral`
  slot-escapes the encoded value (`BqlQuery.java:87-97`), so § 4.1 round-trips; a raw string concatenation does not.
- **Enum literals** take the frozen-enum dot form `<module>:<Enum>.<tag>` (`alarm:SourceState.offnormal`); the
  parser accepts only a `BFrozenEnum` there, else `invalid.enum.tag` (`com/tridium/bql/compiler/ExprParser.java:398-414`).
  A dynamic enum cannot use the dot form.
- **Alarm scans:** query `FROM openAlarms` (or `ackPendingAlarms`) when only those rows matter — the extent names
  are case-sensitive (`alarm-rt/…/BAlarmDatabase.java:228-231`); a BQLTIME window bounds the rest, and that it
  narrows the record scan is `[INFER]`.
- **Custom functions** are called `<module>:<Type>.<fn>(args)` (`ExprParser.java:390,398-403`; devguide `bql.txt:165`);
  user-defined aggregates are "still considered experimental" (devguide `bql.txt:232`).

[ev: retro n4-course-drivers-bql-ords-files Δ2]

### 4.2 BOrd from client input — allowlist prefix mandatory

`BOrd.make(clientOrdString)` executed without validation lets a caller reach any
station resource, file, or remote host reachable from the server.

```java-pseudo
// Require a known-safe prefix before resolving
String raw = req.getParameter("ord");
if (raw == null || !raw.startsWith("slot:/MyModule/")) {
    resp.sendError(400, "ord not allowed");
    return;
}
BOrd ord = BOrd.make(raw);   // only after allowlist check
```

Never accept an arbitrary BOrd from client-supplied input without an allowlist prefix
check. [INFER] `lint-arbitrary-ord.sh` WARNs on `BOrd.make(<variable>)`; waive a reviewed call with a reason marker.
[CERT-doc] `niagara-help/versions/4.15.6.20/bajadoc-clean/javax/baja/naming/BOrd.txt:7-14` defines an ORD as one or more
scheme-specific queries joined by `|`. Check the whole chain, not just the first scheme. The allowlist is kit policy.

### 4.3 Lexicon text in HTML — `getHtmlSafeText`

A lexicon value rendered raw into HTML is an XSS vector.
Servlet and HTML output uses `lex.getHtmlSafeText(key)` (or `getHtmlSafeText(key, args…)`), which returns
`Encode.forHtml(getText(key))`; the same method exists on `LexiconText` and `LexiconModule`. It encodes for HTML
element content only: JavaScript, URL and attribute contexts still need their own encoder. A missing key comes back
encoded too. `[ev: corpus B1418 §1418.1]` `[ev: retro course-recordings Δ6]`

### 4.4 A permission check is only as good as the Context behind it `[ev: retro devguide415-r2-runtime-contracts-formats Δ2]`

- `BComponent.getPermissions(cx)` returns `BPermissions.all` when `cx` is null or carries no user (vineflower baja
  4.14.0.162 `BComponent.java:896-903`; devguide source 4.15.6.20 `BComponent.java:1971-1982`).
- `OrdTarget.canRead/canWrite/canInvoke` ask the target's `BIProtected` with the resolve Context and return
  **true when there is no security target** (vineflower baja 4.14.0.162 `OrdTarget.java:281-294`; devguide source
  4.15.6.20 `OrdTarget.java:476-503`). So `ord.resolve(base, null)` followed by `canRead()` is a gate that never
  closes. Resolve with the caller's Context: a servlet with its `WebOp`, an action with its own `cx`, a worker
  with the Context captured before the hand-off (§ 2.4). Recipe: `types/logic-authoring.md` § ORD resolution.
  `[ev: corpus B1316 §1316.2]`
  [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/security/security.txt:159-173`: `BComponent` methods
  such as `set()` and `invoke()` check permissions when the supplied `Context` carries a non-null `BUser`.
  `[ev: issue #1257]` `[ev: corpus B1470 §1470.4]` The `OrdTarget` behavior above comes from code, not this contract.
  `toolbelt/lint-ord-target-context.sh` WARNs a `canRead()`, `canWrite()` or `canInvoke()` asked of an `OrdTarget`
  resolved with `resolve(base)`, `resolve(base, null)`, `get()` or `get(base)` (a variable assigned in the method, or
  the call chain), and `lint-servlet-write-guards` no longer counts such a test as the target check of a write
  (`no-target-permission`). The same lint WARNs `cx.getUser().x()` or a bare `getUser().x()` in a `do<Action>` or
  `changed` body with no `cx != null` or `getUser() != null` test before it: a link or a timer reaches that code with a
  null Context. `// ord-context-ok: <reason>` on the line above turns a row into an ADVISORY row that prints the reason.
  In the handler of an `ASYNC` action of a class with no `post()` override that queues `new Invocation(this, action, arg,
  cx)` the Context is null on every queued run, so the same lint names that case in its own row: read the caller before
  posting, or keep the Context in `post()` (`types/actions.md` § 2). `[ev: issue #1561]`

- **A custom `BOrdScheme`** (registered with `ordScheme="id"`, `types/module-wiring.md`) returns its own
  `OrdQuery` from `parse(body)` (default: a `BasicQuery`), implements `resolve(OrdTarget base, OrdQuery query)`
  (docSource 4.14.0.162 `javax/baja/naming/BOrdScheme.java:105-119`), throws `InvalidOrdBaseException` for a base it
  cannot use (shipped precedent `BSlotScheme.java:194`, same copy) and `UnresolvedException` for a miss, and checks
  `canRead()` on every hop it returns, so the scheme cannot be a side door around permissions.
  `[ev: retro devguide415-nav-subscriptions-tags-ords Δ8]` `[ev: corpus B1308 §1308.1]`

---

## 5 · Licensing your own module

Where a service sits in the station, when the check runs in its start sequence and how to test a service:
`types/service.md` § 4-6.

`BILicensed` is the interface to implement when a module requires a Niagara license
feature. Call `feature.check()` in `serviceStarted()` so the station reports a clear
fault immediately if the license is absent, rather than silently allowing unlicensed
operation until the first use:

```java-pseudo
// In your BNetwork or BService subclass
@Override
public void serviceStarted() throws Exception {
    super.serviceStarted();
    Feature f = getLicenseFeature();  // implement BILicensed
    if (f != null) f.check();         // throws LicenseException if absent
}

@Override
public final Feature getLicenseFeature() {
    return Sys.getLicenseManager().getFeature("yourVendor", "yourFeature");
}
```

[ev: code BAaPhpNetwork.java `getLicenseFeature()`; code BBacnetAwsNetwork.java `getAwsLicenseFeature()` :127]

### 5.1 · Ongoing-work gate — `serviceStarted()` only guards STARTUP `[ev: retro secure-authoring-isoperational-gate Δ1]`

The framework's own license enforcement is **advisory, not blocking**: `BAbstractService`'s
`checkLicense()` sets a fatal fault and logs SEVERE on an unlicensed/expired feature, but the
engine caller (`ServiceManager.startService`) runs the subclass's `serviceStarted()`
unconditionally right after — there is no fault guard between them, and the whole call is
wrapped in a `catch(Throwable)` that logs and continues station boot. So relying on the
framework to withhold start on its own is wrong: the `feature.check()` throw in
`serviceStarted()` above only aborts **startup**. A service that does nothing further is
protected. A service whose later callbacks (`changed()`, timers, servlet write handlers) keep
acting is NOT — they still fire while the station displays a fault.

A licensed service must therefore also gate its ONGOING work on `isOperational()`:

```java-pseudo
@Override
public void changed(Property p, Context cx) {
    super.changed(p, cx);
    if (!isOperational()) return;   // !isFatalFault() && !isDisabled() && !isFault()
    // ... licensed work here ...
}
```

This is exactly what the shipped Tridium services do by convention — `BAlarmService`,
`BSearchService`, `BHierarchyService`, `BTagDictionaryService`, `BBatchJobService`, `BBoxService`,
and `BCloudConnector` all gate ongoing work on `isOperational()` / `isFatalFault()` — but nothing
in the framework forces it, so a module that skips the gate runs unlicensed under a fault icon.

[ev: corpus B1143 §1143.2-3 — BAbstractService.java:332-393,519-523]
[ev: corpus B1145 — ServiceManager.java:291-322]
[ev: corpus B1146 — BAlarmService.java:289,397,448,578 et al.]

Lint: `toolbelt/lint-license-isoperational-gate.sh` (advisory WARN, run by `report-module.sh`) flags a class
whose `getLicenseFeature()` returns a feature (not the `return null;` default) and whose `changed()`, action
(`do<Name>`, where `Clock.schedule` timers land) or servlet write handler (`doPost`/`doPut`/`doDelete`/`doPatch`) acts
with no `isOperational()`/`isFault()`/`isFatalFault()` call in its own body. A gate placed in a helper the callback
calls is not followed, so such a row is cleared by moving the gate into the callback. No overlap with
`lint-status-parity` (config/status slot ratio) or `lint-silent-protection` (an unsurfaced protection trip): neither
reads the license feature or the operational gate. [ev: retro secure-authoring-isoperational-gate Δ1]
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/licensing.txt:73-85` and
`niagara-help/versions/4.15.6.20/bajadoc-clean/javax/baja/license/BILicensed.txt:15`: a licensed object returns its
`Feature` from `getLicenseFeature()`, and a feature is checked with `check()` / `checkFeature()`. Not documented by
Tridium (`lint-license-isoperational-gate`): that callbacks test `isOperational()`; that gate is a local rule.

### 5.2 · How a feature name reaches a licence, and what validates it `[ev: retro doc-coverage-audit Δ18]`

Sources: [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/licensing.txt` (under niagara-research), the
contract; corpus B1144, the 4.14.0.162 code behind it. They agree; where the code adds detail the bullet says so.

- **A feature is a pair: vendor id + feature name** (`Acme:coolFeature`). It is one `<feature name="…"/>` element of a
  licence file; extra XML attributes on it are the feature's properties, which code reads with `Feature.get(key)`,
  `geti`, `getb` (a point or device count, an option switch). A feature may carry its own `expiration`.
- **A licence file** is an XML file ending in `.license` in the `licenses` directory of the Niagara home, valid for
  **one host**: its root element names the `vendor`, the `hostId`, a `generated` date and an `expiration`
  (`never` or a date), and ends with the vendor's digital `<signature>`.
- **A JACE-9000 host id follows the microSD card:** without a card it comes from the CPU (`ATLAS-…`), with one from the
  card (`ATLAS-SD-…`), and the licence is bound to the id. Read the host id again after a card is inserted, removed or
  replaced, and before a restore. `[CERT-doc]`
  `niagara-help/versions/4.15.6.20/guides-clean/J9BackupRestore/AboutHostID-4869323B.txt:7-13`.
- **A certificate** is a file ending in `.certificate` in the `certificates` directory: it binds a vendor id to that
  vendor's public key, and is granted and signed by Tridium. So the vendor id in `getFeature("yourVendor", …)` is
  the id of a vendor certificate, not a free string: without that certificate on the host no licence of that vendor
  loads.
- **The validation chain, at station boot**, per licence file: the vendor's certificate is present and valid (the
  certificate is itself verified against a key built into the framework, and has its own expiration); the `hostId`
  equals the host's id exactly; the clock is not before `generated`; the file is not past `expiration`; the
  `<signature>` verifies against the certificate's public key. A file that fails any step contributes **no**
  features. `[ev: corpus B1144 §1144.2, §1144.4]`
- **A rejected licence file does not stop the boot and throws nothing at load:** the reason is one SEVERE log line,
  and the failure surfaces later, as `FeatureNotLicensedException` when your code asks for the feature (code detail;
  the guide only says the file is invalidated). `[ev: corpus B1144 §1144.5]`
- **What your code calls.** `Sys.getLicenseManager().getFeature(vendor, name)` throws `FeatureNotLicensedException`
  when the feature is absent; `feature.check()` throws `FeatureLicenseExpiredException` (a subclass) when it has
  expired; `checkFeature(vendor, name)` does both. `check()` compares a cached expiration with the clock: it is cheap
  enough for a callback, and it does not re-read the file. A node-locked licence is loaded once at boot, so a new
  file needs a licence reload or a station restart to count. `[ev: corpus B1144 §1144.2-1144.3]`
- **Catch the base type.** Besides the two declared exceptions, a damaged licence database makes every lookup throw
  the unchecked `LicenseDatabaseException`; a guard that catches only `FeatureNotLicensedException` lets it escape
  into the caller. Catch `LicenseException` (or `Exception`, as `BAbstractService` does) around a manual check.
  `[ev: corpus B1144 §1144.5, §1144.6]`
- **Checking a host:** `nre -licenses` prints the licence summary, `nre -hostid` the host id
  (`types/diagnostics.md` § 4.3); the station spy pages show the licence database too.
- **Naming:** by the framework's own convention the vendor and feature name returned by `getLicenseFeature()` match
  the module that declares it `[ev: corpus B1143 §1143.1]`. Put limits in feature properties named `<what>.limit`
  so the base class meters them (`types/service.md` § 5).

**Not covered — how a third-party vendor gets a certificate and issues licence files.** The guide states only that
certificates are granted by Tridium and that the vendor signs its licence files with its private key; neither it nor
our corpus documents the commercial process, the tooling that produces a signed `.license`, or whether the Niagara
licence server can carry a third party's features. Until that is answered by the vendor's channel, a module of
ours cannot ship a feature gate that a customer could actually be licensed for `[INFER]`: gate on configuration, or
deliver unlicensed. Open (no niagara-research gap ID yet).

### 5.3 · Exercising the unlicensed path in a test

The unlicensed branch is the one that runs on every host without your feature, the build machine included, so it
is the easy one to test and the one most often left untested.

1. **Station test, no licence needed.** In a `BTestNgStation` test (`types/moduleTest.md` § TEST-G1) add the licensed
   service to the test station. The host holds no feature of yours, so the framework's start-time check fails by
   itself. Assert every observable effect: `isFatalFault()` true, `isOperational()` false, `getFaultCause()` starts
   with `Unlicensed:`, the `status` slot is in fault, and the licensed work did **not** happen (no output written, no
   timer armed, a servlet write refused). The last assertion is the one that fails on a service that lacks the § 5.1
   gate. `[ev: corpus B1143 §1143.2-1143.3]`
2. **A seam for the licensed path.** `Feature` is an interface, so a test can supply one. Keep the lookup in an
   overridable method (do not declare `getLicenseFeature()` `final` in a class you need to test), and in the test
   subclass return a stub:

   ```java-pseudo
   // test-only subclass, registered as a type of the test module
   @Override
   public Feature getLicenseFeature() { return licensed ? new StubFeature() : expiredFeature(); }
   // StubFeature implements javax.baja.license.Feature: check() returns; an expired one throws
   // FeatureLicenseExpiredException from check()
   ```

   With the stub that passes, assert the fault is absent and the work runs; with the one that throws, the same
   assertions as step 1. Returning `null` means "no licence required" and skips the check: it tests the unlicensed-
   by-design path, not the licensed one. `[ev: corpus B1143 §1143.1]`
3. **A fatal fault survives `configOk()`** and a toggle of `enabled`; only a restart of the service clears it. Pin
   that the service does not resume after a disable and enable while unlicensed. `[ev: corpus B1143 §1143.3]`
4. **Expiry while running** is not seen by the framework, which checks once at start: if the product must stop at
   expiry, your ongoing gate calls `feature.check()` itself, and the test drives it with the stub.
   `[ev: corpus B1143 §1143.2]` `[ev: corpus B1144 §1144.2]`

A real licence file for a test host is outside this card (see "Not covered" in § 5.2).

---

## 6 · Anti-patterns (do NOT copy)

These patterns were found in real third-party modules during the Reflow security audit.
Do not reproduce them.

| Anti-pattern | Risk | Evidence |
|---|---|---|
| HTTP (plain) license phone-home including `hostId` (IP) in the payload | Exposes station identity; MITM-able | [INFER] — no source found |
| Destructive action reachable via HTTP GET | CSRF-exploitable via `<img>` tag; no browser CORS protection on GETs | corpus B65 AP-10 (Reflow backups via GET) |
| `BOrd.make(clientInput)` used as an open gateway without an allowlist prefix | Full resource traversal from the browser | [INFER] |
| `FilePath("^")` root enumeration without a permission check | Lets authenticated users list all station files | corpus B57 (AP-33, filesystem listing without RBAC) |
| `BqlQuery.make("...select...where name='" + userInput + "'")` | BQL injection | corpus B65 AP-21 |

**Shipped lint checks** (advisory WARN rows in `report-module.sh`; not in `verify-module.sh`):
- `toolbelt/lint-null-context-write.sh` — flags `set(slot, val, null)` / `invoke(action, val, null)` with a null
  `Context` (a framework-internal seed write is no row), and `add(` / `remove(` / a generated setter with no Context in
  a `do<Action>` with no Context parameter, a request handler or a thread body (§ 1.1).
- `toolbelt/lint-bql-string-concat.sh` — flags `BqlQuery.make(...)` or a `bql:` ORD built with a `+` operand.
- `toolbelt/lint-arbitrary-ord.sh` — flags `BOrd.make(x)` where `x` is a variable (FP-prone, so WARN only); waive a
  reviewed call with a reason marker.

---

## 7 · Servlet response headers — the station already sets them

**Every module servlet inherits the station's headers.** Jetty gives each `BWebServlet` its own context and
`configureNiagaraWebApp()` adds `TridiumSecurityFilter` on `/*` of it (vineflower `BJettyWebServer.java:1178-1180,1462-1468`);
the filter applies the WebService's Http Header Providers before the servlet runs (vineflower `TridiumSecurityFilter.java:22-27`).
Out of the box that is `X-Content-Type-Options: nosniff` (vineflower `BXContentTypeOptionsHeaderProvider.java:38`), the CSP
provider (`default-src 'self' workbench`, `script-src 'self' workbench 'unsafe-inline' 'unsafe-eval'`,
vineflower `BCspHeaderProvider.java:66,130`) and `X-Frame-Options` (the guide documents `Sameorigin` as the default, Hx needs
it, `User/web-HttpHeaderProviders.txt:20` "X Frame Options"; the provider class default is `deny`, vineflower `BXFrameOptionsHeaderProvider.java:34`,
so read the station's value at commissioning). `[ev: corpus B1349 C1]` `[ev: corpus B1328 row 9]` `[ev: retro r8-t9i-headers Δ1]`
`[ev: retro devguide415-r3-web-session-headers Δ3]` `[ev: retro devguide415-r2-web-ui-hmi Δ5]`

- **Set a header in servlet code only to deviate on purpose.** A `resp.setHeader()` for a name the filter already set
  REPLACES the station value for that response, so a hand-written CSP silently drops the operator's policy.
  `[ev: retro module-hardening-reqexec-closed-deltas Δ1]`
- **A hand-rolled header helper is not a gap by itself.** An earlier audit flagged ModuleB's and Apillm's
  `setApiHeaders()` for missing `nosniff`/`X-Frame-Options`; with the filter in place those headers arrive anyway.
  Check the live response, not the source. `[ev: retro our-dashboard-audit-deltas Δ1]`
  `[ev: retro apillm-headless-servlet-rt-4.14-deltas Δ13]`
- **Embedding a station page elsewhere:** never set `X-Frame-Options` to `Any`; the operator adds a CSP
  `frame-ancestors` directive on the station's CSP provider (`User/web-HttpHeaderProviders.txt:20` "X Frame Options"). This is a
  commissioning setting, not module code. `[ev: corpus B1349 §1349.1]` `[ev: retro devguide415-r3-web-session-headers Δ5]`
- **Hx views need the defaults:** `Sameorigin` and the default CSP sources; tightening them breaks Hx views.

**Lint** (`toolbelt/lint-servlet.sh`, check `api-response-headers`, INFO): a `doGet`/`doPost`/`service` handler that
calls `getWriter()`/`getOutputStream()` in a class with no `X-Content-Type-Options` / `setApiHeaders()` /
`applyHeaders()` reference gets an INFO row ("station header providers apply"); `--strict` does not escalate it, and
`report-module.sh` counts an INFO-only servlet as scanned (PASS). `[ev: retro r8-t9i-headers Δ2]`

**Commissioning header probe** (`toolbelt/commissioning-verify.sh` `servlet-response-headers` MANUAL step): after
deploying a `BWebServlet` module, confirm the live endpoint carries the station's headers:

```bash
curl -sI -H 'X-Requested-With: XMLHttpRequest' -u admin:pass \
     'http://<station>/<module>/api/equipment' \
  | grep -iE 'x-content-type-options|x-frame-options|content-security-policy'
```

A missing header means the station's provider is disabled or the servlet overrides it: fix the provider (operator)
or remove the override (module), not both. `[ev: retro our-dashboard-audit-deltas Δ5]`

---

## 8 · CORS recipe

To allow cross-origin access from a browser SPA served from a different origin than the station, there
are two paths — a static global route and a dynamic per-request route.

### Static ACAO via `BGenericHttpHeaderProvider` (recommended for fixed-origin deployments)

Add a `BGenericHttpHeaderProvider` under `WebService/httpHeaderProviders`:

| Slot | Value |
|---|---|
| `headerName` | `Access-Control-Allow-Origin` |
| `headerValue` | the allowed origin (e.g. `https://myapp.example.com`); `*` for open |
| `appendHeader` | `false` |

The provider is managed entirely in the station BOG; no code change is required.
`TridiumSecurityFilter` emits the header on every response via `applyHeaders()`. `[ev: corpus B1134]`

**Gotcha — `BProfileFilterFactory` is closed to third parties:** the platform mechanism for registering
a custom servlet `Filter` enforces a hard-coded 2-entry allowlist (`BProfileFilterFactory.java:17-18`).
A custom CORS `Filter` submitted via `BProfileFilterFactory` silently fails to register. The supported
CORS paths are: (a) the station BOG `BGenericHttpHeaderProvider` (static ACAO); (b) the servlet body.
`[ev: corpus B1134]`

### Dynamic per-request Origin reflection (for multi-origin or preflight handling)

When a static `Access-Control-Allow-Origin` is insufficient — multiple allowed origins, preflight
`OPTIONS` handling — implement the CORS logic in the servlet body:

```java-pseudo
String origin = req.getHeader("Origin");
if (isAllowedOrigin(origin)) {            // your explicit allowlist check
    resp.setHeader("Access-Control-Allow-Origin", origin);
    resp.setHeader("Access-Control-Allow-Credentials", "true");
}
if ("OPTIONS".equalsIgnoreCase(req.getMethod())) {
    resp.setHeader("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS");
    resp.setHeader("Access-Control-Allow-Headers", "Content-Type, x-niagara-csrfToken");
    resp.setStatus(HttpServletResponse.SC_NO_CONTENT);
    return;
}
// … normal handler follows …
```

**Rule:** never reflect the `Origin` header without an explicit allowlist check. A servlet-level
`resp.setHeader(...)` OVERRIDES the station-level filter value for the same header name.

`[ev: retro module-hardening-reqexec-closed-deltas Δ2]`

---

---

## 9 · Credential digest strength — prefer SHA-256+ over MD5 [ev: retro wb-vendor-ux-wave3-vendor-drivers-deltas Δ13]

When a Niagara module stores a credential digest (e.g. a password hash, a PIN hash, or a device challenge-response seed) inside its own component slots or configuration files, use **SHA-256 or stronger**. MD5 is broken for collision resistance and must not be used for credential storage.

**Observed pattern to avoid (honAdvWirelessCfg, corpus B1104):** the WB Platform-tab credential storage computes an MD5 digest of the provisioning password and stores the hex digest in the BLE config it pushes to the controller:
```java-pseudo
// WRONG — MD5 is not suitable for credential storage
MessageDigest md = MessageDigest.getInstance("MD5");
byte[] digest = md.digest(credential.getBytes(StandardCharsets.UTF_8));
// ... store hex(digest) in a slot
```

**Correct pattern — SHA-256 with a random salt:**
```java-pseudo
// CORRECT — SHA-256 with a random 16-byte salt
SecureRandom rng = new SecureRandom();
byte[] salt = new byte[16];
rng.nextBytes(salt);
MessageDigest sha = MessageDigest.getInstance("SHA-256");
sha.update(salt);
byte[] digest = sha.digest(credential.getBytes(StandardCharsets.UTF_8));
// store Base64(salt) + ":" + Base64(digest) in the slot
```

If the protocol requires a specific digest algorithm (e.g. a device that mandates MD5 for its own challenge), isolate that to the comm layer and do NOT reuse MD5 for any in-station storage. Document the protocol constraint as a known limitation.

**Lint check implemented** (`toolbelt/lint-no-md5-credential-digest.sh`):
- `no-md5-credential-digest` — flags `MessageDigest.getInstance("MD5")` in a module that also contains `BPassword`, `BCredentials`, or slot names matching `*password*` / `*credential*` / `*pin*`.

**See also:** `types/security.md §3.2` (`BPassword` safe handling), `types/issues-and-gotchas.md §H1` (precision-consistency lint). [ev: corpus B1104]

### 9.1 FIPS-mode constraints `[ev: retro devguide415-r2-security-tags-analytics Δ1]`

A station licensed for FIPS 140-2 mode puts the FIPS providers first and removes most non-FIPS algorithms, so a
module must run unchanged in both modes (4.15.6.20 `Fips/` guide; corpus B1326 rows 1-3):
- **Never name a provider.** Call `Cipher.getInstance("AES/GCM/NoPadding")`, not `getInstance(alg, "BCFIPS")`:
  a named provider works in one mode only (`Fips/DevelopersNotes-51FBF6BE.txt:14-20` "Although, to request a cipher from a specific"). The same holds for
  `MessageDigest`, `Signature`, `Mac` and `KeyStore`. [INFER: the guide shows `Cipher` only]
- **Legacy algorithms are decrypt-only.** Blowfish, MD5 and MD5withRSA remain only to read old data (decrypt
  Blowfish, never encrypt); FIPS mode removes most other non-FIPS algorithms from the JCA provider list, so a `getInstance` for one fails `[INFER]` (`Fips/Non-FIPS-compliantAlgorithms-520109A5.txt:7-23` "Although FIPS mode removes most non-FIPS compliant algorithms").
  New data uses AES and SHA-256 or stronger (§ 9).
- **Secrets are 14 characters or more:** user passwords, certificate passwords and the system passphrase
  (`Fips/FIPS1402-51D87C8C.txt:13` "Passwords must be at least 14 characters in"). Size the module's machine users (oBIX, station links) for that and plan their
  change before the FIPS licence is installed (`Fips/UpdatingUserPasswordsFIPS_N4-1E65C4B9.txt:7` "In Niagara 4 FIPS stations, all user passwords").
- No kit lint checks this yet: owed G80 `jca-named-provider` (`ledger.d/2026-10-23-r8-u8-sec-tags-analytics.md`).
  `[deferred: retro devguide415-r2-security-tags-analytics Δ1]`

---

---

## 10 · Outbound vs inbound security axes — do not conflate (PD-23) `[ev: retro wb-vendor-ux-rt-wb-pattern-deltas Δ23]`

Two orthogonal security axes govern a module that makes HTTP calls AND accepts inbound auth — they are separate configuration surfaces and must NEVER be conflated:

| Axis | Mechanism | What it controls | Module author action |
|------|-----------|-----------------|----------------------|
| **Outbound HTTP** | `httpClient-rt BHttpClientService.enableNonDriverClients` | Whether NON-DRIVER modules may use `BHttpClient` for outbound HTTP requests | Set `enableNonDriverClients=true` in the station's `httpClient-rt` service if a non-driver module needs outbound HTTP; raw `HttpURLConnection` / OkHttp bypass this gate entirely (see `types/issues-and-gotchas.md §H2`) |
| **Inbound auth** | `BAuthenticationScheme` SPI | How the station verifies incoming credentials (user/password, certificate, SAML, API key) | Implement `BAuthenticationScheme` to add a custom inbound auth mechanism; see `types/security.md §5` (licensing) for the service-anchor |

**Key rule:** the `enableNonDriverClients` gate is OUTBOUND-only. It has zero effect on who can connect TO the station. A module that sets `enableNonDriverClients=true` is opting into outbound HTTP, not opening inbound auth. Documenting both axes is mandatory in any module that touches either, so integrators do not mistake an outbound-gate change for an inbound auth weakening. `[ev: corpus B1075]`

**See also:** `types/cloud-connector.md §2` (transport dual model + HTTP transport), `types/issues-and-gotchas.md §H2` (`enableNonDriverClients` gotcha).

### 10.1 TLS uses the platform stores `[ev: retro devguide415-r2-security-tags-analytics Δ4]`

Certificates and trust live in the platform: the User Key Store, the System and User Trust Stores, the Allowed
Hosts exemptions and the `CertManagerService` (4.15.6.20 `StationSecurity/SSLAllowedHostsTab.txt:7-19` "The Allowed Hosts tab contains security exemptions for"; corpus
B1326 row 9). A module never ships or loads its own keystore or truststore file and never installs a trust-all
`TrustManager`; the commissioning step is importing the peer's CA into the station's trust store. A
station-to-station connection with a bad certificate fails silently, with no approval prompt; the cause is the
connection's last failure cause (`SSLAllowedHostsTab.txt:17`), so the module reports that field, not a generic
"offline". A station's own client socket factory approves no host unless an allowed-hosts row says so; the
always-approving approver is installed only in bootstrap mode (`BNiagaraStation.java:549-570`,
`TransientExemptionApprover.java:6-13`), so a module that brings its own trust manager brings that bootstrap state back
for good. `toolbelt/lint-trust-all-tls.sh <src-root>` FAILs a class that implements `X509TrustManager` or
`ExemptionApprover`, a hostname verifier that returns true, a `setExemptionApprover(` call and a `KeyStore` loaded from
a file or a resource (a `// lint-ok: <reason>` line above turns a reviewed row into a WARN; a `-wb` part and test source
are not read). It does not see a trust manager built by reflection or inside a bundled jar. `[ev: corpus B1479 §1479.2]`

[CERT-doc] `niagara-help/versions/4.15.6.20/guides-clean/OpcUa/concept-6445.txt:17-23` distinguishes System and User Trust
Stores from approved self-signed certificates in Allowed Hosts for OPC UA. A blanket approval skips that decision.
The Java patterns and waiver above are kit checks, not an OPC UA API requirement.
`[ev: issue #1237]` `[ev: code BNiagaraStation.java:549-570; TransientExemptionApprover.java:6-13]`

**A certificate that expires raises no alarm unless someone adds it.** The station creates one expiry point per
certificate (`BCertificateInfo.java:63`) and puts no alarm extension on it; the `nss` palette's
`CertificateAlarms/ExpiryAlarmExt` alarms under 30 days and faults under 0, and dragging it onto the certificate's
`Expiry` slot is a manual step (`StationSecurity/SettingUpAlarmingForCertificateExpi-E093E100.txt:21-23`). On the lab
station (one station, 4.14.0.162) the `default` certificate had expired 73 days with no alarm.
`toolbelt/lint-cert-expiry-alarm.sh <station-dir>` reads a station's `config.bog` (a zip is read through its `file.xml`)
and WARNs each `nss:CertificateInfo` whose expiry point has no `alarm:AlarmSourceExt` child, and a Services container
with no `nss:SecurityService`; the types are resolved through the bog's module declarations. It is a station-file lint,
run by hand, not by `report-module`; it does not read certificate dates, which a bog does not hold.
`[ev: corpus B1479 §1479.5]` `[ev: issue #1244]`
`[ev: code BCertificateInfo.java:63; guide StationSecurity/SettingUpAlarmingForCertificateExpi-E093E100.txt:21-23]`
[CERT-doc]
`niagara-help/versions/4.15.6.20/guides-clean/StationSecurity/SettingUpAlarmingForCertificateExpi-E093E100.txt:7,21`:
the alarm is added by dragging `ExpiryAlarmExt` onto the `Expiry` slot of each certificate; nothing adds it by itself
(`lint-cert-expiry-alarm`).

**See also:** `types/actions.md` §3 (action flags; OPERATOR vs admin invoke), `types/actions.md` §6
(`@NiagaraRpc` CSRF surface), `types/observability.md` (audit vs log decision table).

---

## 11 · The Java security manager: when `doPrivileged` is the fix `[ev: corpus B1235 §1235.6]`

Niagara 4 runs the Java security manager: no code holds a permission until a policy grants it, and a denied check
throws `AccessControlException: access denied (<permission>)`. `[CERT-doc]`
`devguide-clean/security/securityManager.txt:8,28-34`.

- **The check walks the call stack, so your module can hold the permission and the call still fails.** A frame of
  another module, lower on the stack, that lacks it is enough. The course's own comment gives the case: "Our module
  is requesting the necessary REFLECTION permission, but other modules on the call stack are not, so we need this
  doPrivileged block". `[CERT-doc]` course `Lab7 Testing, Lexicons, and Logging/BWorkOrderService.java:219-221`.
  The stack-walk reason is the JDK `AccessController` contract `[INFER]`.
- **Order of fixes.** First request the permission in `module-permissions.xml` (`types/structure.md`); that covers
  your own frames. Wrap a call in `doPrivileged` only when the failing code base is not yours. Raise logger
  `security.niagaraPolicy` to FINE: it names the permission, the code base that failed and the stack trace
  (`securityManager.txt:44-48`, `[CERT-doc]`; the symptom row is `types/diagnostics.md`).
- **The form.** `PrivilegedAction<T>` for a call that throws nothing checked, `PrivilegedExceptionAction<T>` for one
  that does, then catch `PrivilegedActionException` and rethrow `getCause()`
  (`BWorkOrderService.java:221-239`, `[CERT-doc]`):

  ```java-pseudo
  // 'order' was built above from slots; the block does one call and takes nothing a caller controls
  String json = AccessController.doPrivileged(
      (PrivilegedExceptionAction<String>) () -> mapper.writeValueAsString(order));
  ```
- **Keep the block as small as the one call.** Inputs are built before it; no loop, no own logic and no call that
  runs code you do not control (a callback, a listener) inside it. `[INFER]` The checks below it are skipped for
  every caller, so a privileged operation whose path, host, class name or command comes from a request hands that
  user your module's permission: `new FileOutputStream(path)` with a request-supplied `path` is write access to
  whatever your module may write. The course says "make sure your doPrivileged block can't be abused by external
  code". `[ev: corpus B1235 §1235.6]` Take a fixed directory such as `Sys.getStationHome()`
  (`securityManager.txt:51-55`) and a name checked against an allowlist.
- **Shipped examples of the small form.** `FileServlet` wraps the reads of two system properties (`:57-62`)
  and a file's modified time (`:220`), `BoxWebSocketServlet` its `box.ws.*` properties (`:16-30`), and `BPassword`
  one `getSecretChars` (§ 3.2). `[CERT]` `web-rt` `com/tridium/web/servlets/FileServlet.java`; `box-rt`
  `com/tridium/box/BoxWebSocketServlet.java`.
- **It skips Java permission checks, not the user's Niagara permissions.** An action or servlet that reaches a
  privileged block still checks the caller's `BPermissions` with the caller's Context first (§ 2.4, § 4.4). `[INFER]`
  `toolbelt/lint-migration-readiness.sh` lists `doPrivileged` sites with the other Security Manager uses as a migration
  row (`types/java-migration.md` § 2); review each one as a single statement.
