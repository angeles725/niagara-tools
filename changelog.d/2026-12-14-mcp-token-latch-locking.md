### Fixed — mcp-n4: token store and authentication latch are guarded by a lock (#1565 D6, D7)

- `token.Tokens` has a mutex: `Issue`, `Pending` and `Consume` take it, and `Consume` checks that a nonce is pending
  and deletes it under one lock, so two callers spending one token cannot both succeed.
- The authentication latch is read under one lock in `authBlock` and `AddAuthReport`, and `UseCredentials` writes the
  credentials in use under it, so a latch cleared between the check and the read is not dereferenced.
- Dispatch is serial today, so this is latent: tests run two goroutines against one token and several against the
  latch under `go test -race`.
