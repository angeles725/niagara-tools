### Added — lint-servlet: identity-from-request, the caller from the WebOp (#1264)

- New WARN row `identity-from-request`: `getRemoteUser()` used as a value in a method that has a `WebOp` in scope.
- Text: use `op.getUser().getUsername()`; the container name is SlotPath-escaped (not yet confirmed on a station).
- A null test (`== null`, `!= null`), a dropped call and a method with no `WebOp` stay clean.
- `types/servlet-write.md` names the row. Not done: the escaping was not confirmed on a station.
