package com.example.ModuleA.model;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertTrue;
import static org.junit.Assert.fail;

import java.time.LocalDate;
import java.time.LocalDateTime;
import java.time.ZoneId;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Collections;
import java.util.List;
import org.junit.Test;

/** Invented data. Offsets of the two New York clock changes of 2026: 8 March 02:00 and 1 November 02:00. */
public class RunHoursTest {
    private static final ZoneId UTC = ZoneId.of("UTC");
    private static final ZoneId NY = ZoneId.of("America/New_York");
    private static final long HOUR = 3600000L;

    private static long at(ZoneId zone, String local) {
        return LocalDateTime.parse(local).atZone(zone).toInstant().toEpochMilli();
    }

    private static RunHours.Transition on(ZoneId zone, String local) {
        return new RunHours.Transition(at(zone, local), true);
    }

    private static RunHours.Transition off(ZoneId zone, String local) {
        return new RunHours.Transition(at(zone, local), false);
    }

    private static RunHours.Result run(ZoneId zone, boolean before, String from, String to, RunHours.Transition... t) {
        return RunHours.compute(Arrays.asList(t), before, at(zone, from), at(zone, to), zone);
    }

    private static long day(RunHours.Result r, String date) {
        Long v = r.millisByDay().get(LocalDate.parse(date));
        assertTrue("no entry for " + date, v != null);
        return v;
    }

    @Test
    public void countsMillisecondsAndNeverTruncatesToMinutes() {
        RunHours.Result r = run(UTC, false, "2027-02-01T00:00", "2027-02-02T00:00",
            on(UTC, "2027-02-01T10:00"), off(UTC, "2027-02-01T10:00:59.999"),
            on(UTC, "2027-02-01T11:00"), off(UTC, "2027-02-01T11:00:00.001"));
        assertEquals(60000L, r.totalMillis());
        assertEquals(60000L, day(r, "2027-02-01"));
    }

    @Test
    public void aRunOverMidnightIsSplit() {
        RunHours.Result r = run(UTC, false, "2027-02-01T00:00", "2027-02-04T00:00",
            on(UTC, "2027-02-01T23:30"), off(UTC, "2027-02-02T00:45"));
        assertEquals(30 * 60000L, day(r, "2027-02-01"));
        assertEquals(45 * 60000L, day(r, "2027-02-02"));
        assertEquals(0L, day(r, "2027-02-03"));
        assertEquals(3, r.millisByDay().size());
        assertEquals(75 * 60000L, r.totalMillis());
    }

    @Test
    public void aRunOpenAtEitherEndCountsUpToThatEnd() {
        RunHours.Result r = run(UTC, false, "2027-02-01T12:00", "2027-02-02T06:00",
            on(UTC, "2027-01-30T08:00"), off(UTC, "2027-02-01T13:00"), on(UTC, "2027-02-02T05:00"));
        assertEquals(HOUR, day(r, "2027-02-01"));
        assertEquals(HOUR, day(r, "2027-02-02"));
        assertEquals(2 * HOUR, r.totalMillis());
    }

    @Test
    public void theStateBeforeTheFirstEntryIsTheCallersStatement() {
        RunHours.Result wasOn = run(UTC, true, "2027-02-01T00:00", "2027-02-02T00:00", off(UTC, "2027-02-01T03:00"));
        RunHours.Result wasOff = run(UTC, false, "2027-02-01T00:00", "2027-02-02T00:00", off(UTC, "2027-02-01T03:00"));
        assertEquals(3 * HOUR, wasOn.totalMillis());
        assertEquals(0L, wasOff.totalMillis());
    }

    @Test
    public void anEmptyListKeepsTheStatedStateForTheWholeWindow() {
        List<RunHours.Transition> none = Collections.emptyList();
        long from = at(UTC, "2027-02-01T00:00");
        long to = at(UTC, "2027-02-03T00:00");
        assertEquals(48 * HOUR, RunHours.compute(none, true, from, to, UTC).totalMillis());
        RunHours.Result idle = RunHours.compute(none, false, from, to, UTC);
        assertEquals(0L, idle.totalMillis());
        assertEquals(2, idle.millisByDay().size());
        RunHours.Result empty = RunHours.compute(none, true, from, from, UTC);
        assertEquals(0L, empty.totalMillis());
        assertTrue(empty.millisByDay().isEmpty());
    }

    @Test
    public void repeatedStatesChangeNothingAndTheLastOfOneInstantWins() {
        RunHours.Result r = run(UTC, false, "2027-02-01T00:00", "2027-02-02T00:00",
            on(UTC, "2027-02-01T01:00"), on(UTC, "2027-02-01T02:00"), off(UTC, "2027-02-01T03:00"),
            off(UTC, "2027-02-01T04:00"), on(UTC, "2027-02-01T05:00"), off(UTC, "2027-02-01T05:00"));
        assertEquals(2 * HOUR, r.totalMillis());
    }

    @Test
    public void entriesAfterTheWindowAreNotCounted() {
        RunHours.Result r = run(UTC, false, "2027-02-01T00:00", "2027-02-01T02:00",
            on(UTC, "2027-02-01T03:00"), off(UTC, "2027-02-01T04:00"));
        assertEquals(0L, r.totalMillis());
    }

    @Test
    public void theSpringClockChangeDayHas23Hours() {
        RunHours.Result r = run(NY, true, "2026-03-07T00:00", "2026-03-10T00:00");
        assertEquals(24 * HOUR, day(r, "2026-03-07"));
        assertEquals(23 * HOUR, day(r, "2026-03-08"));
        assertEquals(24 * HOUR, day(r, "2026-03-09"));
        assertEquals(71 * HOUR, r.totalMillis());
    }

    @Test
    public void theAutumnClockChangeDayHas25Hours() {
        RunHours.Result r = run(NY, true, "2026-11-01T00:00", "2026-11-02T00:00");
        assertEquals(25 * HOUR, day(r, "2026-11-01"));
        RunHours.Result over = run(NY, false, "2026-11-01T00:00", "2026-11-02T00:00",
            on(NY, "2026-11-01T00:30"), off(NY, "2026-11-01T02:30"));
        assertEquals(3 * HOUR, over.totalMillis());
    }

    @Test
    public void aDayThatStartsAtOneOClockStillSplitsAtItsStart() {
        ZoneId havana = ZoneId.of("America/Havana");
        RunHours.Result r = run(havana, true, "2026-03-07T00:00", "2026-03-09T00:00");
        assertEquals(24 * HOUR, day(r, "2026-03-07"));
        assertEquals(23 * HOUR, day(r, "2026-03-08"));
    }

    @Test
    public void refusesOutOfOrderInputAndAReversedWindow() {
        try {
            run(UTC, false, "2027-02-01T00:00", "2027-02-02T00:00",
                on(UTC, "2027-02-01T05:00"), off(UTC, "2027-02-01T04:00"));
            fail("out of order accepted");
        } catch (IllegalArgumentException expected) {
            assertTrue(expected.getMessage(), expected.getMessage().contains("out of order"));
        }
        try {
            RunHours.compute(new ArrayList<RunHours.Transition>(), false, 10L, 9L, UTC);
            fail("reversed window accepted");
        } catch (IllegalArgumentException expected) {
            assertTrue(expected.getMessage(), expected.getMessage().contains("window"));
        }
    }
}
