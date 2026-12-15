/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.history.model;

/** PointBudget — which of N points a chart that can draw only B of them keeps (zero-Baja). */
public final class PointBudget
{
  private PointBudget() {}

  /**
   * The indexes kept out of {@code n} points for a budget of {@code budget} (raised to 2): all of them when they fit,
   * else evenly spaced ones that always include the first and the last.
   */
  public static int[] pick(int n, int budget)
  {
    int b = Math.max(2, budget);
    int count = Math.min(n, b);
    int[] out = new int[count];
    if (n <= b) {
      for (int i = 0; i < count; i++) out[i] = i;
      return out;
    }
    for (int i = 0; i < count; i++) out[i] = (int) ((long) i * (n - 1) / (count - 1));
    return out;
  }
}
