# Hot-Reload Rules — Niagara N4

Decision table for whether a deploy requires a full station restart
or only a browser hard-reload. Sourced from production observation (2026-05-17).

---

## Decision table

| Change type | Files changed | Hot-reload? | Action required |
|---|---|---|---|
| JS / CSS / HTML assets | `*-ux/src/rc/js/**`, `*-ux/src/rc/css/**`, `*-ux/src/rc/*.html` | Yes | Browser hard-reload only (with cache-buster bump) |
| Java BComponents (rt) | `*-rt/src/com/**/*.java` | No | **Station restart required** |
| Java servlets / handlers (ux) | `*-ux/src/com/**/*.java` | No | **Station restart required** |
| Both Java and assets | Any `.java` + any asset file | No | **Station restart required** |

**Rule of thumb**: the restart decision follows the FILE EXTENSION (`*.java` = restart),
not the subproject name or the build mode. Mode B (`ux-only`) can require a restart
when it includes servlet changes.

---

## Why `<module>-ux` is ambiguous

`<module>-ux` packages TWO distinct categories of source in a single jar:
- `<module>-ux/src/com/<org>/<module>/ux/*.java` — Java servlets and helpers
  (backend; classloader must restart to load new bytecode)
- `<module>-ux/src/rc/js/app/*.js` — ES5 frontend assets
  (hot-served; no classloader involved)

Saying "I only changed the ux subproject" does NOT tell you whether you need
a restart — you must check which FILES inside the subproject changed.

**Evidence (2026-05-17)**: A fix touching only `AlarmsPage.js` (one line) required
no restart. The same SDD's original apply included a new servlet handler
(`handleAlarmAckAll`) → restart required despite being in the ux subproject.

---

## Cache-buster rule (JS/CSS deploys)

One convention: every local `<script src>`, `<link href>` and image reference carries
`?v=<defaultModuleVersion>`, the version the module declares in `build.gradle.kts`
(`defaultModuleVersion("1.4.2")`), and the version is bumped on any `rc/` change.
`toolbelt/lint-ux-version.sh <module-root>` FAILs a `?v=` that differs from it and WARNs one that is
missing (`build-n4-module-kit/types/frontend-standard.md` § 11). A name that carries a content hash
(`dist/main-18a30d6b12.js`) needs no `?v=`.
```html
<!-- defaultModuleVersion("1.4.2") -->
<script src="js/main.js?v=1.4.2"></script>
<!-- after a JS change: bump the module version, then every reference -->
<script src="js/main.js?v=1.4.3"></script>
```
Without the bump, browsers serve the cached old file (the servlet's `Cache-Control` allows 30 days).
`ng-deploy.sh` verifies this when `BUILD_ID` is set in the env file: it checks that the `-ux` jar's
`rc/index.html` carries `?v=$BUILD_ID`, so set `BUILD_ID` to the same module version. A hand-bumped date
(`?v=20260518`) is not the convention: `lint-ux-version` FAILs it as soon as it differs from the module version.

---

← Back to [GOTCHAS index](../GOTCHAS.md)
