package com.example.ModuleA.model;

import java.time.Instant;
import java.time.LocalDate;
import java.time.ZoneId;
import java.time.ZoneOffset;

/**
 * Sunrise, sunset and solar noon of one local date, by the equations of the NOAA Solar Calculator (after J. Meeus,
 * "Astronomical Algorithms"): https://gml.noaa.gov/grad/solcalc/calcdetails.html . Sea level, flat horizon, standard
 * refraction (zenith 90.833 degrees). NOAA states one minute up to latitude 72 and ten minutes beyond.
 */
public final class SunTimes {
    public enum Kind { NORMAL, POLAR_DAY, POLAR_NIGHT }

    public static final long TOLERANCE_MILLIS = 60000L;
    public static final long POLAR_TOLERANCE_MILLIS = 600000L;

    private static final double ZENITH = 90.833;
    private static final double UNIX_EPOCH_JULIAN_DAY = 2440587.5;
    private static final double J2000 = 2451545.0;

    private final Kind kind;
    private final Instant sunrise;
    private final Instant sunset;
    private final Instant solarNoon;

    private SunTimes(Kind kind, Instant sunrise, Instant sunset, Instant solarNoon) {
        this.kind = kind;
        this.sunrise = sunrise;
        this.sunset = sunset;
        this.solarNoon = solarNoon;
    }

    /**
     * @param latitude degrees, north positive
     * @param longitude degrees, east positive
     * @param date the local date in {@code zone} of the solar noon; sunrise and sunset are the ones around that noon,
     *     so near a polar circle the sunset can fall on the next date.
     */
    public static SunTimes of(double latitude, double longitude, LocalDate date, ZoneId zone) {
        if (!(latitude >= -90 && latitude <= 90)) {
            throw new IllegalArgumentException("latitude outside -90..90: " + latitude);
        }
        if (!(longitude >= -180 && longitude <= 180)) {
            throw new IllegalArgumentException("longitude outside -180..180: " + longitude);
        }
        LocalDate utcDate = date;
        Instant noon = noon(longitude, utcDate);
        LocalDate seen = noon.atZone(zone).toLocalDate();
        if (!seen.equals(date)) {
            utcDate = seen.isAfter(date) ? date.minusDays(1) : date.plusDays(1);
            noon = noon(longitude, utcDate);
        }
        double cos = cosHourAngle(latitude, new Position(noon));
        if (cos > 1) {
            return new SunTimes(Kind.POLAR_NIGHT, null, null, noon);
        }
        if (cos < -1) {
            return new SunTimes(Kind.POLAR_DAY, null, null, noon);
        }
        return new SunTimes(Kind.NORMAL, event(latitude, longitude, utcDate, noon, -1),
            event(latitude, longitude, utcDate, noon, 1), noon);
    }

    public Kind kind() {
        return kind;
    }

    /** @throws IllegalStateException on a polar day or night */
    public Instant sunrise() {
        return event(sunrise);
    }

    /** @throws IllegalStateException on a polar day or night */
    public Instant sunset() {
        return event(sunset);
    }

    public Instant solarNoon() {
        return solarNoon;
    }

    private Instant event(Instant at) {
        if (at == null) {
            throw new IllegalStateException("no sunrise or sunset: " + kind);
        }
        return at;
    }

    private static Instant utc(LocalDate date, double minutes) {
        return Instant.ofEpochMilli(date.atStartOfDay(ZoneOffset.UTC).toInstant().toEpochMilli()
            + Math.round(minutes * 60000));
    }

    private static Instant noon(double longitude, LocalDate date) {
        Instant at = utc(date, 720 - 4 * longitude);
        return utc(date, 720 - 4 * longitude - new Position(at).equationOfTime);
    }

    /** As the NOAA calculator does, a second pass uses the sun's position at the first estimate of the event. */
    private static Instant event(double latitude, double longitude, LocalDate date, Instant noon, int side) {
        Instant at = noon;
        for (int pass = 0; pass < 2; pass++) {
            Position sun = new Position(at);
            double cos = Math.max(-1, Math.min(1, cosHourAngle(latitude, sun)));
            double hourAngle = Math.toDegrees(Math.acos(cos));
            at = utc(date, 720 - 4 * longitude - sun.equationOfTime + side * 4 * hourAngle);
        }
        return at;
    }

    private static double cosHourAngle(double latitude, Position sun) {
        double lat = Math.toRadians(latitude);
        return Math.cos(Math.toRadians(ZENITH)) / (Math.cos(lat) * Math.cos(sun.declination))
            - Math.tan(lat) * Math.tan(sun.declination);
    }

    /** Declination (radians) and equation of time (minutes) at an instant; the names follow the NOAA sheet. */
    private static final class Position {
        private final double declination;
        private final double equationOfTime;

        private Position(Instant at) {
            double julianDay = UNIX_EPOCH_JULIAN_DAY + at.toEpochMilli() / 86400000.0;
            double t = (julianDay - J2000) / 36525;
            double meanLongitude = Math.toRadians((280.46646 + t * (36000.76983 + t * 0.0003032)) % 360);
            double meanAnomaly = Math.toRadians(357.52911 + t * (35999.05029 - 0.0001537 * t));
            double eccentricity = 0.016708634 - t * (0.000042037 + 0.0000001267 * t);
            double center = Math.sin(meanAnomaly) * (1.914602 - t * (0.004817 + 0.000014 * t))
                + Math.sin(2 * meanAnomaly) * (0.019993 - 0.000101 * t) + Math.sin(3 * meanAnomaly) * 0.000289;
            double node = Math.toRadians(125.04 - 1934.136 * t);
            double apparentLongitude = meanLongitude + Math.toRadians(center - 0.00569 - 0.00478 * Math.sin(node));
            double meanObliquity = 23 + (26 + (21.448 - t * (46.815 + t * (0.00059 - t * 0.001813))) / 60) / 60;
            double obliquity = Math.toRadians(meanObliquity + 0.00256 * Math.cos(node));
            declination = Math.asin(Math.sin(obliquity) * Math.sin(apparentLongitude));
            double y = Math.tan(obliquity / 2) * Math.tan(obliquity / 2);
            double radians = y * Math.sin(2 * meanLongitude) - 2 * eccentricity * Math.sin(meanAnomaly)
                + 4 * eccentricity * y * Math.sin(meanAnomaly) * Math.cos(2 * meanLongitude)
                - 0.5 * y * y * Math.sin(4 * meanLongitude)
                - 1.25 * eccentricity * eccentricity * Math.sin(2 * meanAnomaly);
            equationOfTime = 4 * Math.toDegrees(radians);
        }
    }
}
