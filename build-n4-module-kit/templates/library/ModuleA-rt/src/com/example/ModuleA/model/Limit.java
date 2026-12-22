/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

/** Keeps a value inside a range. No Baja import, so run-pure-test.sh tests it. Replace it with the library's own classes. */
public final class Limit
{
  private Limit() {}

  /** value moved into [min, max]; NaN stays NaN; a min above max is refused. */
  public static double clamp(double value, double min, double max)
  {
    if (min > max) throw new IllegalArgumentException("min " + min + " is above max " + max);
    return Math.max(min, Math.min(max, value));
  }
}
