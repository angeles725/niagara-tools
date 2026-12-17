### Changed — Reduce CPU use for short-lived stub checks
- `stub-compile` probes whether `javac` accepts first-tier compilation, serial GC and a two-processor JVM view. Unsupported launchers keep the original flags. The Java 8 target, sources, groups and diagnostic baseline are unchanged (#1567).
