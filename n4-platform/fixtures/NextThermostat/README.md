# NextThermostat — simulation only

Use `NextThermostat:NextThermostat` on an isolated Wire Sheet. This is not a plant controller. Do not connect it to a driver or actuator. The component emits a Boolean **request**, not a command, and has no timers, schedules or equipment protections.

Link two local `control:NumericWritable` outputs to `temperature` and `setpoint` (both °C). Link the thermostat's `out` to an isolated Boolean indicator. Edit the sources, not the linked slots. Use valid numeric values; invalid input status or a non-finite value produces false with fault status.

With a 22 °C setpoint, apply these samples in order:

| Temperature | Expected demand | Reason |
|---|---|---|
| 20 °C | Off | Below the lower threshold |
| 23 °C | On | Upper threshold reached |
| 22 °C | On | Hold previous demand |
| 21 °C | Off | Lower threshold reached |
| 22 °C | Off | Hold previous demand |

Then leave the temperature at 22 °C and move the setpoint to 20 °C (on) and 24 °C (off). The transient output starts off on a fresh instance and is recomputed at startup; only the linked inputs and configuration should be relied on across restarts. No hysteresis state is written to disk.

## Pure Java check

From `NextThermostat-rt` with Java 8 in the clean [NEXT lab](../../README.md), use a private directory for classes and both JVMs:

```sh
(
set -eu
umask 077
lab="$(pwd -P)/../../../.lab"
test -d "$lab" && test ! -L "$lab" || exit 2
classes=$(mktemp -d "$lab/thermostat-test-XXXXXX")
trap 'rm -rf -- "$classes"' EXIT
export TMPDIR="$classes"
javac -J-XX:-UsePerfData -J-Djava.io.tmpdir="$classes" -J-Duser.home="$classes" -proc:none -d "$classes" src/com/angeles/NextThermostat/model/CoolingDemand.java \
  srcTest/test/com/angeles/NextThermostat/CoolingDemandTest.java
java -XX:-UsePerfData -Djava.io.tmpdir="$classes" -Duser.home="$classes" -cp "$classes" test.com.angeles.NextThermostat.CoolingDemandTest
)
```

Exit 0 without output means the numeric and fault cases passed. This does not test Niagara callbacks or links. For a station trial use the protected Niagara 4.15 build group, regenerate slots, verify the signed rt artifact, rehearse installation and back up the station before adding components. Check each simulated input, the demand and the separate indicator after propagation; verify the saved layout and links independently.
