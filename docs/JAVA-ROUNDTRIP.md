# Repeat the offline [Java control](JAVA-QUALITY-BASELINE.md#independent-functional-control)

From NEXT with a private [lab](../n4-platform/README.md) already prepared, supply
absolute paths to **trusted local tools**. Use the full CLI classpaths (including
dependencies); quoted wildcards are expanded by Java. Nothing is downloaded.

```sh
env -i PATH=/usr/bin:/bin JDK8_HOME=/opt/jdk8 TOOL_JAVA=/opt/jdk21/bin/java \
  CFR_JAR=/opt/cfr-0.152.jar VF_JAR=/opt/vineflower-1.11.1.jar \
  PROCYON_CP='/opt/procyon-0.6.0/*' JADX_CP='/opt/jadx-1.5.6/lib/*' \
  bash scripts/java-roundtrip.sh
```

No target arguments. Java 17+ runs the engines on **only** the synthetic Control.class.
Java 8 compiles with processing disabled, compares public `javap` text and runs Check
for 256 inputs × 4 modes. A match is not proof of general equivalence or readability.
Each JVM gets TERM after 60 seconds and KILL 5 seconds later if needed. Inspect
logs, sources, API and outputs in `n4-platform/.lab/tmp/roundtrip.*` (path on stderr).
Exit 0 means 4/4; 1 means incomplete coverage or mismatch (expect a Procyon compile
failure on the baseline). Mismatches do not stop the run. Exit 2 stops it for usage,
JVM preflight, setup (operation named on stderr) or original-control failure.
