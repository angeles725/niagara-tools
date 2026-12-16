### Fixed

- Go launchers now check content when a source and its build stamp have the same modification time. An edit in the same filesystem tick can no longer leave a stamped binary stale. Touching unchanged sources still avoids a rebuild (#1501, #1541).
