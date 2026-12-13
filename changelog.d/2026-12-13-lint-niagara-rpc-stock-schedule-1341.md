### Changed — lint-niagara-rpc: the stock schedule RPC kept as a fixture; section 2.7 corrected (#1341)

- `types/security.md` § 2.7 no longer says every stock `unrestricted` RPC is a read-only helper: the stock schedule RPC
  declares all nine methods `unrestricted`, one of them the mutating `save`, which checks operator write in a private
  helper (`BScheduleRpc.java:54-196`, `:242-251`). The lint reports it and the waiver is the route, with the reason
  "operator write is checked in getSourceComp before any write".
- Fixtures `BStockSchedule`, `BStockScheduleWaived` and `BStockScheduleWrites` (a reduced copy of that shape, in our
  own words) in `tests/fixtures/lint-niagara-rpc`; goldens `nrpc-stock*.txt`; `tests/lint-niagara-rpc.bats` NRPC-stock.
- Decision: no new guard. A copy whose `save` also writes in its body after the helper gets `unguarded-write`, a false
  positive the same waiver covers; the lint's limits (one method body, a check in a helper is not seen) are unchanged.
