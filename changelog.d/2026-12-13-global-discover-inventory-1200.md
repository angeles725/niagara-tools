### Added — mcp-n4 `n4_global_discover` mode inventory: every network, device and point with an address (#1200)

- One read-only table of the whole station, all drivers: networks, devices with status and address, points per device.
- The address is an object per driver (BACnet, Modbus, Niagara, LON, SNMP, NRIO, oBIX); unreadable: `null` and a note.
- Each network says whether discovery is available, excluded (LON, NRIO) or none; coverage never says "no new devices".
- No field traffic. Fake station only: #1200 stays open (README: address columns not verified live).
