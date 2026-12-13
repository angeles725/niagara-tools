### Added — mcp-n4 new `n4_restart_readiness`: what each writable proxy sends to the field after a restart (#1227)

- `n4_restart_readiness(scope, limit)` is read-only (no plan, no token, nothing journaled). Per writable proxy point it
  reads the three write flags of its tuning policy (the select `n4_station_health` tuning reads), the saved
  `health.down` of its device, its Fallback, saved `in1` and `in8` and the driver, and gives a `verdict`.
- Verdicts: `start-write`, `up-write-after-ping`, `no-write-until-change`, `nothing-null` and `nrio-zero-image`; each
  text says "from configuration and code reading, not measured". A NiagaraNetwork point is `no-write-until-change`; LON,
  OPC and nCloud are "driver not covered". A table that fails is `not_checked`, never a verdict.
- Totals per network and per verdict, and the safe-state lists: writable proxies with a null Fallback, NRIO modules with
  Enable Comm Loss Defaults false, NRIO policies with Write On Start false. One BQL per table; the NRIO modules only
  when an NRIO driver exists.
- Fake station only; refs #1227, not closed: the lab proof on 4.14.0.162 (the queries on its Modbus, BACnet and NRIO
  networks, the slot names and the printed null) is not done. The README carries the live-check note.
