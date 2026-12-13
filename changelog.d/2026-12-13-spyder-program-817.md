### Added — mcp-n4 `n4_spyder_program`: objectName sets, compile and download of a Spyder program in one plan (#817)

- Sets each named BACnet object's `objectName`, compiles, then downloads (`full` or `quick`): one dry run, one token.
- Never renames a `BacnetNIFolder` slot; refuses an unloaded program, an unknown slot, a clash and an empty plan.
- The download is sent only after the compile job succeeded; the read-back returns both jobs and each name read back.
- Not done: copying another unit's program and deleting points (BOX `transfer`). Fixtures only; #817 stays open.
