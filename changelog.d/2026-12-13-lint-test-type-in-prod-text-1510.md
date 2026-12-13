### Changed — lint-agent-on-include-sync: test-type-in-prod says to revert (#1510)

- The `test-type-in-prod` row now ends: revert the line (`git checkout -- <part>/module-include.xml`) after every
  moduleTest compile; moving it to moduleTest-include.xml does not stick, compileModuleTestJava appends it again.
  This is the text verify-module's moduletest row already printed; "move the `<type>` line" was no fix.
- Goldens `tt-*.txt` of `rules/agentonincludesync` and `tests/lint-agent-on-include-sync.bats` AOIS3 pin the new
  text; exit codes and the other rows are unchanged.
