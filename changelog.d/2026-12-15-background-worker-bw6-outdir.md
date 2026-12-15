### Fixed — BW6 creates the javac output directory

- A JDK 8 javac does not create the `-d` directory, so BW6 failed in CI with "directory not found"; the test now creates it.
