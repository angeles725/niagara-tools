package com.example.ModuleA.model;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertTrue;
import static org.junit.Assert.fail;

import java.time.DayOfWeek;
import java.time.LocalDate;
import java.time.LocalDateTime;
import java.time.LocalTime;
import java.time.MonthDay;
import java.time.ZoneId;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import java.util.Map;
import org.junit.Test;

/** An invented table: no utility's tariff. 2027-02-01 is a Monday; 2026-03-08 and 2026-11-01 are Sundays. */
public class TariffTableTest {
    private static final ZoneId UTC = ZoneId.of("UTC");
    private static final ZoneId NY = ZoneId.of("America/New_York");
    private static final long HOUR = 3600000L;
    private static final DayOfWeek[] WEEK = {DayOfWeek.MONDAY, DayOfWeek.TUESDAY, DayOfWeek.WEDNESDAY,
        DayOfWeek.THURSDAY, DayOfWeek.FRIDAY};

    private static LocalTime t(String s) {
        return LocalTime.parse(s);
    }

    private static TariffTable.Builder base() {
        return TariffTable.builder()
            .season("warm", MonthDay.of(4, 1), MonthDay.of(10, 31))
            .season("cold", MonthDay.of(11, 1), MonthDay.of(3, 31))
            .dayType("work", WEEK)
            .dayType("rest", DayOfWeek.SATURDAY, DayOfWeek.SUNDAY);
    }

    private static TariffTable.Builder complete(String restBoundary) {
        TariffTable.Builder b = base().date(LocalDate.of(2027, 2, 3), "holiday");
        for (String season : new String[] {"warm", "cold"}) {
            b.period(season, "work", "night", t("22:00"), t("06:00"))
                .period(season, "work", "day", t("06:00"), t("18:00"))
                .period(season, "work", "evening", t("18:00"), t("22:00"))
                .period(season, "holiday", "holiday", t("00:00"), t("00:00"));
        }
        return b.period("warm", "rest", "weekend", t("00:00"), t("00:00"))
            .period("cold", "rest", "early", t("00:00"), t(restBoundary))
            .period("cold", "rest", "late", t(restBoundary), t("00:00"));
    }

    private static TariffTable table() {
        return complete("01:30").build();
    }

    private static long at(ZoneId zone, String local) {
        return LocalDateTime.parse(local).atZone(zone).toInstant().toEpochMilli();
    }

    private static String utc(String local) {
        return table().periodAt(at(UTC, local), UTC);
    }

    private static long millis(Map<String, Long> m, String period) {
        Long v = m.get(period);
        assertTrue("no entry for " + period, v != null);
        return v;
    }

    private static TariffTable.Reading reading(String local, double value) {
        return new TariffTable.Reading(at(UTC, local), value);
    }

    private static void refused(TariffTable.Builder b, String word) {
        try {
            b.build();
            fail("table accepted, expected: " + word);
        } catch (IllegalArgumentException e) {
            assertTrue(e.getMessage(), e.getMessage().contains(word));
        }
    }

    @Test
    public void aPeriodStartsAtItsStartAndEndsBeforeItsEnd() {
        assertEquals("night", utc("2027-02-01T05:59:59.999"));
        assertEquals("day", utc("2027-02-01T06:00"));
        assertEquals("evening", utc("2027-02-01T18:00"));
        assertEquals("night", utc("2027-02-01T22:00"));
    }

    @Test
    public void aPeriodOverMidnightCoversBothEndsOfItsDay() {
        assertEquals("night", utc("2027-02-01T23:59"));
        assertEquals("night", utc("2027-02-02T00:00"));
        assertEquals("early", utc("2027-02-06T00:00"));
    }

    @Test
    public void dayTypesAndSeasonsComeFromTheData() {
        assertEquals("holiday", utc("2027-02-03T12:00"));
        assertEquals("day", utc("2027-03-31T12:00"));
        assertEquals("late", utc("2027-01-02T12:00"));
        assertEquals("weekend", utc("2027-04-03T12:00"));
        assertEquals("weekend", utc("2027-10-31T12:00"));
        assertEquals("late", utc("2027-11-06T12:00"));
        assertEquals("day", utc("2028-02-29T12:00"));
    }

    @Test
    public void timePerPeriodListsEveryPeriodAndSplitsAtMidnight() {
        Map<String, Long> m = table().millisByPeriod(at(UTC, "2027-02-01T21:00"), at(UTC, "2027-02-02T07:00"), UTC);
        assertEquals(HOUR, millis(m, "evening"));
        assertEquals(8 * HOUR, millis(m, "night"));
        assertEquals(HOUR, millis(m, "day"));
        assertEquals(0L, millis(m, "weekend"));
        assertEquals(7, m.size());
    }

    @Test
    public void theRepeatedAutumnHourTakesThePeriodOfItsWallClockTwice() {
        Map<String, Long> m = table().millisByPeriod(at(NY, "2026-11-01T00:00"), at(NY, "2026-11-02T00:00"), NY);
        assertEquals(2 * HOUR, millis(m, "early"));
        assertEquals(23 * HOUR, millis(m, "late"));
    }

    @Test
    public void theSkippedSpringHourBelongsToNoPeriod() {
        Map<String, Long> m = table().millisByPeriod(at(NY, "2026-03-08T00:00"), at(NY, "2026-03-09T00:00"), NY);
        assertEquals(3 * HOUR / 2, millis(m, "early"));
        assertEquals(43 * HOUR / 2, millis(m, "late"));
    }

    @Test
    public void aBoundaryInsideTheSkippedHourActsAtTheClockChange() {
        Map<String, Long> m = complete("02:30").build()
            .millisByPeriod(at(NY, "2026-03-08T00:00"), at(NY, "2026-03-09T00:00"), NY);
        assertEquals(2 * HOUR, millis(m, "early"));
        assertEquals(21 * HOUR, millis(m, "late"));
    }

    @Test
    public void energyIsProratedByTimeAcrossABoundaryAndSaysHowMuchWas() {
        TariffTable.Energy e = table().energy(Arrays.asList(
            reading("2027-02-01T04:00", 100), reading("2027-02-01T05:00", 101), reading("2027-02-01T08:00", 107)),
            at(UTC, "2027-02-01T04:00"), at(UTC, "2027-02-01T08:00"), UTC);
        assertEquals(3.0, e.byPeriod().get("night"), 1e-9);
        assertEquals(4.0, e.byPeriod().get("day"), 1e-9);
        assertEquals(0.0, e.byPeriod().get("evening"), 1e-9);
        assertEquals(6.0, e.interpolated(), 1e-9);
        assertEquals(0L, e.unmeasuredMillis());
        assertEquals(0, e.decreases());
    }

    @Test
    public void energyOutsideTheWindowIsCutAndTimeWithoutReadingsIsReported() {
        TariffTable.Energy e = table().energy(Arrays.asList(
            reading("2027-02-01T06:00", 0), reading("2027-02-01T10:00", 40)),
            at(UTC, "2027-02-01T08:00"), at(UTC, "2027-02-01T11:00"), UTC);
        assertEquals(20.0, e.byPeriod().get("day"), 1e-9);
        assertEquals(20.0, e.interpolated(), 1e-9);
        assertEquals(HOUR, e.unmeasuredMillis());
        TariffTable.Energy none = table().energy(new ArrayList<TariffTable.Reading>(),
            at(UTC, "2027-02-01T08:00"), at(UTC, "2027-02-01T11:00"), UTC);
        assertEquals(3 * HOUR, none.unmeasuredMillis());
        assertEquals(0.0, none.byPeriod().get("day"), 0.0);
    }

    @Test
    public void aCounterThatGoesDownIsNotCountedAndIsReported() {
        TariffTable.Energy e = table().energy(Arrays.asList(
            reading("2027-02-01T08:00", 500), reading("2027-02-01T09:00", 2), reading("2027-02-01T10:00", 5)),
            at(UTC, "2027-02-01T08:00"), at(UTC, "2027-02-01T10:00"), UTC);
        assertEquals(3.0, e.byPeriod().get("day"), 1e-9);
        assertEquals(1, e.decreases());
        assertEquals(HOUR, e.unmeasuredMillis());
    }

    @Test
    public void refusesReadingsOutOfOrderOrNotFinite() {
        List<List<TariffTable.Reading>> bad = Arrays.asList(
            Arrays.asList(reading("2027-02-01T09:00", 1), reading("2027-02-01T08:00", 2)),
            Arrays.asList(reading("2027-02-01T09:00", 1), reading("2027-02-01T09:00", 2)),
            Arrays.asList(reading("2027-02-01T09:00", Double.NaN)));
        for (List<TariffTable.Reading> readings : bad) {
            try {
                table().energy(readings, 0L, 1L, UTC);
                fail("accepted " + readings.size() + " readings");
            } catch (IllegalArgumentException expected) {
                assertTrue(expected.getMessage(), expected.getMessage().contains("reading"));
            }
        }
    }

    @Test
    public void refusesOverlapsAndGapsWhenTheTableIsBuilt() {
        refused(complete("01:30").period("warm", "work", "extra", t("12:00"), t("13:00")), "overlap");
        refused(complete("01:30").period("warm", "work", "extra", t("23:00"), t("23:30")), "overlap");
        refused(base().period("warm", "work", "day", t("00:00"), t("23:00"))
            .period("cold", "work", "day", t("00:00"), t("00:00"))
            .period("warm", "rest", "day", t("00:00"), t("00:00"))
            .period("cold", "rest", "day", t("00:00"), t("00:00")), "gap");
        refused(base().period("warm", "work", "day", t("00:00"), t("00:00")), "gap");
    }

    @Test
    public void refusesSeasonsAndDayTypesThatDoNotCoverTheCalendarOnce() {
        refused(complete("01:30").season("extra", MonthDay.of(5, 1), MonthDay.of(5, 2)), "overlap");
        refused(TariffTable.builder().season("part", MonthDay.of(1, 1), MonthDay.of(2, 28))
            .dayType("all", DayOfWeek.values()).period("part", "all", "p", t("00:00"), t("00:00")), "gap");
        refused(TariffTable.builder().season("all", MonthDay.of(1, 1), MonthDay.of(12, 31))
            .dayType("work", WEEK).period("all", "work", "p", t("00:00"), t("00:00")), "SATURDAY");
        refused(complete("01:30").dayType("extra", DayOfWeek.MONDAY), "MONDAY");
        refused(complete("01:30").date(LocalDate.of(2027, 2, 3), "work"), "2027-02-03");
        refused(complete("01:30").period("summer", "work", "p", t("00:00"), t("00:00")), "summer");
        refused(complete("01:30").period("warm", "market", "p", t("00:00"), t("00:00")), "market");
    }
}
