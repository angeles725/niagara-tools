### Fixed — scaffold bats fail instead of skipping

- The two new scaffold bats (history range, session) fail, not skip, when javac, JUnit or node is missing; CI installs all three.
