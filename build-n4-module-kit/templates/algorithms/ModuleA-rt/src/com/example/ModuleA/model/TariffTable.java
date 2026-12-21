package com.example.ModuleA.model;

import java.time.DayOfWeek;
import java.time.Instant;
import java.time.LocalDate;
import java.time.LocalDateTime;
import java.time.LocalTime;
import java.time.MonthDay;
import java.time.ZoneId;
import java.time.ZoneOffset;
import java.time.zone.ZoneOffsetTransition;
import java.util.ArrayList;
import java.util.Collections;
import java.util.Comparator;
import java.util.EnumMap;
import java.util.HashMap;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Which tariff period applies when. The period is decided by the local wall clock: the repeated autumn hour takes the
 * period of its clock time both times, the skipped spring hour never happens, and a boundary inside it acts at the
 * clock change. A period whose end is not after its start wraps inside its own calendar day: 22:00 to 06:00 is
 * 00:00-06:00 and 22:00-24:00 of that day; start equal to end is the whole day.
 */
public final class TariffTable {
    /** A cumulative counter value read at an instant. */
    public static final class Reading {
        private final long atMillis;
        private final double value;

        public Reading(long atMillis, double value) {
            this.atMillis = atMillis;
            this.value = value;
        }
    }

    public static final class Energy {
        private final Map<String, Double> byPeriod = new LinkedHashMap<String, Double>();
        private double interpolated;
        private long unmeasuredMillis;
        private int decreases;

        /** Counter units per period; every period of the table is listed. */
        public Map<String, Double> byPeriod() {
            return Collections.unmodifiableMap(byPeriod);
        }

        /** The part of {@link #byPeriod()} that was prorated by time, not read at a boundary. */
        public double interpolated() {
            return interpolated;
        }

        /** Window time with no usable pair of readings. */
        public long unmeasuredMillis() {
            return unmeasuredMillis;
        }

        /** Intervals where the counter went down (reset or replaced meter); they are not counted. */
        public int decreases() {
            return decreases;
        }
    }

    private static final class Slot {
        private final String period;
        private final long from;
        private final long to;

        private Slot(String period, long from, long to) {
            this.period = period;
            this.from = from;
            this.to = to;
        }
    }

    private static final long DAY_NANOS = 86400L * 1000000000L;
    private static final int LEAP_YEAR = 2000;

    private final Map<MonthDay, String> seasons;
    private final Map<DayOfWeek, String> week;
    private final Map<LocalDate, String> dates;
    private final Map<String, List<Slot>> days;
    private final List<String> periods;

    private TariffTable(Builder b, Map<MonthDay, String> seasons, Map<String, List<Slot>> days) {
        this.seasons = seasons;
        this.week = new EnumMap<DayOfWeek, String>(b.week);
        this.dates = new HashMap<LocalDate, String>(b.dates);
        this.days = days;
        this.periods = new ArrayList<String>(b.periods);
    }

    public static Builder builder() {
        return new Builder();
    }

    public String periodAt(long atMillis, ZoneId zone) {
        LocalDateTime local = LocalDateTime.ofInstant(Instant.ofEpochMilli(atMillis), zone);
        return slot(local).period;
    }

    /** Real time per period inside [from, to); every period of the table is listed. */
    public Map<String, Long> millisByPeriod(long fromMillis, long toMillis, ZoneId zone) {
        checkWindow(fromMillis, toMillis);
        Map<String, Long> sums = new LinkedHashMap<String, Long>();
        for (String p : periods) {
            sums.put(p, 0L);
        }
        for (long t = fromMillis; t < toMillis;) {
            String p = periodAt(t, zone);
            long end = Math.min(nextChange(t, zone), toMillis);
            sums.put(p, sums.get(p) + end - t);
            t = end;
        }
        return sums;
    }

    /**
     * The counter increase per period inside [from, to). An increase between two readings is spread evenly over the
     * time between them, so read the counter close to the boundaries when the split matters.
     *
     * @param readings in strictly increasing time; those outside the window only serve the intervals that cross it.
     */
    public Energy energy(List<Reading> readings, long fromMillis, long toMillis, ZoneId zone) {
        checkWindow(fromMillis, toMillis);
        Energy e = new Energy();
        for (String p : periods) {
            e.byPeriod.put(p, 0.0);
        }
        long measured = 0;
        Reading a = null;
        for (Reading b : readings) {
            if (Double.isNaN(b.value) || Double.isInfinite(b.value)) {
                throw new IllegalArgumentException("reading is not a number at " + b.atMillis);
            }
            if (a != null && b.atMillis <= a.atMillis) {
                throw new IllegalArgumentException("reading out of order: " + b.atMillis + " after " + a.atMillis);
            }
            if (a != null) {
                long begin = Math.max(a.atMillis, fromMillis);
                long end = Math.min(b.atMillis, toMillis);
                if (begin < end && b.value < a.value) {
                    e.decreases++;
                } else if (begin < end) {
                    measured += end - begin;
                    spread(e, a, b, begin, end, zone);
                }
            }
            a = b;
        }
        e.unmeasuredMillis = toMillis - fromMillis - measured;
        return e;
    }

    private void spread(Energy e, Reading a, Reading b, long begin, long end, ZoneId zone) {
        double perMilli = (b.value - a.value) / (b.atMillis - a.atMillis);
        boolean whole = begin == a.atMillis && end == b.atMillis && nextChange(begin, zone) >= end;
        for (long t = begin; t < end;) {
            String p = periodAt(t, zone);
            long next = Math.min(nextChange(t, zone), end);
            double part = perMilli * (next - t);
            e.byPeriod.put(p, e.byPeriod.get(p) + part);
            if (!whole) {
                e.interpolated += part;
            }
            t = next;
        }
    }

    private static void checkWindow(long fromMillis, long toMillis) {
        if (toMillis < fromMillis) {
            throw new IllegalArgumentException("window ends before it starts: " + fromMillis + " to " + toMillis);
        }
    }

    /** The first instant after t where the period can change: the next boundary, midnight or clock change. */
    private long nextChange(long t, ZoneId zone) {
        Instant now = Instant.ofEpochMilli(t);
        ZoneOffset offset = zone.getRules().getOffset(now);
        LocalDateTime local = LocalDateTime.ofInstant(now, offset);
        long end = slot(local).to;
        LocalDateTime boundary = end == DAY_NANOS ? local.toLocalDate().plusDays(1).atStartOfDay()
            : local.toLocalDate().atTime(LocalTime.ofNanoOfDay(end));
        Instant next = boundary.toInstant(offset);
        ZoneOffsetTransition change = zone.getRules().nextTransition(now);
        if (change != null && change.getInstant().isBefore(next)) {
            next = change.getInstant();
        }
        // A boundary below one millisecond must still move forward.
        return Math.max(next.toEpochMilli(), t + 1);
    }

    private Slot slot(LocalDateTime local) {
        LocalDate date = local.toLocalDate();
        String dayType = dates.containsKey(date) ? dates.get(date) : week.get(date.getDayOfWeek());
        long nanos = local.toLocalTime().toNanoOfDay();
        for (Slot s : days.get(key(seasons.get(MonthDay.from(date)), dayType))) {
            if (nanos < s.to) {
                return s;
            }
        }
        throw new IllegalStateException("no period at " + local);
    }

    private static String key(String season, String dayType) {
        return season + " / " + dayType;
    }

    private static final class Season {
        private final String name;
        private final MonthDay first;
        private final MonthDay last;

        private Season(String name, MonthDay first, MonthDay last) {
            this.name = name;
            this.first = first;
            this.last = last;
        }
    }

    /** The table as data; {@link #build()} refuses anything that leaves an instant with no period or two. */
    public static final class Builder {
        private final List<Season> seasonList = new ArrayList<Season>();
        private final Map<DayOfWeek, String> week = new EnumMap<DayOfWeek, String>(DayOfWeek.class);
        private final Map<LocalDate, String> dates = new LinkedHashMap<LocalDate, String>();
        private final Map<String, List<Slot>> slots = new LinkedHashMap<String, List<Slot>>();
        private final List<String[]> used = new ArrayList<String[]>();
        private final List<String> periods = new ArrayList<String>();
        private final List<String> errors = new ArrayList<String>();

        private Builder() {
        }

        /** Both ends included; a season may wrap the new year. */
        public Builder season(String name, MonthDay first, MonthDay last) {
            seasonList.add(new Season(name, first, last));
            return this;
        }

        public Builder dayType(String name, DayOfWeek... weekdays) {
            for (DayOfWeek d : weekdays) {
                if (week.put(d, name) != null) {
                    errors.add("overlap: " + d + " has two day types");
                }
            }
            return this;
        }

        /** A dated exception such as a holiday; it wins over the weekday. */
        public Builder date(LocalDate date, String dayType) {
            if (dates.put(date, dayType) != null) {
                errors.add("overlap: " + date + " is listed twice");
            }
            return this;
        }

        public Builder period(String season, String dayType, String period, LocalTime start, LocalTime end) {
            String key = key(season, dayType);
            if (!slots.containsKey(key)) {
                slots.put(key, new ArrayList<Slot>());
                used.add(new String[] {season, dayType});
            }
            long from = start.toNanoOfDay();
            long to = end.toNanoOfDay();
            if (to > from) {
                slots.get(key).add(new Slot(period, from, to));
            } else {
                slots.get(key).add(new Slot(period, from, DAY_NANOS));
                if (to > 0) {
                    slots.get(key).add(new Slot(period, 0, to));
                }
            }
            if (!periods.contains(period)) {
                periods.add(period);
            }
            return this;
        }

        public TariffTable build() {
            if (!errors.isEmpty()) {
                throw new IllegalArgumentException(errors.get(0));
            }
            Map<MonthDay, String> calendar = calendar();
            for (DayOfWeek d : DayOfWeek.values()) {
                if (!week.containsKey(d)) {
                    throw new IllegalArgumentException("gap: no day type for " + d);
                }
            }
            List<String> dayTypes = new ArrayList<String>(week.values());
            dayTypes.addAll(dates.values());
            for (String[] pair : used) {
                if (!calendar.containsValue(pair[0])) {
                    throw new IllegalArgumentException("unknown season: " + pair[0]);
                }
                if (!dayTypes.contains(pair[1])) {
                    throw new IllegalArgumentException("unknown day type: " + pair[1]);
                }
            }
            Map<String, List<Slot>> days = new HashMap<String, List<Slot>>();
            for (Season s : seasonList) {
                for (String dayType : dayTypes) {
                    String key = key(s.name, dayType);
                    days.put(key, covering(key, slots.get(key)));
                }
            }
            return new TariffTable(this, calendar, days);
        }

        private Map<MonthDay, String> calendar() {
            Map<MonthDay, String> calendar = new HashMap<MonthDay, String>();
            for (LocalDate d = LocalDate.of(LEAP_YEAR, 1, 1); d.getYear() == LEAP_YEAR; d = d.plusDays(1)) {
                MonthDay day = MonthDay.from(d);
                for (Season s : seasonList) {
                    boolean wraps = s.first.isAfter(s.last);
                    boolean from = !day.isBefore(s.first);
                    boolean to = !day.isAfter(s.last);
                    if ((wraps ? from || to : from && to) && calendar.put(day, s.name) != null) {
                        throw new IllegalArgumentException("overlap: two seasons hold " + day);
                    }
                }
                // A season list that ends on 28 February still has to say where 29 February goes.
                if (!calendar.containsKey(day)) {
                    throw new IllegalArgumentException("gap: no season holds " + day);
                }
            }
            return calendar;
        }

        private static List<Slot> covering(String key, List<Slot> listed) {
            List<Slot> sorted = new ArrayList<Slot>(listed == null ? Collections.<Slot>emptyList() : listed);
            Collections.sort(sorted, new Comparator<Slot>() {
                @Override
                public int compare(Slot a, Slot b) {
                    return Long.compare(a.from, b.from);
                }
            });
            long covered = 0;
            for (Slot s : sorted) {
                if (s.from != covered) {
                    String kind = s.from < covered ? "overlap" : "gap";
                    throw new IllegalArgumentException(kind + " in " + key + " at " + LocalTime.ofNanoOfDay(
                        Math.min(s.from, covered)));
                }
                covered = s.to;
            }
            if (covered != DAY_NANOS) {
                throw new IllegalArgumentException("gap in " + key + " from " + LocalTime.ofNanoOfDay(covered));
            }
            return sorted;
        }
    }
}
