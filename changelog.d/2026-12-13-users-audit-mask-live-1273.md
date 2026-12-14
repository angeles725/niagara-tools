### Fixed — mcp-n4 `n4_users_audit permissions_on` reads the category mask from the load node's `c` field (#1273)

- Read on a 4.15.6.20 station: `categoryMask` is not a slot. The load node of a component carries its own mask in the
  field `c` (`2` on the UserService and the SecurityService, `1` on the station root, none on a component without one);
  a BQL `categoryMask` column prints the same text. The reader looked for a slot, so on a real station every mask read
  as none and `permissions_on_target`, `permissions_on_user_object` and `differs` were always `null`.
- The component's mask, and a user object's own mask, are now read from that field. The text of a mask of several
  categories and the category numbers against the permissions map are still unconfirmed, and so is the two-user proof.
