### Fixed — Lints and verify-module read sources behind a symbolic link instead of skipping them

- The shared walk follows a link to a file or folder inside the walked root and judges it by the link's own path, so a linked `src/A.java` is linted as `src/A.java`; a file reachable by two paths is listed under both (#1817).
- A link that leaves the walked root is not read: the run is incomplete and names it. A selected name that leads nowhere is reported too.
- Links under `node_modules` are not followed, and a link cycle ends.
