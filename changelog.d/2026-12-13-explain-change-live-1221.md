### Fixed — mcp-n4 `n4_explain_change` read on a 4.15.6.20 station (#1221)

- A writable made under a folder, changed and overridden, then explained: the audit target form is `/Folder/Pt`, the
  `Invoked` row of an override reads `7,0 : 2 minutes` and the duration is parsed from it, and a changed slot gives its
  old and new value. A Modbus and a BACnet proxy point have a `proxyExt` slot and get the verdict `driver`.
- The README no longer says these were unconfirmed. 4.14.0.162 was not read; the BACnet export descriptor is still not
  looked up.
