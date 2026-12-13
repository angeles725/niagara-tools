### Added — lint-servlet-write-guards: self-permission on a looked-up user, in a helper class (#1256)

- `u.getPermissions((Context) u)` on a looked-up `BUser` is `self-permission` (FAIL), `Context` plain or qualified.
- A class that names no servlet type is read for that row when a servlet of its own directory names it.
- `types/servlet-write.md` says what the call returns and names the target forms (`target.getPermissions(op)`).
- Not done: a helper in another directory or module is not seen (the lint reads no import).
