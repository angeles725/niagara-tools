/*
 * Copyright 2026 Angeles. All Rights Reserved.
 */
package com.angeles.RuntimeLab.model;

/**
 * ThreadLog — the string a lab component keeps of the threads that ran its callbacks, one {@code site=thread}
 * entry per call, newest last, joined by {@code ;}. Zero-Baja (unit-tested with run-pure-test.sh).
 */
public final class ThreadLog
{
  /** Separates two entries. */
  public static final char SEPARATOR = ';';

  private ThreadLog() {}

  /**
   * Returns {@code log} with one more entry. A log longer than {@code max} entries loses its oldest ones; a
   * {@code max} below 1 keeps the latest entry only. A {@code ;} in a name is written as {@code _}, so an entry
   * cannot be split in two.
   */
  public static String record(String log, String site, String thread, int max)
  {
    String entry = clean(site) + "=" + clean(thread == null ? "unknown" : thread);
    String all = (log == null || log.isEmpty()) ? entry : log + SEPARATOR + entry;
    int limit = Math.max(1, max);
    String[] parts = all.split(String.valueOf(SEPARATOR));
    if (parts.length <= limit) return all;
    StringBuilder out = new StringBuilder();
    for (int i = parts.length - limit; i < parts.length; i++)
    {
      if (out.length() > 0) out.append(SEPARATOR);
      out.append(parts[i]);
    }
    return out.toString();
  }

  private static String clean(String s)
  {
    return s == null ? "" : s.replace(SEPARATOR, '_');
  }
}
