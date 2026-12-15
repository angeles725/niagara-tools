/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

/**
 * RangeRule — what makes a low/high pair a legal range, with no Baja import so a plain JUnit test runs it without
 * a station or Workbench (types/wb-widgets.md § wb/model testable seam). The field editor calls it before it saves
 * and keeps layout and delegation only.
 */
public final class RangeRule
{
  /** The reason when a bound is not a finite number. */
  public static final String NOT_FINITE = "low and high must be finite numbers";

  /** The reason when the low bound is above the high bound. */
  public static final String LOW_ABOVE_HIGH = "low must not be greater than high";

  private RangeRule() {}

  /** Why low..high is refused, or null when it is a legal range; equal bounds are legal. */
  public static String check(double low, double high)
  {
    if (!isFinite(low) || !isFinite(high)) return NOT_FINITE;
    if (low > high) return LOW_ABOVE_HIGH;
    return null;
  }

  private static boolean isFinite(double value)
  {
    return !Double.isNaN(value) && !Double.isInfinite(value);
  }
}
