### Added — mcp-n4 `n4_global_discover_run`: discover network by network with a traffic statement and consent (#1201)

- Mode discover of `n4_global_discover`, as a write tool: dry run lists every network with its action and traffic.
- Only the networks named in `networks` run, one after the other; the token is bound to that list.
- BACnet is `n4_discover_devices`; Niagara runs the station discovery job; Modbus, SNMP, oBIX are pinged.
- LonWorks and NRIO are refused at the dry run; disabled or faulted networks are skipped with the reason.
- Fake station only: #1201 stays open (README: the Niagara job rows and BOX invoke are not read live).
