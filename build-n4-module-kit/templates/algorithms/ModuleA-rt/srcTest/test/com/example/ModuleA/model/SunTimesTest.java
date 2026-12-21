package com.example.ModuleA.model;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertNotNull;
import static org.junit.Assert.assertTrue;
import static org.junit.Assert.fail;

import java.time.Instant;
import java.time.LocalDate;
import java.time.LocalDateTime;
import java.time.ZoneOffset;
import org.junit.Test;

/**
 * Published values: U.S. Naval Observatory, Astronomical Applications Department, "Sun and Moon Data for One Day",
 * https://aa.usno.navy.mil/api/rstt/oneday?date=DATE&coords=LAT,LON&tz=HOURS , read 2026-12-21. Every row quotes its
 * own DATE, coords and tz. USNO rounds to the minute, so a row allows the class tolerance plus 30 seconds.
 */
public class SunTimesTest {
    private static final long ROUNDING = 30000L;

    private static SunTimes sun(String date, double lat, double lon, int tz) {
        return SunTimes.of(lat, lon, LocalDate.parse(date), ZoneOffset.ofHours(tz));
    }

    private static void near(String label, Instant actual, String published, int tz, long tolerance) {
        Instant expected = LocalDateTime.parse(published).toInstant(ZoneOffset.ofHours(tz));
        long diff = actual.toEpochMilli() - expected.toEpochMilli();
        System.out.println(label + " published " + published + " diff " + diff / 1000 + " s");
        assertTrue(label + " off by " + diff / 1000 + " s", Math.abs(diff) <= tolerance + ROUNDING);
    }

    private static void row(String date, double lat, double lon, int tz, String rise, String set) {
        SunTimes s = sun(date, lat, lon, tz);
        assertEquals(date + " " + lat, SunTimes.Kind.NORMAL, s.kind());
        long tolerance = Math.abs(lat) <= 72 ? SunTimes.TOLERANCE_MILLIS : SunTimes.POLAR_TOLERANCE_MILLIS;
        near(lat + "," + lon + " rise", s.sunrise(), rise, tz, tolerance);
        near(lat + "," + lon + " set", s.sunset(), set, tz, tolerance);
    }

    @Test
    public void matchesThePublishedValuesUpTo72Degrees() {
        row("2026-03-20", 0, 0, 0, "2026-03-20T06:04", "2026-03-20T18:11");
        row("2026-06-21", 51.4769, 0, 0, "2026-06-21T03:43", "2026-06-21T20:21");
        row("2026-12-21", 51.4769, 0, 0, "2026-12-21T08:03", "2026-12-21T15:53");
        row("2026-06-21", 40.7128, -74.006, -4, "2026-06-21T05:25", "2026-06-21T20:31");
        row("2026-12-21", -33.8688, 151.2093, 11, "2026-12-21T05:41", "2026-12-21T20:05");
        row("2026-09-23", 19.4326, -99.1332, -6, "2026-09-23T06:26", "2026-09-23T18:32");
        row("2026-03-15", -54.8019, -68.303, -3, "2026-03-15T07:25", "2026-03-15T19:58");
        row("2027-06-21", 1.3521, 103.8198, 8, "2027-06-21T07:00", "2027-06-21T19:12");
        row("2025-04-10", 35.6762, 139.6503, 9, "2025-04-10T05:16", "2025-04-10T18:10");
        row("2026-01-15", 69.6492, 18.9553, 1, "2026-01-15T11:29", "2026-01-15T12:19");
        row("2026-05-15", 69.6492, 18.9553, 2, "2026-05-15T01:43", "2026-05-15T23:48");
    }

    @Test
    public void matchesThePublishedValuesBeyond72Degrees() {
        row("2026-03-20", 78.2232, 15.6267, 1, "2026-03-20T05:52", "2026-03-20T18:22");
        row("2026-09-23", -77.8419, 166.6863, 12, "2026-09-23T06:32", "2026-09-23T19:04");
    }

    /** tz=0 rows for 2026-06-21 ("Rise 02:55") and 2026-06-22 ("Set 00:04"). */
    @Test
    public void aSunsetAfterMidnightIsOnTheNextDay() {
        row("2026-06-21", 64.1466, -21.9426, 0, "2026-06-21T02:55", "2026-06-22T00:04");
    }

    @Test
    public void theDateIsTheLocalDateEvenFarFromTheZoneMeridian() {
        row("2026-06-21", -13.8333, -171.75, 13, "2026-06-21T06:49", "2026-06-21T18:08");
        row("2026-03-10", 1.87, -157.43, 14, "2026-03-10T06:37", "2026-03-10T18:43");
    }

    /** "Object continuously above the Horizon" and "... below the Horizon". */
    @Test
    public void polarDayAndPolarNightAreResultsNotNumbers() {
        polar(sun("2026-06-21", 69.6492, 18.9553, 2), SunTimes.Kind.POLAR_DAY);
        polar(sun("2026-12-21", 69.6492, 18.9553, 1), SunTimes.Kind.POLAR_NIGHT);
        polar(sun("2026-06-21", -77.8419, 166.6863, 12), SunTimes.Kind.POLAR_NIGHT);
        polar(sun("2026-12-21", -77.8419, 166.6863, 13), SunTimes.Kind.POLAR_DAY);
        polar(sun("2026-06-21", 90, 0, 0), SunTimes.Kind.POLAR_DAY);
        polar(sun("2026-06-21", -90, 0, 0), SunTimes.Kind.POLAR_NIGHT);
    }

    private static void polar(SunTimes s, SunTimes.Kind kind) {
        assertEquals(kind, s.kind());
        assertNotNull(s.solarNoon());
        for (int i = 0; i < 2; i++) {
            try {
                Instant none = i == 0 ? s.sunrise() : s.sunset();
                fail("got " + none + " for " + kind);
            } catch (IllegalStateException expected) {
                assertTrue(expected.getMessage(), expected.getMessage().contains(kind.name()));
            }
        }
    }

    @Test
    public void refusesCoordinatesThatAreNotOnEarth() {
        double[][] bad = {{90.1, 0}, {-91, 0}, {0, 180.1}, {0, -181}, {Double.NaN, 0}, {0, Double.NaN}};
        for (double[] c : bad) {
            try {
                sun("2026-06-21", c[0], c[1], 0);
                fail("accepted " + c[0] + "," + c[1]);
            } catch (IllegalArgumentException expected) {
                assertTrue(expected.getMessage(), expected.getMessage().contains(c[1] == 0 ? "latitude" : "longitude"));
            }
        }
    }
}
