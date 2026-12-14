### Fixed — mcp-n4 `n4_global_discover_run` dry run and its actions read on a 4.15.6.20 station (#1201)

- The dry run over the NiagaraNetwork, the BACnet network and the Modbus TCP network lists all six networks of the lab
  station with their traffic and a token. The actions it would invoke exist on the network components:
  `submitStationDiscoveryJob()`, `submitDeviceManagerJob(baja:Value)` and `ping()`.
- Nothing was executed: discovery puts traffic on the field networks. The BOX invoke with an admin user, the
  `BLearnStation` and `NiagaraStation` slot names and the Modbus ping settle wait stay unconfirmed.
