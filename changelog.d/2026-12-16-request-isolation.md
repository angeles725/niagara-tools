### Added — concurrent servlet test template (#1561)

- `templates/request-isolation/` checks each synthetic caller's complete reply on a shared Java handler.
  A deliberately swapped reading proves the test detects a response intended for another caller.
