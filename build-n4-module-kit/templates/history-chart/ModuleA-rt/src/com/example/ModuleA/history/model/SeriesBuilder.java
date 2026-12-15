/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.history.model;

import java.util.Arrays;

/**
 * SeriesBuilder — folds the records of one read into the points of the answer (zero-Baja).
 *
 * <p>The adapter calls {@link #add} once per record, in ascending time, and stops the read the first time it returns
 * false: that is the record cap, so one request never reads more than {@code recordCap} records. A raw plan keeps
 * each value; a rollup plan keeps one point per bucket, the mean of its records at the bucket's start, and a bucket
 * with no record has no point. {@link #finish} thins whatever is left to the point budget, so the answer never holds
 * more than the budget, however far the estimate was off. A value JSON cannot carry (NaN, infinity) is skipped and
 * counted, never written.</p>
 */
public final class SeriesBuilder
{
  private final RollupPlan plan;
  private final int budget;
  private final int recordCap;
  private long[] times = new long[64];
  private double[] values = new double[64];
  private int size;
  private int records;
  private int skipped;
  private boolean truncated;
  private long bucketStart = Long.MIN_VALUE;
  private double sum;
  private int inBucket;

  public SeriesBuilder(RollupPlan plan, int budget, int recordCap)
  {
    this.plan = plan;
    this.budget = Math.max(2, budget);
    this.recordCap = recordCap;
  }

  /** The finished answer: parallel arrays and the facts a client shows (records read, skipped, cut short). */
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

  /** Takes one record; false when the record cap is reached (the record is not taken and the read should stop). */
  public boolean add(long timeMillis, double value)
  {
    if (records >= recordCap) {
      truncated = true;
      return false;
    }
    records++;
    if (Double.isNaN(value) || Double.isInfinite(value)) {
      skipped++;
      return true;
    }
    if (!plan.isRollup()) {
      push(timeMillis, value);
      return true;
    }
    long start = Math.floorDiv(timeMillis, plan.intervalMs()) * plan.intervalMs();
    if (inBucket > 0 && start != bucketStart) flush();
    bucketStart = start;
    sum += value;
    inBucket++;
    return true;
  }

  public Series finish()
  {
    if (inBucket > 0) flush();
    long[] t = Arrays.copyOf(times, size);
    double[] v = Arrays.copyOf(values, size);
    if (size > budget) {
      int[] keep = PointBudget.pick(size, budget);
      long[] kt = new long[keep.length];
      double[] kv = new double[keep.length];
      for (int i = 0; i < keep.length; i++) {
        kt[i] = t[keep[i]];
        kv[i] = v[keep[i]];
      }
      t = kt;
      v = kv;
    }
    return new Series(t, v, records, skipped, truncated, plan.intervalMs());
  }

  private void flush()
  {
    push(bucketStart, sum / inBucket);
    sum = 0.0;
    inBucket = 0;
  }

  private void push(long t, double v)
  {
    if (size == times.length) {
      times = Arrays.copyOf(times, size * 2);
      values = Arrays.copyOf(values, size * 2);
    }
    times[size] = t;
    values[size] = v;
    size++;
  }
}
