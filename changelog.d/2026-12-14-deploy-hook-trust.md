### Changed — what the kit's git hooks trust: the gate's own tree, the client-guard fail-open rule, post-merge (#1566 C11, G2, G3)

- BUILD-LOOP names three limits: pre-push builds and runs its gate from the tree it is pushed from, so a change to the
  gate is gated by itself; the client-identifier guard refuses without `client-guard` only where a denylist exists, and
  goes on with a named notice elsewhere (decided, not changed); post-merge runs the pulled tree's code.
- No behaviour changed: each limit is by design, and the server-side CI is the authority.
