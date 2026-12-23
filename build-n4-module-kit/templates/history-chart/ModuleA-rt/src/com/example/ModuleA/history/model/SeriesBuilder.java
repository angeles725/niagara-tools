/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.history.model;

import java.util.Arrays;

/**
 * SeriesBuilder — folds the records of one read into the points of the answer (zero-Baja).
 *
 * <p>The adapter calls {@link #add} once per record, <b>newest first</b>, and stops the read the first time it returns
 * false: that is the record cap, so one request never reads more than {@code recordCap} records and one, and a window
 * that holds more keeps its newest records and says it was truncated. A raw plan keeps each held value; a rollup
 * plan keeps one point per bucket, the mean of its records at the bucket's start, and a bucket with no record has no
 * point. {@link #finish} thins whatever is left to the point budget, so the answer never holds more than the budget,
 * however far the estimate was off. A value JSON cannot carry (NaN, infinity) is skipped and
 * counted, never written.</p>
 */
public final class SeriesBuilder
{
  private final RollupPlan plan;
  private final int budget;
  private final int recordCap;
  private long[] times;
  private double[] values;
  private int records;
  private boolean truncated;

  public SeriesBuilder(RollupPlan plan, int budget, int recordCap)
  {
    this.plan = plan;
    this.budget = Math.max(2, budget);
    this.recordCap = Math.max(1, recordCap);
    this.times = new long[Math.min(64, this.recordCap)];
    this.values = new double[times.length];
  }

  /** The finished answer: parallel arrays and the facts a client shows (records held, skipped, cut short). */
  public static final class Series
  {
    public final long[] times;
    public final double[] values;
    public final int records;
    public final int skipped;
    public final boolean truncated;
    public final long rollupMs;

    private Series(long[] times, double[] values, int records, int skipped, boolean truncated, long rollupMs)
    {
      this.times = times;
      this.values = values;
      this.records = records;
      this.skipped = skipped;
      this.truncated = truncated;
      this.rollupMs = rollupMs;
    }
  }

  /** Takes the next older record; false when the cap is reached (it is not taken and the read should stop). */
  public boolean add(long timeMillis, double value)
  {
    if (records >= recordCap) {
      truncated = true;
      return false;
    }
    if (records == times.length) {
      int length = (int) Math.min(recordCap, records * 2L);
      times = Arrays.copyOf(times, length);
      values = Arrays.copyOf(values, length);
    }
    times[records] = timeMillis;
    values[records] = value;
    records++;
    return true;
  }

  public Series finish()
  {
    long[] t = new long[records];
    double[] v = new double[records];
    int size = 0;
    int skipped = 0;
    long bucketStart = 0L;
    double sum = 0.0;
    int inBucket = 0;
    for (int at = records - 1; at >= 0; at--) {   // oldest first in the answer
      long time = times[at];
      double value = values[at];
      if (Double.isNaN(value) || Double.isInfinite(value)) {
        skipped++;
        continue;
      }
      if (!plan.isRollup()) {
        t[size] = time;
        v[size++] = value;
        continue;
      }
      long start = Math.floorDiv(time, plan.intervalMs()) * plan.intervalMs();
      if (inBucket > 0 && start != bucketStart) {
        t[size] = bucketStart;
        v[size++] = sum / inBucket;
        sum = 0.0;
        inBucket = 0;
      }
      bucketStart = start;
      sum += value;
      inBucket++;
    }
    if (inBucket > 0) {
      t[size] = bucketStart;
      v[size++] = sum / inBucket;
    }
    int[] keep = PointBudget.pick(size, budget);
    long[] kt = new long[keep.length];
    double[] kv = new double[keep.length];
    for (int i = 0; i < keep.length; i++) {
      kt[i] = t[keep[i]];
      kv[i] = v[keep[i]];
    }
    return new Series(kt, kv, records, skipped, truncated, plan.intervalMs());
  }
}
