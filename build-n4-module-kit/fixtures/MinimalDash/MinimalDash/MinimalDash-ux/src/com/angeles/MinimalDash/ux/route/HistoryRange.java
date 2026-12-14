/*
 * Copyright 2026 Angeles. All Rights Reserved.
 */
package com.angeles.MinimalDash.ux.route;

/**
 * The history ranges a route accepts: 1 h, 6 h and 24 h (types/dashboard.md, open detail view).
 *
 * <p>The servlet holds this allow-list, never the browser: a route that reads a history takes the range as one of
 * these keys, answers any other value with a plain 400 ({@link #badRequestText()}) before it queries anything, and
 * builds the start time itself from {@link #millis(String)}. Zero-Baja, Java 8: a pure class a JUnit test runs.</p>
 */
final class HistoryRange
{
  private HistoryRange() {}

  /** The range a route uses when the request names none. */
  static final String DEFAULT = "24h";

  /** What {@link #millis(String)} returns for a value that is not an allowed range. */
  static final long REJECTED = -1L;

  private static final String[] KEYS = { "1h", "6h", "24h" };
  private static final long[] MILLIS = { 3600000L, 21600000L, 86400000L };

  /** The length of an allowed range in milliseconds, or {@link #REJECTED}; an exact match, no trimming or case folding. */
  static long millis(String key)
  {
    for (int i = 0; i < KEYS.length; i++) {
      if (KEYS[i].equals(key)) {
        return MILLIS[i];
      }
    }
    return REJECTED;
  }

  static boolean isAllowed(String key)
  {
    return millis(key) != REJECTED;
  }

  /** The plain text of the 400 answer; it names every allowed range. */
  static String badRequestText()
  {
    StringBuilder sb = new StringBuilder("range must be one of ");
    for (int i = 0; i < KEYS.length; i++) {
      sb.append(i == 0 ? "" : ", ").append(KEYS[i]);
    }
    return sb.toString();
  }
}
