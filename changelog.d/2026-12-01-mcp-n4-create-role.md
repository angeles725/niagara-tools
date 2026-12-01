### Added — mcp-n4: n4_create_role creates a station role with a permissions map (issue #1351)

- New write tool `n4_create_role`: adds a `baja:Role` under `Services/RoleService` with `permissions` (a permissions map
  such as `1=r;4=rw;5=r`, checked and normalized before the token) and `enabled`, through the usual dry run,
  confirmation token, journal, read-back and rollback. It needs a `--write-scope` entry that is exactly
  `station:|slot:/Services/RoleService`; a broader scope is refused. The plan refuses a name that exists, the name
  `admin`, a malformed map, and `super` from a session user that holds no super role. The rollback removes the role and
  refuses while a user lists it, when it is the only role that grants super, or when the user service cannot be read.
