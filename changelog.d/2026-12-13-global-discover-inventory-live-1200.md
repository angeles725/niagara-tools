### Fixed — mcp-n4 `n4_global_discover` inventory read on a 4.15.6.20 station (#1200)

- The lab station gave six networks, five devices and 37 device points. The BACnet address columns (`1:<ip>:<port>`,
  `device:<n>`) and the Modbus TCP `deviceAddress`, `ipAddress` and `port` answer as the reader assumed.
- A select over a type for a column the type lacks answers NULL on every row, not an error; a driver with no address
  path has `address` null with a note. Not seen: the LON columns and a NiagaraNetwork station's own address columns.
