package com.example.ModuleA.model;

import java.time.Instant;
import java.time.LocalDate;
import java.time.ZoneId;
import java.util.Collections;
import java.util.List;
import java.util.SortedMap;
import java.util.TreeMap;

/**
 * Milliseconds on, per local day and in total, inside a window [from, to). A day is [start of day, start of the next
 * day) in the zone, so a day with a clock change has 23 or 25 hours.
 */
public final class RunHours {
    /** The equipment is on or off from this instant until the next entry. */
    public static final class Transition {
        private final long atMillis;
        private final boolean on;

        public Transition(long atMillis, boolean on) {
            this.atMillis = atMillis;
            this.on = on;
        }
    }

    public static final class Result {
        private final long totalMillis;
        private final SortedMap<LocalDate, Long> millisByDay;

        private Result(long totalMillis, SortedMap<LocalDate, Long> millisByDay) {
            this.totalMillis = totalMillis;
            this.millisByDay = Collections.unmodifiableSortedMap(millisByDay);
        }

        public long totalMillis() {
            return totalMillis;
        }

        /** Every local day the window touches, with 0 for a day that never ran. */
        public SortedMap<LocalDate, Long> millisByDay() {
            return millisByDay;
        }
    }

    private RunHours() {
    }

    /**
     * @param transitions ordered by time; equal states may repeat, and of two entries at one instant the later in the
     *     list wins. Entries before {@code fromMillis} set the state at the start of the window.
     * @param onBeforeFirst the state before the first entry; with an empty list, the state of the whole window.
     * @param toMillis the end of the window; a run still on there counts up to it, so do not pass a future instant.
     */
    public static Result compute(List<Transition> transitions, boolean onBeforeFirst, long fromMillis, long toMillis,
            ZoneId zone) {
        if (toMillis < fromMillis) {
            throw new IllegalArgumentException("window ends before it starts: " + fromMillis + " to " + toMillis);
        }
        SortedMap<LocalDate, Long> days = new TreeMap<LocalDate, Long>();
        if (toMillis > fromMillis) {
            LocalDate last = Instant.ofEpochMilli(toMillis - 1).atZone(zone).toLocalDate();
            for (LocalDate d = Instant.ofEpochMilli(fromMillis).atZone(zone).toLocalDate(); !d.isAfter(last);
                    d = d.plusDays(1)) {
                days.put(d, 0L);
            }
        }
        boolean on = onBeforeFirst;
        long since = fromMillis;
        long previous = Long.MIN_VALUE;
        long total = 0;
        for (Transition t : transitions) {
            if (t.atMillis < previous) {
                throw new IllegalArgumentException("transitions out of order: " + t.atMillis + " after " + previous);
            }
            previous = t.atMillis;
            long at = Math.min(Math.max(t.atMillis, fromMillis), toMillis);
            if (on) {
                total += add(days, since, at, zone);
            }
            since = at;
            on = t.on;
        }
        if (on) {
            total += add(days, since, toMillis, zone);
        }
        return new Result(total, days);
    }

    private static long add(SortedMap<LocalDate, Long> days, long begin, long end, ZoneId zone) {
        long added = 0;
        LocalDate d = Instant.ofEpochMilli(begin).atZone(zone).toLocalDate();
        while (begin < end) {
            long next = d.plusDays(1).atStartOfDay(zone).toInstant().toEpochMilli();
            long part = Math.min(end, next) - begin;
            if (part > 0) {
                Long sum = days.get(d);
                days.put(d, (sum == null ? 0 : sum) + part);
                added += part;
                begin += part;
            }
            d = d.plusDays(1);
        }
        return added;
    }
}
