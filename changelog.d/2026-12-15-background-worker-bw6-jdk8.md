### Fixed — background-worker compile test runs on a JDK 8 javac

- BW6 uses `--release 8` where javac supports it and `-source 8 -target 8` on a JDK 8 javac, which CI has.
