### Fixed — Compile the stubs jar with JDK 8's javac
- `stub-gen` creates the class output directory before it runs javac: JDK 8's javac does not create the `-d` directory, so the stubs jar was never written on a Java 8 host.
