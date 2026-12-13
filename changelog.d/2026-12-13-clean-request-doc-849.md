### Changed — mcp-n4 docs: a stray `npsdkUpdates/CLEAN_REQUEST` makes the next JACE-9000 reboot a factory reset (#849)

- Documents the consequence (station data lost; licences, certificates and network config kept) and the cause.
- States that no tool detects it: the file is in the platform layer, so a probe would stay silent on an affected unit.
- No code: the check needs the platform daemon or one live read on a JACE-9000 (#849 stays open).
