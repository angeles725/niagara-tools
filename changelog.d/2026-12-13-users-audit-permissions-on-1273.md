### Added — mcp-n4 `n4_users_audit permissions_on`: the effective permissions of each user on a given ORD (#1273)

- `n4_users_audit(permissions_on="station:|slot:/...")` adds `permissions_on_target`, `permissions_on_user_object` (the
  letters `rwiRWI`) and `differs` to each user: "can this operator write that equipment?" without logging in.
- A reading of `BUser.getPermissionsFor`: the roles' permissions maps against the applied category mask (a component
  with no mask takes its parent's). Not a login; `not_applied` names the rules it leaves out.
- No mask up to the root, an unreadable mask or role map, or an unloadable target is `null` with a note, never a guess.
- Read-only, no credential read, the ORD checked before any read. Without the option the reply is unchanged.
- Fake station only; refs #1273, not closed: the `categoryMask` slot, its text and the two-user lab proof are not done.
