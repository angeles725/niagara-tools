# NextProbe — a detached Niagara conversion check

`NextProbe:NextProbe` is a read-only rt component. It uses Niagara's `BUnit.convertTo` to convert two simulated Celsius samples. The generated properties are transient summaries in Fahrenheit. Neither is a link input. The component has no actions, control logic or equipment connections.

| Getter | Expected °F |
|---|---:|
| `getFahrenheitAtZeroC()` | 32 |
| `getFahrenheitAtHundredC()` | 212 |

## Build from a clean scaffold

This directory contains the module, not a second copy of the Gradle wrapper. Use the resolved build kit and a new, empty lab directory. Generate the Gradle root with `scaffold-module.sh NextProbe <lab> --vendor Angeles --target-version 4.15 --plugin-version 7.6.22 --type logic`. In `<lab>/NextProbe/NextProbe`, move the scaffold's entire sample module contents aside and substitute this `NextProbe-rt` directory and `MODULE-MAP.md`. Do not merge sample controls into it. Retain the generated root, wrapper, signing policy and settings.

Use Java 8, the Gradle wrapper and `build.sh --profiles rt` with a private Niagara mirror excluding `NextProbe-rt.jar`. Provide the approved signing profile through the protected build process, never through tracked files. Run Slot-o-Matic and verify the expected signer, one registered type, Java 8 classes, facets and source. A first installation has no previous schema; never use first-install mode to skip upgrade checks. Installation requires a separate authorized maintenance window and the normal `ng-deploy` mode C gates with Slot-o-Matic and backup enabled.

## Check the installed JAR

From the target distribution's Niagara console:

```text
nre NextProbe:com.angeles.NextProbe.NextProbeCheck
```

Require exit 0 and `NextProbe PASS: 0 C -> 32 F; 100 C -> 212 F`. An empty log is not a pass. The check instantiates a detached component, compares its type with `Sys.getType("NextProbe:NextProbe")` and rejects non-finite results or deviations greater than 0.000001 °F. Plain `java` without a booted Niagara runtime is not equivalent. This check does not insert anything into a station or prove an existing instance is mounted there.

To automate the assertion, compile `NextProbe-rt/srcTest/test/com/angeles/NextProbe/NextProbeTest.java` into a fresh private `<classes>` under `n4-platform/.lab/` with Java 8. Set `TMPDIR` to that directory; use `javac -J-XX:-UsePerfData -J-Djava.io.tmpdir=<classes> -proc:none -d <classes> ...`. First require a successful `nre` exit. Then pipe that run's combined console output into `java -XX:-UsePerfData -Djava.io.tmpdir=<classes> -cp <classes> test.com.angeles.NextProbe.NextProbeTest`. Exit 0 with no output means the expected success line appeared exactly once. A missing or duplicate result fails.
