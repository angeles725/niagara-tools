# Type: reference algorithms — run hours, tariff periods, sunrise and sunset

Three pure Java 8 classes with their JUnit tests in `templates/algorithms/ModuleA-rt` (`com.example.ModuleA.model`,
no Niagara import). Copy the class and its test into the module's `-rt` part, rename `ModuleA`, and run
`toolbelt/run-pure-test.sh --all <module-rt-dir>`. `[ev: issue #1774]`

**Markers:** `[CERT]` a code line read · `[CERT-doc]` a help line · `[INFER]` derived, not run on a station.
`O/` is `organized/` under niagara-research.

## 1 · Use the framework object when it answers the question

- **Total runtime of one point since a reset:** `DiscreteTotalizerExt` on the Boolean or enum point is enough. Write
  code when you need each day of a past window, or runtime rebuilt from a history.
- **Which period is it now, with operator editing:** an `EnumSchedule` (or calendar and weekly schedules) is enough.
  Write code when you need the time or energy per period of a past window.
- **Sunrise and sunset today, at the station's site:** `SunPosition` from the weather palette is enough. Write code for
  another date, a list of dates, or a site that has polar day or night.

The facts behind those three:

- `DiscreteTotalizerExt` accumulates runtime and change-of-state counts, with reset actions. `[CERT-doc]`
  `niagara-help/versions/4.15.6.20/guides-clean/User/control-DiscreteTotalizerExt.txt:7,22`.
  It adds `Clock.ticks()` differences while the point is active, so it
  holds one running total and no per-day split. `[CERT]`
  `[ev: code javax/baja/control/ext/BDiscreteTotalizerExt.java:362-366]` A history of that total, or a reset at
  midnight, gives days from now on only `[INFER]`.
- Schedule outputs are Boolean, enum, numeric or string weekly schedules. `[CERT-doc]`
  `niagara-help/versions/4.15.6.20/devguide-clean/schedule.txt:34-36`. Writing them from code: `types/schedules.md`.
- `SunPosition` computes from latitude, longitude and the station's clock, without the WeatherService. `[CERT-doc]`
  `niagara-help/versions/4.15.6.20/guides-clean/Weather/weather-SunPosition.txt:9,37`.
  Its `doRecalculate(BAbsTime)` takes another instant and overwrites the
  slots. `[CERT]` `[ev: code javax/baja/weather/BSunPosition.java:384-389]` It takes `asin` of a value that leaves
  -1..1 near the poles `[ev: code javax/baja/weather/BSunPosition.java:444]`; NaN and no polar result there `[INFER]`.

## 2 · The classes

- `RunHours.compute(transitions, onBeforeFirst, from, to, zone)`: milliseconds per local day and in total; 23 and 25
  hour days; a run open at either end counts to that end; out-of-order input is refused.
- `TariffTable.builder()…build()`, then `periodAt`, `millisByPeriod` or `energy`: seasons, day types, dates and periods
  are data; overlaps and gaps are refused at `build()`.
- `SunTimes.of(latitude, longitude, date, zone)`: NOAA equations; `kind()` is `NORMAL`, `POLAR_DAY` or `POLAR_NIGHT`,
  and `sunrise()` and `sunset()` throw on the last two.

- **Run hours:** the state before the first entry is an argument, not a guess. Pass the last record before the window as
  the first entry when you have it. An empty list keeps `onBeforeFirst` for the whole window. Pass `to` no later than
  now.
- **Tariff, midnight:** a period that ends at or before its start wraps inside its own calendar day: `22:00-06:00` in
  the Friday table is Friday 00:00-06:00 and 22:00-24:00. Saturday's early hours come from Saturday's table.
- **Tariff, clock change:** the wall clock decides. The repeated hour takes its period both times; the skipped hour
  never happens, and a boundary inside it acts at the change.
- **Tariff, energy:** readings are a cumulative counter in time order. An increase that crosses a boundary is prorated
  by time and also summed in `interpolated()`. A counter that goes down is not counted (`decreases()`), and window time
  with no usable readings is `unmeasuredMillis()`: show all three next to the totals.
- **Sun:** the date is the local date of the solar noon; a sunset can fall on the next date. Stated tolerance: 1 minute
  up to latitude 72, 10 minutes beyond (the NOAA calculator's own statement,
  <https://gml.noaa.gov/grad/solcalc/calcdetails.html>). The test's values from the US Naval Observatory, up to latitude
  78, agree within 30 seconds, the published rounding included. `[ev: code SunTimesTest.java]`

## 3 · From an adapter, without blocking the engine thread

1. **Cheap, any thread:** `periodAt` and one `SunTimes.of` are a few lookups or trigonometry `[INFER]`: call them from a
   timer action and write the result slots.
2. **Config:** build the `TariffTable` once, in `started()` and `changed()`; turn its `IllegalArgumentException` message
   into the component's fault cause.
3. **A window over history:** reading records blocks. Run the query and the class on a `BWorker` or a `BJob`
   (`types/background-worker.md`, `types/data-access.md`), then set the result slots.
4. **Records to input:** a Boolean trend record gives `getTimestamp().getMillis()` and `getValue()` for a `Transition`;
   a numeric one gives the same pair for a `Reading`. `[CERT]` `[ev: code javax/baja/history/BTrendRecord.java:42]`
   `[ev: code javax/baja/sys/BAbsTime.java:286]`
5. **Zone:** `ZoneId.of(BTimeZone.getLocal().getId())`, caught and reported when the id is unknown to `java.time`.
   `[CERT]` `[ev: code javax/baja/timezone/BTimeZone.java:127,527]` Niagara 4 takes its zones from the host Java
   `[CERT-doc]` `niagara-help/versions/4.15.6.20/guides-clean/Platform/DST.txt:25`, so the two should agree `[INFER]`.

## 4 · Limits

- A hole in a history (station down) holds the last state in `RunHours`. Add an off entry where you know it was off.
- A numeric trend record stores its value as a `float`, about 7 digits: a large energy counter loses resolution.
  `[CERT]` `[ev: code javax/baja/history/BNumericTrendRecord.java:83]` for the float; the loss is `[INFER]`.
- A Java time zone database on a JACE is historically accurate back to 2010 only. `[CERT-doc]`
  `niagara-help/versions/4.15.6.20/guides-clean/Platform/DST.txt:19`
- `TariffTable` prices nothing, has no demand (kW) charge and no tier by consumption; it ships no utility's tariff.
- `SunTimes` assumes sea level, a flat horizon and standard refraction: no terrain. Next to the first or last polar day
  one of the two events may not happen in the sky although both are returned `[INFER]`.
- NOAA calls the sun approximations very good for 1800 to 2100 and no longer maintains its calculator (same page as
  § 2).
- None of the three has run on a station.
