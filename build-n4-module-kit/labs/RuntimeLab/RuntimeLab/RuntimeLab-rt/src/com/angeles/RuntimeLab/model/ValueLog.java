/*
 * Copyright 2026 Angeles. All Rights Reserved.
 */
package com.angeles.RuntimeLab.model;

/**
 * ValueLog — the values an action received, comma separated in arrival order, with no coalescing of its own: what
 * the log holds is what reached the action. Zero-Baja (unit-tested with run-pure-test.sh).
 */
public final class ValueLog
{
  private ValueLog() {}

  /** Returns {@code log} with {@code value} added last; a log over {@code max} values loses its oldest. */
  public static String append(String log, int value, int max)
  {
    String all = (log == null || log.isEmpty()) ? String.valueOf(value) : log + "," + value;
    int limit = Math.max(1, max);
    String[] parts = all.split(",");
    if (parts.length <= limit) return all;
    StringBuilder out = new StringBuilder();
    for (int i = parts.length - limit; i < parts.length; i++)
    {
      if (out.length() > 0) out.append(',');
      out.append(parts[i]);
    }
    return out.toString();
  }

  /** The number of values in {@code log}; 0 for null or empty. */
  public static int count(String log)
  {
    return (log == null || log.isEmpty()) ? 0 : log.split(",").length;
  }
}
