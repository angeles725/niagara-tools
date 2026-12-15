/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.history.model;

/**
 * RollupPlan — whether a window is read raw or folded into buckets, and how wide the buckets are (zero-Baja).
 *
 * <p>A history can hold far more records in a window than any chart can draw. The decision is made before the read
 * from numbers the connection answers cheaply (record count, first and last timestamp): {@link #estimate} counts the
 * records the window holds, {@link #choose} picks raw when that is within the budget and otherwise the smallest bucket
 * of {@link #STEPS} that keeps the window within the budget. The window itself is always pushed down to the database
 * ({@code timeQuery}); rollup only shrinks what is kept, it does not widen the read.</p>
 */
public final class RollupPlan
{
  /** Bucket widths in milliseconds, smallest first: 1, 5, 10, 15, 30 s; 1, 5, 10, 15, 30 min; 1, 6, 12 h; 1 d. */
  static final long[] STEPS = { 1_000L, 5_000L, 10_000L, 15_000L, 30_000L, 60_000L, 300_000L, 600_000L, 900_000L,
      1_800_000L, 3_600_000L, 21_600_000L, 43_200_000L, 86_400_000L };

  private final long intervalMs;

  private RollupPlan(long intervalMs)
  {
    this.intervalMs = intervalMs;
  }

  /** 0 for a raw read, else the bucket width in milliseconds. */
  public long intervalMs() { return intervalMs; }

  public boolean isRollup() { return intervalMs > 0L; }

  /**
   * The records a window holds, assuming they are spread evenly between the first and the last timestamp. 0 for an
   * empty history or a window outside the data; at least 1 when the window overlaps data that has records.
   */
  public static long estimate(long recordCount, long firstMillis, long lastMillis, long fromMillis, long toMillis)
  {
    if (recordCount <= 0L) return 0L;
    if (lastMillis <= firstMillis) return fromMillis <= firstMillis && firstMillis <= toMillis ? recordCount : 0L;
    long overlap = Math.min(toMillis, lastMillis) - Math.max(fromMillis, firstMillis);
    if (overlap < 0L) return 0L;
    double share = (double) overlap / (double) (lastMillis - firstMillis);
    return Math.max(1L, Math.min(recordCount, Math.round(recordCount * share)));
  }

  /** Raw when {@code estimated} fits {@code budget} (at least 2); else the smallest bucket that fits the window. */
  public static RollupPlan choose(long spanMillis, long estimated, int budget)
  {
    int b = Math.max(2, budget);
    if (estimated <= b) return new RollupPlan(0L);
    long span = Math.max(1L, spanMillis);
    for (long step : STEPS)
      if (buckets(span, step) <= b) return new RollupPlan(step);
    return new RollupPlan((span + b - 2) / (b - 1));   // wider than a day: the smallest width that fits
  }

  /** The buckets a window of {@code span} can touch: an unaligned window reaches one more than it is long. */
  private static long buckets(long span, long step)
  {
    return (span + step - 1) / step + 1;
  }
}
