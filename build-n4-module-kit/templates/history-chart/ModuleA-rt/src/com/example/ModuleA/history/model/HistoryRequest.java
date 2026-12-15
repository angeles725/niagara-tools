/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.history.model;

import java.util.function.Function;
import java.util.regex.Pattern;

/**
 * HistoryRequest — what one chart request asks for, parsed and bounded with no station in reach (zero-Baja, so a
 * plain JUnit test runs it).
 *
 * <p>The server holds the allow-list, never the browser: the range is one of {@link #RANGES}, the window always ends
 * "now" and starts a known length before it, and the point budget is clamped to {@link #MAX_POINTS}. The history id is
 * checked for its shape before it is turned into a {@code BHistoryId} or goes near a query, so it can never carry query
 * text. Every other input is refused with a fixed text, the first fault in the order id, range, max.</p>
 */
public final class HistoryRequest
{
  /** The allowed ranges and their lengths in milliseconds, in the order {@link #badRangeText()} names them. */
  private static final String[] RANGES = { "1h", "6h", "24h", "7d", "30d" };
  private static final long[] RANGE_MILLIS = { 3_600_000L, 21_600_000L, 86_400_000L, 604_800_000L, 2_592_000_000L };

  public static final String DEFAULT_RANGE = "24h";
  public static final int DEFAULT_POINTS = 1000;
  public static final int MIN_POINTS = 2;
  public static final int MAX_POINTS = 5000;

  static final String BAD_ID = "id must look like /station/history";
  static final String BAD_MAX = "max must be a whole number";

  /** /station/history, each part from the characters of an escaped Niagara name ({@code $20} is a space). */
  private static final Pattern ID = Pattern.compile("/[A-Za-z0-9_$.-]{1,64}/[A-Za-z0-9_$.-]{1,128}");

  private final String id;
  private final String range;
  private final long fromMillis;
  private final long toMillis;
  private final int maxPoints;

  private HistoryRequest(String id, String range, long fromMillis, long toMillis, int maxPoints)
  {
    this.id = id;
    this.range = range;
    this.fromMillis = fromMillis;
    this.toMillis = toMillis;
    this.maxPoints = maxPoints;
  }

  /** The answer of {@link #parse}: a request, or the text of the 400 (exactly one of the two is null). */
  public static final class Parsed
  {
    public final HistoryRequest request;
    public final String error;

    private Parsed(HistoryRequest request, String error)
    {
      this.request = request;
      this.error = error;
    }
  }

  /**
   * Parses the query parameters {@code id}, {@code range} and {@code max}; a lookup returns null for a missing one.
   * {@code nowMillis} is the end of the window (the servlet passes the clock, a test passes a constant).
   */
  public static Parsed parse(Function<String, String> params, long nowMillis)
  {
    String id = params.apply("id");
    if (id == null || !ID.matcher(id).matches()) return new Parsed(null, BAD_ID);
    String range = params.apply("range");
    if (range == null) range = DEFAULT_RANGE;
    long span = rangeMillis(range);
    if (span < 0) return new Parsed(null, badRangeText());
    int max = DEFAULT_POINTS;
    String maxText = params.apply("max");
    if (maxText != null) {
      long m;
      try {
        m = Long.parseLong(maxText);
      } catch (NumberFormatException e) {
        return new Parsed(null, BAD_MAX);
      }
      max = (int) Math.max(MIN_POINTS, Math.min(MAX_POINTS, m));
    }
    return new Parsed(new HistoryRequest(id, range, nowMillis - span, nowMillis, max), null);
  }

  /** The length of an allowed range, or -1; an exact match, no trimming or case folding. */
  private static long rangeMillis(String key)
  {
    for (int i = 0; i < RANGES.length; i++)
      if (RANGES[i].equals(key)) return RANGE_MILLIS[i];
    return -1L;
  }

  /** The plain text of the 400 answer for a range; it names every allowed range. */
  public static String badRangeText()
  {
    StringBuilder sb = new StringBuilder("range must be one of ");
    for (int i = 0; i < RANGES.length; i++) sb.append(i == 0 ? "" : ", ").append(RANGES[i]);
    return sb.toString();
  }

  public String id() { return id; }
  public String range() { return range; }
  public long fromMillis() { return fromMillis; }
  public long toMillis() { return toMillis; }
  public long spanMillis() { return toMillis - fromMillis; }
  public int maxPoints() { return maxPoints; }
}
