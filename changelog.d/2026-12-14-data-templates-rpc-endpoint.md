### Added — `scaffold-module.sh --type rpc-endpoint`: an RPC endpoint with a read-only and a write method (#1547)

- `templates/rpc-endpoint`: `BModuleAEndpoint` with `readPoints` (`permissions = "r"`) and `writePoint` (`"w"` plus a
  permission check on the target and the caller's Context), both on the box and web transports.
- Baja-free `model/RpcPayload` (at most 50 paths, bounded names and value), `RpcAccess` (no user, unreadable looks
  missing, write, operator slot) and `RpcReply`, with 20 pure tests; the Baja class only adapts.
- `rc/js/rpcClient.js` sends one `baja.rpc` per 50 paths and refuses a bad write before it leaves the page;
  `rpcShape.js` and the node tests run without a station.
- `scaffold-module-data.bats` pins the emitted tree, `lint-niagara-rpc` (strict), `lint-bajascript-calls`,
  `lint-subscribe-js` and `report-module --lint-only` clean, with a named mutation for each rule.
- The scaffold's overlay-missing message now names the template (`rpc-endpoint template not found: ...`); the
  service's text is unchanged.
