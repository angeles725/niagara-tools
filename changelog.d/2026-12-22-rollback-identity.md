### Fixed — `mcp-n4`: `n4_rollback` no longer removes or renames something the batch did not make (issue #1818)

- A rollback that removes or renames by name could act on a newer component, link, tag or relation with that name. It
  now refuses the whole rollback, names the path and the tool to use by hand, and changes nothing. It compares what the
  thing is (handle, or type and what a link joins), not its value: what the batch made is undone even if edited since.
  A batch journaled before this change runs by name and lists `identity_not_recorded`.
- A rollback of a removal does not restore slot flags that the re-add does not bring back. It no longer says
  `verified` then: it lists them in `flags_not_restored` and answers `partial`. Set them again by hand in Workbench.
